// Package cobros cobra la cuenta de un pedido en la caja abierta y libera su mesa.
package cobros

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/calificaciones"
	"app/handlers/clientes"
	"app/handlers/comprobantes"
	"app/handlers/descuentos"
	"app/handlers/pedidos"
	"app/handlers/porcobrar"
	"app/handlers/reservas"
	"app/models"
	"app/promos"
	"app/reglas"
	"app/sunat"
)

type CobroForm struct {
	Descuento numeric.Decimal `json:"descuento"`
	Propina   numeric.Decimal `json:"propina"`
	Pagos     []PagoForm      `json:"pagos"`
	// Además del descuento a mano: un cupón y los puntos que canjea el cliente.
	Cupon     *string `json:"cupon"`
	ClienteID *int64  `json:"cliente_id"`
	Puntos    int     `json:"puntos"`
	// Sin tipo, la cuenta se cobra sin comprobante.
	Comprobante comprobantes.ComprobanteForm `json:"comprobante"`
}

func (f *CobroForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Descuento, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("descuento").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Propina, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("propina").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Cupon, reglas.MaxTexto(30)).Label("cupón"),
		rule.Field(&f.ClienteID, model.Exists[models.Cliente]().Message("Ese cliente no existe.")).
			Label("cliente").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Puntos, reglas.MinNumero(0), reglas.MaxNumero(10000000)).Label("puntos").Invalid(reglas.NoEsNumero),
		// Puede no haber pagos si el adelanto de la reserva cubre la cuenta: se revisa al cobrar.
		rule.Field(&f.Pagos, rule.Max(20).Message("Divide la cuenta en máximo :max pagos.")).Label("pagos"),
	)
}

type PagoForm struct {
	Metodo   string           `json:"metodo"`
	Monto    numeric.Decimal  `json:"monto"`
	Recibido *numeric.Decimal `json:"recibido"`
	// N° de operación de Yape, Plin, tarjeta o transferencia; opcional para no frenar la caja.
	Operacion *string `json:"operacion"`
	// A cuál Yape (o Plin, POS…) entró, si la sucursal tiene varios.
	MedioCobroID *int64 `json:"medio_cobro_id"`
}

func (p *PagoForm) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Metodo, reglas.Requerido, reglas.Opcion(models.MetodosCobro...)).Label("método"),
		rule.Field(&p.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&p.Recibido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("recibido").Invalid(reglas.NoEsNumero),
		rule.Field(&p.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&p.MedioCobroID).Label("medio de cobro").Invalid(reglas.NoEsNumero),
	)
}

// pagosDe arma los pagos del formulario; en efectivo, lo recibido debe alcanzar y la diferencia es el
// vuelto. También dice cuánto queda al crédito.
func pagosDe(form CobroForm) ([]models.Pago, numeric.Decimal, numeric.Decimal, *web.Response) {
	var suma, credito numeric.Decimal
	pagos := make([]models.Pago, len(form.Pagos))
	for i, p := range form.Pagos {
		if p.Monto.Sign() <= 0 {
			return nil, suma, credito, web.Invalid(fmt.Sprintf("pagos.%d.monto", i), "El monto debe ser mayor que 0.")
		}
		pago := models.Pago{Metodo: p.Metodo, Monto: p.Monto.Round(2)}
		if p.Metodo == models.PagoCredito {
			credito = credito.Add(pago.Monto)
		}
		if p.Metodo != models.PagoEfectivo && p.Metodo != models.PagoCredito {
			pago.Operacion = bancos.Limpia(p.Operacion)
			pago.MedioCobroID = p.MedioCobroID
		}
		if p.Metodo == models.PagoEfectivo && p.Recibido != nil {
			if p.Recibido.Cmp(p.Monto) < 0 {
				return nil, suma, credito, web.Invalid(fmt.Sprintf("pagos.%d.recibido", i), "Lo recibido no alcanza para el monto.")
			}
			pago.Recibido = p.Recibido
			pago.Vuelto = p.Recibido.Sub(p.Monto).Round(2)
		}
		pagos[i] = pago
		suma = suma.Add(pago.Monto)
	}

	return pagos, suma, credito, nil
}

// medios fija a qué medio de cobro entró cada pago y avisa si su N° de operación ya está en la
// cuenta de ese medio.
func medios(ctx context.Context, sucursalID int64, pagos []models.Pago) *web.Response {
	for i := range pagos {
		p := &pagos[i]
		medio, err := bancos.MedioDe(ctx, sucursalID, p.Metodo, p.MedioCobroID)
		switch {
		case err == bancos.ErrEligeMedio:
			return web.Invalid(fmt.Sprintf("pagos.%d.medio_cobro_id", i), "Elige a cuál "+models.NombreMetodo(p.Metodo)+" entró.")
		case err == bancos.ErrMedioAjeno:
			return web.Invalid(fmt.Sprintf("pagos.%d.medio_cobro_id", i), "Ese medio no es de esta sucursal o está desactivado.")
		case err != nil:
			return web.Fail(err)
		}
		p.MedioCobroID = nil
		if medio == nil {
			continue
		}
		p.MedioCobroID = &medio.ID
		if fail := bancos.RevisarOperacion(ctx, medio.CuentaID, p.Operacion, fmt.Sprintf("pagos.%d.operacion", i), false); fail != nil {
			return fail
		}
	}

	return nil
}

var (
	errSinComprobante = errors.New("comprobante no emitido")
	errSinCredito     = errors.New("crédito no aprobado")
)

func Cobrar(r *web.Request) (models.Pedido, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.cobrar")); err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	pedido, fail := pedidos.PedidoDelUsuario(r)
	if fail != nil {
		return pedido, fail
	}

	form, err := r.Validate[CobroForm]()
	if err != nil {
		return pedido, web.Fail(err)
	}
	pagos, suma, credito, fail := pagosDe(form)
	if fail != nil {
		return pedido, fail
	}
	if fail := medios(r, pedido.SucursalID, pagos); fail != nil {
		return pedido, fail
	}

	var emisor *models.Emisor
	if form.Comprobante.Tipo != "" {
		emisor, fail, err = comprobantes.Puede(r, form.Comprobante.Tipo)
		if err != nil {
			return pedido, web.Fail(err)
		}
		if fail != nil {
			return pedido, fail
		}
	}

	var comprobante models.Comprobante

	err = db.Transaction(r, func(ctx context.Context) error {
		// Bloquea el pedido: la misma cuenta no se cobra dos veces.
		pedido, err = model.Query[models.Pedido]().WhereEq("id", pedido.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		switch {
		case pedido.Estado == models.PedidoPagado:
			fail = web.Invalid("pedido", "Esta cuenta ya fue cobrada.")
		case pedido.Estado == models.PedidoAnulado:
			fail = web.Invalid("pedido", "Este pedido fue anulado.")
		case pedido.Rondas == 0:
			fail = web.Invalid("pedido", "El pedido aún no tiene platos.")
		case form.Descuento.Cmp(pedido.Total) > 0:
			fail = web.Invalid("descuento", "El descuento no puede pasar del total.")
		}
		if fail != nil {
			return nil
		}

		caja, err := cajas.Abierta(ctx, pedido.SucursalID)
		if err != nil {
			return err
		}
		if caja == nil {
			fail = web.Invalid("pedido", "Abre la caja antes de cobrar.")
			return nil
		}

		var desc descuento
		if desc, fail, err = descontar(ctx, &pedido, form); err != nil || fail != nil {
			return err
		}
		pedido.Propina = form.Propina.Round(2)
		// El adelanto que dejó el cliente al reservar ya entró: se cobra solo lo que falta.
		reserva, err := reservas.AdelantoDe(ctx, pedido)
		if err != nil {
			return err
		}
		adelanto := reservas.Aplicado(reserva, pedido.PorPagar())
		porPagar := pedido.PorPagar().Sub(adelanto)
		switch {
		case len(pagos) == 0 && porPagar.Sign() > 0:
			fail = web.Invalid("pagos", "Agrega al menos un pago.")
		case suma.Cmp(porPagar) != 0 && adelanto.Sign() > 0:
			fail = web.Invalid("pagos", fmt.Sprintf("Los pagos suman S/ %s y la cuenta, menos el adelanto de S/ %s, es S/ %s.",
				suma.Round(2), adelanto.Round(2), porPagar.Round(2)))
		case suma.Cmp(porPagar) != 0:
			fail = web.Invalid("pagos", fmt.Sprintf("Los pagos suman S/ %s y la cuenta es S/ %s.", suma.Round(2), porPagar.Round(2)))
		}
		if fail != nil {
			return nil
		}

		var cliente sunat.Cliente
		if form.Comprobante.Tipo != "" {
			if cliente, fail = comprobantes.Cliente(form.Comprobante, pedido.Total.Sub(pedido.Descuento).Add(pedido.Envio)); fail != nil {
				return nil
			}
		}

		cajero := models.CurrentUser(r).ID
		for i := range pagos {
			pagos[i].PedidoID, pagos[i].CajaID, pagos[i].UserID = pedido.ID, caja.ID, cajero
			if err := model.Create(ctx, &pagos[i]); err != nil {
				return err
			}
			if err := bancos.Cobrado(ctx, pagos[i], fmt.Sprintf("Venta · pedido #%d", pedido.ID)); err != nil {
				return err
			}
		}
		if adelanto.Sign() > 0 {
			// Un pago más del pedido, sin plata nueva: ya entró a la caja o a la cuenta al reservar.
			pago := models.Pago{PedidoID: pedido.ID, CajaID: caja.ID, UserID: cajero, Metodo: models.PagoAdelantoReserva, Monto: adelanto}
			if err := model.Create(ctx, &pago); err != nil {
				return err
			}
			pagos = append(pagos, pago)
			if err := reservas.Aplicar(ctx, reserva, pedido.ID); err != nil {
				return err
			}
		}

		// Directo en la base: model.Update no escribiría lo que ya se calculó sobre el pedido en memoria.
		cobradoEn := time.Now()
		_, err = model.Query[models.Pedido]().WhereEq("id", pedido.ID).Update(ctx, db.Values{
			"estado":              models.PedidoPagado,
			"caja_id":             caja.ID,
			"descuento":           pedido.Descuento,
			"promocion_descuento": pedido.PromocionDescuento,
			"cupon_id":            pedido.CuponID,
			"cupon_descuento":     pedido.CuponDescuento,
			"puntos_canjeados":    pedido.PuntosCanjeados,
			"propina":             pedido.Propina,
			"cobrado_en":          cobradoEn,
			"updated_at":          cobradoEn,
		})
		if err != nil {
			return err
		}
		pedido.Estado, pedido.CajaID, pedido.CobradoEn = models.PedidoPagado, &caja.ID, &cobradoEn
		if desc.cupon != nil {
			if err := model.Update(ctx, desc.cupon, db.Values{"usos": desc.cupon.Usos + 1}); err != nil {
				return err
			}
		}

		if form.Comprobante.Tipo != "" {
			if comprobante, fail, err = comprobantes.Crear(ctx, pedido, form.Comprobante, cliente, emisor, cajero); err != nil || fail != nil {
				// El comprobante es parte del cobro: si no sale, no se cobra.
				if fail != nil {
					err = errSinComprobante
				}
				return err
			}
		}

		clienteID := desc.clienteID
		if clienteID == nil && form.Comprobante.Tipo != "" {
			if clienteID, err = clientes.PorComprobante(ctx, cliente); err != nil {
				return err
			}
		}
		if clienteID != nil && (pedido.ClienteID == nil || *pedido.ClienteID != *clienteID) {
			if err := model.Update(ctx, &pedido, db.Values{"cliente_id": *clienteID}); err != nil {
				return err
			}
		}
		if credito.Sign() > 0 {
			var comprobanteID *int64
			if comprobante.ID != 0 {
				comprobanteID = &comprobante.ID
			}
			if fail, err = porcobrar.Fiar(ctx, pedido, clienteID, comprobanteID, credito, cajero); err != nil || fail != nil {
				// Sin crédito no hay cobro: se deshace todo, comprobante incluido.
				if fail != nil {
					err = errSinCredito
				}
				return err
			}
		}
		if err := sumarPuntos(ctx, &pedido, clienteID, desc, cajero); err != nil {
			return err
		}

		return pedidos.CambiarMesa(ctx, pedido, models.MesaLibre)
	})
	if errors.Is(err, errSinComprobante) || errors.Is(err, errSinCredito) {
		return pedido, fail
	}
	if err != nil {
		return pedido, web.Fail(err)
	}
	pedido.Pagos = pagos

	// Ya cobrado, se envía a SUNAT; si SUNAT no responde, queda para reenviar desde Comprobantes.
	if comprobante.Electronico() {
		if comprobante, err = comprobantes.Enviar(r, comprobante.ID); err != nil {
			return pedido, web.Fail(err)
		}
	}
	if comprobante.ID != 0 {
		pedido.Comprobantes = []models.Comprobante{comprobante}
	}

	return pedido, fail
}

func Store(r *web.Request) *web.Response {
	pedido, fail := Cobrar(r)
	if fail != nil {
		return fail
	}

	var vuelto numeric.Decimal
	for _, p := range pedido.Pagos {
		vuelto = vuelto.Add(p.Vuelto)
	}
	mensaje := "Cuenta cobrada"
	if pedido.MesaID != nil {
		mensaje += "; la mesa quedó libre"
	}
	if vuelto.Sign() > 0 {
		mensaje = "Cuenta cobrada · vuelto S/ " + vuelto.Round(2).String()
	}
	if len(pedido.Comprobantes) > 0 {
		c := pedido.Comprobantes[0]
		mensaje += " · " + comprobantes.Resultado(c)
		// La caja ofrece imprimirlo apenas vuelve, con el QR de la encuesta para el cliente.
		encuesta, err := calificaciones.CodigoDe(r, pedido.ID)
		if err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "comprobante", map[string]any{
			"id": c.ID, "documento": c.Documento(), "estado": c.Estado, "encuesta": encuesta,
		})
	}
	inertia.Flash(r, "toast", mensaje)

	return web.Back()
}

type descuento struct {
	cupon     *models.Cupon
	clienteID *int64
	programa  models.ProgramaPuntos
}

// descontar arma el descuento de la cuenta: las promociones, el cupón, lo que la caja descuenta a mano
// y los puntos canjeados, en ese orden; cada uno sobre lo que deja el anterior.
func descontar(ctx context.Context, pedido *models.Pedido, form CobroForm) (descuento, *web.Response, error) {
	var d descuento
	items, err := model.Query[models.PedidoItem]().
		WhereEq("pedido_id", pedido.ID).WhereNe("estado", models.ItemAnulado).Get(ctx)
	if err != nil {
		return d, nil, err
	}
	// Cada plato guarda su rebaja: el comprobante la pone en su línea.
	rebajas, err := promos.Calcular(ctx, *pedido, items)
	if err != nil {
		return d, nil, err
	}
	if err := promos.Guardar(ctx, items, rebajas); err != nil {
		return d, nil, err
	}
	pedido.PromocionDescuento = promos.Total(rebajas)
	queda := pedido.Total.Sub(pedido.PromocionDescuento)

	pedido.CuponID, pedido.CuponDescuento = nil, numeric.Decimal{}
	if form.Cupon != nil && strings.TrimSpace(*form.Cupon) != "" {
		cupon, monto, motivo, err := descuentos.Cupon(ctx, *form.Cupon, pedido.SucursalID, queda)
		if err != nil || motivo != "" {
			if motivo != "" {
				return d, web.Invalid("cupon", motivo), nil
			}
			return d, nil, err
		}
		d.cupon, pedido.CuponID, pedido.CuponDescuento = &cupon, &cupon.ID, monto
		queda = queda.Sub(monto)
	}

	manual := form.Descuento.Round(2)
	if manual.Cmp(queda) > 0 {
		return d, web.Invalid("descuento", "El descuento no puede pasar del total."), nil
	}
	queda = queda.Sub(manual)

	d.clienteID = form.ClienteID
	if d.clienteID == nil {
		d.clienteID = pedido.ClienteID
	}
	if d.programa, err = descuentos.Programa(ctx); err != nil {
		return d, nil, err
	}
	var canjea *models.Cliente
	if form.Puntos > 0 && d.clienteID != nil {
		c, err := model.Query[models.Cliente]().WhereEq("id", *d.clienteID).LockForUpdate().First(ctx)
		if err != nil {
			return d, nil, err
		}
		canjea = &c
	}
	valor, fail := descuentos.Canje(d.programa, canjea, form.Puntos, queda)
	if fail != nil {
		return d, fail, nil
	}
	pedido.PuntosCanjeados = form.Puntos

	pedido.Descuento = pedido.PromocionDescuento.Add(pedido.CuponDescuento).Add(manual).Add(valor)

	return d, nil, nil
}

// sumarPuntos descuenta al cliente los puntos que canjeó y le da los que gana con lo que pagó
// por los platos (sin envío ni propina).
func sumarPuntos(ctx context.Context, pedido *models.Pedido, clienteID *int64, d descuento, cajero int64) error {
	if clienteID == nil {
		return nil
	}
	ganados := descuentos.Ganados(d.programa, pedido.Total.Sub(pedido.Descuento))
	if ganados == 0 && pedido.PuntosCanjeados == 0 {
		return nil
	}

	cliente, err := model.Query[models.Cliente]().WhereEq("id", *clienteID).LockForUpdate().First(ctx)
	if err != nil {
		return err
	}
	if err := descuentos.Mover(ctx, cliente, &pedido.ID, &cajero, models.PuntosCanjeados, -pedido.PuntosCanjeados, nil); err != nil {
		return err
	}
	cliente.Puntos -= pedido.PuntosCanjeados
	if err := descuentos.Mover(ctx, cliente, &pedido.ID, &cajero, models.PuntosGanados, ganados, nil); err != nil {
		return err
	}
	return model.Update(ctx, pedido, db.Values{"puntos_ganados": ganados})
}
