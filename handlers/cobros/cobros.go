// Package cobros cobra la cuenta de un pedido en la caja abierta y libera su mesa.
package cobros

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/cajas"
	"app/handlers/pedidos"
	"app/models"
	"app/reglas"
)

type CobroForm struct {
	Descuento numeric.Decimal `json:"descuento"`
	Propina   numeric.Decimal `json:"propina"`
	Pagos     []PagoForm      `json:"pagos"`
}

func (f *CobroForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Descuento, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("descuento").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Propina, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("propina").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Pagos,
			rule.Required.Message("Agrega al menos un pago."),
			rule.Max(20).Message("Divide la cuenta en máximo :max pagos."),
		).Label("pagos"),
	)
}

type PagoForm struct {
	Metodo   string           `json:"metodo"`
	Monto    numeric.Decimal  `json:"monto"`
	Recibido *numeric.Decimal `json:"recibido"`
}

func (p *PagoForm) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Metodo, reglas.Requerido, reglas.Opcion(models.MetodosPago...)).Label("método"),
		rule.Field(&p.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&p.Recibido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("recibido").Invalid(reglas.NoEsNumero),
	)
}

// pagosDe arma los pagos del formulario; en efectivo, lo recibido debe alcanzar y la diferencia es el vuelto.
func pagosDe(form CobroForm) ([]models.Pago, numeric.Decimal, *web.Response) {
	var suma numeric.Decimal
	pagos := make([]models.Pago, len(form.Pagos))
	for i, p := range form.Pagos {
		if p.Monto.Sign() <= 0 {
			return nil, suma, web.Invalid(fmt.Sprintf("pagos.%d.monto", i), "El monto debe ser mayor que 0.")
		}
		pago := models.Pago{Metodo: p.Metodo, Monto: p.Monto.Round(2)}
		if p.Metodo == models.PagoEfectivo && p.Recibido != nil {
			if p.Recibido.Cmp(p.Monto) < 0 {
				return nil, suma, web.Invalid(fmt.Sprintf("pagos.%d.recibido", i), "Lo recibido no alcanza para el monto.")
			}
			pago.Recibido = p.Recibido
			pago.Vuelto = p.Recibido.Sub(p.Monto).Round(2)
		}
		pagos[i] = pago
		suma = suma.Add(pago.Monto)
	}

	return pagos, suma, nil
}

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
	pagos, suma, fail := pagosDe(form)
	if fail != nil {
		return pedido, fail
	}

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

		pedido.Descuento, pedido.Propina = form.Descuento.Round(2), form.Propina.Round(2)
		if porPagar := pedido.PorPagar(); suma.Cmp(porPagar) != 0 {
			fail = web.Invalid("pagos", fmt.Sprintf("Los pagos suman S/ %s y la cuenta es S/ %s.", suma.Round(2), porPagar.Round(2)))
			return nil
		}

		cajero := models.CurrentUser(r).ID
		for i := range pagos {
			pagos[i].PedidoID, pagos[i].CajaID, pagos[i].UserID = pedido.ID, caja.ID, cajero
			if err := model.Create(ctx, &pagos[i]); err != nil {
				return err
			}
		}

		err = model.Update(ctx, &pedido, db.Values{
			"estado":     models.PedidoPagado,
			"caja_id":    caja.ID,
			"descuento":  pedido.Descuento,
			"propina":    pedido.Propina,
			"cobrado_en": time.Now(),
		})
		if err != nil {
			return err
		}

		return pedidos.CambiarMesa(ctx, pedido, models.MesaLibre)
	})
	if err != nil {
		return pedido, web.Fail(err)
	}
	pedido.Pagos = pagos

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
	if vuelto.Sign() > 0 {
		inertia.Flash(r, "toast", "Cuenta cobrada · vuelto S/ "+vuelto.Round(2).String())
	} else {
		inertia.Flash(r, "toast", "Cuenta cobrada; la mesa quedó libre")
	}

	return web.Back()
}
