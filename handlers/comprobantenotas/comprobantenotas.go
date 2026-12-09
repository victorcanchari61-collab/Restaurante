// Package comprobantenotas emite notas de crédito y de débito sobre una boleta o factura aceptada por SUNAT.
package comprobantenotas

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/comprobantes"
	"app/handlers/porcobrar"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
	"app/sunat"
)

type NotaForm struct {
	Tipo        string  `json:"tipo"`
	Motivo      string  `json:"motivo"`
	Descripcion *string `json:"descripcion"`
	// Crédito parcial: qué platos y a qué precio (con IGV) se devuelven o rebajan.
	Items []ItemForm `json:"items"`
	// Débito: lo que se cobra de más.
	Conceptos []ConceptoForm `json:"conceptos"`
	// Registra en la caja abierta la devolución (crédito) o el cobro (débito) en efectivo.
	Caja bool `json:"caja"`
	// O desde/hacia una cuenta bancaria (Yape, transferencia), con su número de operación.
	CuentaID  *int64  `json:"cuenta_id"`
	Operacion *string `json:"operacion"`
}

func (f *NotaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.TipoNotaCredito, models.TipoNotaDebito)).Label("tipo"),
		rule.Field(&f.Motivo, reglas.Requerido).Label("motivo"),
		rule.Field(&f.Descripcion, reglas.MaxTexto(250)).Label("sustento"),
		rule.Field(&f.Items, rule.Max(100).Message("Máximo :max platos.")).Label("platos"),
		rule.Field(&f.Conceptos, rule.Max(20).Message("Máximo :max conceptos.")).Label("conceptos"),
		rule.Field(&f.CuentaID).Label("cuenta").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
	)
}

type ItemForm struct {
	LineaID        int64           `json:"linea_id"`
	Cantidad       numeric.Decimal `json:"cantidad"`
	PrecioUnitario numeric.Decimal `json:"precio_unitario"`
}

func (i *ItemForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.LineaID, reglas.Requerido).Label("plato"),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.PrecioUnitario, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("precio").Invalid(reglas.NoEsNumero),
	)
}

type ConceptoForm struct {
	Descripcion string          `json:"descripcion"`
	Monto       numeric.Decimal `json:"monto"`
}

func (c *ConceptoForm) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.Descripcion, reglas.Requerido, reglas.MaxTexto(200)).Label("concepto"),
		rule.Field(&c.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("monto").Invalid(reglas.NoEsNumero),
	)
}

// motivo devuelve el nombre del motivo, o "" si no vale para ese tipo de nota y comprobante.
func motivo(tipo, codigo, sobre string) string {
	if tipo == models.TipoNotaDebito {
		return sunat.MotivosDebito[codigo]
	}
	if codigo == "02" && sobre != models.TipoFactura {
		return ""
	}
	return sunat.MotivosCredito[codigo]
}

// errSinNota deshace la transacción cuando la nota no se puede emitir.
var errSinNota = errors.New("nota no emitida")

func Emitir(r *web.Request) (models.Comprobante, *web.Response) {
	if err := auth.Authorize(r, models.Can("comprobante.nota")); err != nil {
		return models.Comprobante{}, web.Fail(err)
	}

	origen, fail := comprobantes.ComprobanteDelUsuario(r)
	if fail != nil {
		return origen, fail
	}

	form, err := r.Validate[NotaForm]()
	if err != nil {
		return origen, web.Fail(err)
	}

	nombreMotivo := motivo(form.Tipo, form.Motivo, origen.Tipo)
	switch {
	case origen.Tipo != models.TipoBoleta && origen.Tipo != models.TipoFactura:
		return origen, web.Invalid("tipo", "Las notas se emiten sobre una boleta o una factura.")
	case !origen.Valido():
		return origen, web.Invalid("tipo", "SUNAT aún no acepta "+origen.Documento()+": no se le puede emitir notas.")
	case nombreMotivo == "":
		return origen, web.Invalid("motivo", "El motivo no vale para esta nota.")
	}
	if fail := sinDeuda(r, origen, form.Tipo); fail != nil {
		return origen, fail
	}

	emisor, fail, err := comprobantes.Puede(r, form.Tipo)
	if err != nil {
		return origen, web.Fail(err)
	}
	if fail != nil {
		return origen, fail
	}
	if emisor.Entorno != origen.Entorno {
		return origen, web.Invalid("tipo", "El comprobante es de "+origen.Entorno+" y la facturación está en "+emisor.Entorno+".")
	}

	operacion := bancos.Limpia(form.Operacion)
	if form.CuentaID != nil {
		if form.Caja {
			return origen, web.Invalid("cuenta_id", "La plata va por la caja o por una cuenta, no por las dos.")
		}
		if _, err := bancos.Activa(r, *form.CuentaID); err == bancos.ErrInactiva {
			return origen, web.Invalid("cuenta_id", "Esa cuenta no existe o está desactivada.")
		} else if err != nil {
			return origen, web.Fail(err)
		}
		if fail := bancos.RevisarOperacion(r, *form.CuentaID, operacion, "operacion", true); fail != nil {
			return origen, fail
		}
	}

	sustento := nombreMotivo
	if form.Descripcion != nil && strings.TrimSpace(*form.Descripcion) != "" {
		sustento = strings.TrimSpace(*form.Descripcion)
	}

	var nota models.Comprobante
	err = db.Transaction(r, func(ctx context.Context) error {
		// Bloquea el comprobante: dos notas a la vez no pueden pasarse de su total.
		origen, err = model.Query[models.Comprobante]().WhereEq("id", origen.ID).With("lineas").LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		var (
			lineas []models.ComprobanteLinea
			serie  models.Serie
		)
		if lineas, fail, err = contenido(ctx, origen, form, emisor.TasaIGV); err != nil || fail != nil {
			return rechazo(err)
		}
		if serie, fail, err = comprobantes.Numerar(ctx, origen.SucursalID, form.Tipo, origen.Serie[:1], "tipo"); err != nil || fail != nil {
			return rechazo(err)
		}

		usuario := models.CurrentUser(r).ID
		nota = models.Comprobante{
			PedidoID: origen.PedidoID, SucursalID: origen.SucursalID, UserID: usuario,
			Tipo: form.Tipo, Serie: serie.Serie, Numero: serie.Ultimo, Entorno: origen.Entorno,
			EmitidoEn: time.Now(), Moneda: origen.Moneda,
			ClienteTipoDoc: origen.ClienteTipoDoc, ClienteNumDoc: origen.ClienteNumDoc,
			ClienteNombre: origen.ClienteNombre, ClienteDireccion: origen.ClienteDireccion,
			Estado:     models.ComprobantePendiente,
			AfectadoID: &origen.ID, MotivoCodigo: &form.Motivo, MotivoDescripcion: &sustento,
		}
		if err := comprobantes.Guardar(ctx, &nota, lineas); err != nil {
			return err
		}

		if form.Caja {
			return registrarEnCaja(ctx, nota, usuario)
		}
		if form.CuentaID != nil {
			return registrarEnCuenta(ctx, nota, *form.CuentaID, operacion, usuario)
		}
		return nil
	})
	if errors.Is(err, errSinNota) {
		return origen, fail
	}
	if errors.Is(err, errSinCaja) {
		return origen, web.Invalid("caja", "Abre la caja para registrar el efectivo, o emite la nota sin pasar por caja.")
	}
	if err != nil {
		return origen, web.Fail(err)
	}

	if nota, err = comprobantes.Enviar(r, nota.ID); err != nil {
		return nota, web.Fail(err)
	}

	return nota, nil
}

// sinDeuda no deja acreditar una venta al crédito que el cliente aún debe: la deuda quedaría en pie
// por algo que se anuló o rebajó.
func sinDeuda(ctx context.Context, origen models.Comprobante, tipo string) *web.Response {
	if tipo != models.TipoNotaCredito || origen.PedidoID == nil {
		return nil
	}
	deuda, err := porcobrar.Pendiente(ctx, *origen.PedidoID)
	if err != nil {
		return web.Fail(err)
	}
	if deuda != nil {
		return web.Invalid("tipo", fmt.Sprintf("%s se vendió al crédito y aún debe S/ %s: cóbralo o anula su cuenta por cobrar primero.",
			origen.Documento(), deuda.Saldo()))
	}

	return nil
}

// rechazo deshace la transacción: con el error si lo hubo, o con errSinNota si la nota no pasó una regla.
func rechazo(err error) error {
	if err != nil {
		return err
	}
	return errSinNota
}

// contenido arma las líneas de la nota. Una nota de crédito total copia el comprobante; una parcial, los
// platos elegidos; una de débito, sus conceptos. Las de crédito no pueden pasarse de lo que queda del total.
func contenido(ctx context.Context, origen models.Comprobante, form NotaForm, tasa numeric.Decimal) ([]models.ComprobanteLinea, *web.Response, error) {
	credito := form.Tipo == models.TipoNotaCredito
	previas, err := model.Query[models.Comprobante]().
		WhereEq("afectado_id", origen.ID).WhereEq("tipo", models.TipoNotaCredito).
		WhereNe("estado", models.ComprobanteRechazado).Get(ctx)
	if err != nil {
		return nil, nil, err
	}

	var acreditado numeric.Decimal
	for _, p := range previas {
		if p.MotivoCodigo != nil && slices.Contains(sunat.MotivosTotales, *p.MotivoCodigo) {
			return nil, web.Invalid("motivo", origen.Documento()+" ya tiene una nota de crédito que lo anula ("+p.Documento()+")."), nil
		}
		acreditado = acreditado.Add(p.Total)
	}

	total := credito && slices.Contains(sunat.MotivosTotales, form.Motivo)
	var lineas []models.ComprobanteLinea
	switch {
	case total:
		if len(previas) > 0 {
			return nil, web.Invalid("motivo", "Ya hay notas de crédito sobre "+origen.Documento()+": solo puedes emitir una parcial."), nil
		}
		lineas = slices.Clone(origen.Lineas)
	case credito:
		if len(form.Items) == 0 {
			return nil, web.Invalid("items", "Indica qué platos corrige la nota."), nil
		}
		for i, item := range form.Items {
			k := slices.IndexFunc(origen.Lineas, func(l models.ComprobanteLinea) bool { return l.ID == item.LineaID })
			if k < 0 {
				return nil, web.Invalid(fmt.Sprintf("items.%d.linea_id", i), "Ese plato no está en "+origen.Documento()+"."), nil
			}
			original := origen.Lineas[k]
			if item.Cantidad.Sign() <= 0 || item.Cantidad.Cmp(original.Cantidad) > 0 {
				return nil, web.Invalid(fmt.Sprintf("items.%d.cantidad", i), "La cantidad de \""+original.Descripcion+"\" supera la del comprobante."), nil
			}
			if item.PrecioUnitario.Sign() <= 0 || item.PrecioUnitario.Round(2).Cmp(original.PrecioUnitario.Round(2)) > 0 {
				return nil, web.Invalid(fmt.Sprintf("items.%d.precio_unitario", i), "El precio de \""+original.Descripcion+"\" supera el del comprobante."), nil
			}
			importe := item.Cantidad.Mul(item.PrecioUnitario)
			if importe.Cmp(original.Total) > 0 {
				importe = original.Total
			}
			l := comprobantes.Linea(original.Descripcion, original.Unidad, item.Cantidad, importe, tasa)
			l.Codigo = original.Codigo
			lineas = append(lineas, l)
		}
	default:
		if len(form.Conceptos) == 0 {
			return nil, web.Invalid("conceptos", "Indica el concepto y el monto de la nota."), nil
		}
		for i, c := range form.Conceptos {
			if c.Monto.Sign() <= 0 {
				return nil, web.Invalid(fmt.Sprintf("conceptos.%d.monto", i), "El monto debe ser mayor que 0."), nil
			}
			// ZZ: servicio, en el catálogo 03 de unidades.
			lineas = append(lineas, comprobantes.Linea(strings.TrimSpace(c.Descripcion), "ZZ", numeric.FromInt(1), c.Monto, tasa))
		}
	}

	if credito {
		var suma numeric.Decimal
		for _, l := range lineas {
			suma = suma.Add(l.Total)
		}
		if acreditado.Add(suma).Cmp(origen.Total) > 0 {
			return nil, web.Invalid("items", fmt.Sprintf("Las notas de crédito no pueden pasar del total de %s: quedan S/ %s.",
				origen.Documento(), origen.Total.Sub(acreditado).Round(2))), nil
		}
	}

	return lineas, nil, nil
}

// registrarEnCaja anota en la caja abierta de la sucursal el efectivo que se devuelve o se cobra.
func registrarEnCaja(ctx context.Context, nota models.Comprobante, usuario int64) error {
	caja, err := cajas.Abierta(ctx, nota.SucursalID)
	if err != nil {
		return err
	}
	if caja == nil {
		return errSinCaja
	}

	movimiento := models.CajaMovimiento{CajaID: caja.ID, UserID: usuario, Monto: nota.Total}
	if nota.Tipo == models.TipoNotaCredito {
		movimiento.Tipo, movimiento.Concepto = models.MovimientoEgreso, "Devolución por nota de crédito "+nota.Documento()
	} else {
		movimiento.Tipo, movimiento.Concepto = models.MovimientoIngreso, "Cobro de nota de débito "+nota.Documento()
	}

	return model.Create(ctx, &movimiento)
}

var errSinCaja = errors.New("sin caja abierta")

// registrarEnCuenta saca de la cuenta lo que se devuelve (crédito) o mete lo que se cobra (débito).
func registrarEnCuenta(ctx context.Context, nota models.Comprobante, cuentaID int64, operacion *string, usuario int64) error {
	tipo, concepto := models.CuentaEgreso, "Devolución por nota de crédito "+nota.Documento()
	if nota.Tipo == models.TipoNotaDebito {
		tipo, concepto = models.CuentaIngreso, "Cobro de nota de débito "+nota.Documento()
	}
	_, err := bancos.Mover(ctx, cuentaID, tipo, models.OrigenNota, nota.Total, date.Of(models.Ahora()), concepto, operacion, usuario)

	return err
}

func Store(r *web.Request) *web.Response {
	nota, fail := Emitir(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", comprobantes.Resultado(nota))
	inertia.Flash(r, "comprobante", map[string]any{"id": nota.ID, "documento": nota.Documento(), "estado": nota.Estado})

	return web.Back()
}

// Index lleva a las notas de crédito y débito de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "notas.show")
}

func Show(r *web.Request) *web.Response {
	return comprobantes.Vista(r, "notas", comprobantes.NotasDeSucursal)
}
