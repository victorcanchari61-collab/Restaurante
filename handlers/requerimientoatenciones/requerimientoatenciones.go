// Package requerimientoatenciones registra la compra de un requerimiento aprobado: los insumos
// entran al stock de la sucursal como lotes y el requerimiento queda atendido.
package requerimientoatenciones

import (
	"context"
	"fmt"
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

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/bancos"
	"app/handlers/compras"
	"app/handlers/requerimientos"
	"app/models"
	"app/reglas"
)

// AtencionForm es lo que llegó y, si se sabe, a quién se le compró. Sin datos de la compra se
// registra al contado, en efectivo y sin comprobante.
type AtencionForm struct {
	ProveedorID *int64         `json:"proveedor_id"`
	TipoDoc     *string        `json:"tipo_doc"`
	Numero      *string        `json:"numero"`
	Condicion   *string        `json:"condicion"`
	Metodo      *string        `json:"metodo"`
	DesdeCaja   bool           `json:"desde_caja"`
	CuentaID    *int64         `json:"cuenta_id"`
	Operacion   *string        `json:"operacion"`
	Items       []RecibidoForm `json:"items"`
}

func (f *AtencionForm) Rules() validation.Rules {
	credito := f.Condicion != nil && *f.Condicion == models.CompraCredito
	return validation.For(f,
		rule.Field(&f.ProveedorID,
			rule.When(credito, reglas.Requerido),
			model.Exists[models.Proveedor]().Message("Ese proveedor no existe."),
		).Label("proveedor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.TipoDoc, reglas.Opcion(models.DocsCompra...)).Label("comprobante"),
		rule.Field(&f.Numero, reglas.MaxTexto(30)).Label("número"),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&f.Condicion, reglas.Opcion(models.CondicionesCompra...)).Label("condición"),
		rule.Field(&f.Metodo, reglas.Opcion(models.MetodosPago...)).Label("método de pago"),
		rule.Field(&f.Items, rule.Required.Message("Indica qué llegó.")).Label("items"),
	)
}

// RecibidoForm es lo que llegó de un ítem, con su lote si es un insumo.
type RecibidoForm struct {
	ID       int64            `json:"id"`
	Cantidad numeric.Decimal  `json:"cantidad"`
	VenceEn  *date.Date       `json:"vence_en"`
	Codigo   *string          `json:"codigo"`
	Costo    *numeric.Decimal `json:"costo"`
}

func (i *RecibidoForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ID, reglas.Requerido).Label("ítem").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&i.Codigo, reglas.MaxTexto(40)).Label("lote"),
		rule.Field(&i.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
	)
}

// Atender registra lo recibido; lo comparten la web y la API.
func Atender(r *web.Request) (models.Requerimiento, *web.Response) {
	if err := auth.Authorize(r, models.Can("requerimiento.atender")); err != nil {
		return models.Requerimiento{}, web.Fail(err)
	}

	requerimiento, fail := requerimientos.DelUsuario(r)
	if fail != nil {
		return requerimiento, fail
	}
	if requerimiento.Estado != models.RequerimientoAprobado {
		return requerimiento, web.Invalid("requerimiento", "Solo se atiende un requerimiento aprobado.")
	}

	form, err := r.Validate[AtencionForm]()
	if err != nil {
		return requerimiento, web.Fail(err)
	}
	if fail := catalogo.Proveedores.Revisar(r, requerimiento.SucursalID, form.ProveedorID, "proveedor_id"); fail != nil {
		return requerimiento, fail
	}

	items := map[int64]models.RequerimientoItem{}
	for _, i := range requerimiento.Items {
		items[i.ID] = i
	}
	hoy := date.Of(models.Ahora())
	var invalidos validation.Errors
	for n, f := range form.Items {
		item, ok := items[f.ID]
		if !ok {
			invalidos.Add(fmt.Sprintf("items.%d.id", n), "Este ítem no es de este requerimiento.")
			continue
		}
		if f.Cantidad.Sign() <= 0 || item.Insumo == nil {
			continue
		}
		if item.Insumo.Perecible && f.VenceEn == nil {
			invalidos.Add(fmt.Sprintf("items.%d.vence_en", n), "Es perecible: indica su vencimiento.")
		}
		if f.VenceEn != nil && f.VenceEn.Before(hoy) {
			invalidos.Add(fmt.Sprintf("items.%d.vence_en", n), "Esa fecha ya pasó.")
		}
	}
	if len(invalidos) > 0 {
		return requerimiento, web.InvalidErrors(invalidos)
	}

	tipoDoc, condicion, metodo := "ninguno", models.CompraContado, models.PagoEfectivo
	if form.TipoDoc != nil {
		tipoDoc = *form.TipoDoc
	}
	if form.Condicion != nil {
		condicion = *form.Condicion
	}
	if form.Metodo != nil {
		metodo = *form.Metodo
	}
	if (form.DesdeCaja || form.CuentaID != nil) && condicion != models.CompraContado {
		return requerimiento, web.Invalid("desde_caja", "Solo el pago al contado sale de la caja o de una cuenta.")
	}
	if fail := bancos.RevisarFuente(r, metodo, form.DesdeCaja, form.CuentaID, bancos.Limpia(form.Operacion)); fail != nil {
		return requerimiento, fail
	}

	var lineas []compras.Linea
	for _, f := range form.Items {
		item := items[f.ID]
		recibido := f.Cantidad.Round(3)
		if recibido.Sign() <= 0 {
			continue
		}
		costo := item.Costo
		if f.Costo != nil {
			costo = *f.Costo
		}
		lineas = append(lineas, compras.Linea{
			Item: models.CompraItem{
				InsumoID:            item.InsumoID,
				RequerimientoItemID: &item.ID,
				Descripcion:         item.Descripcion,
				Unidad:              item.Unidad,
				Cantidad:            recibido,
				Costo:               costo,
			},
			VenceEn: f.VenceEn,
			Codigo:  activos.Limpio(f.Codigo),
		})
	}

	user := models.CurrentUser(r)
	ahora := time.Now()
	err = db.Transaction(r, func(ctx context.Context) error {
		for _, f := range form.Items {
			_, err := db.Table("requerimiento_items").WhereEq("id", f.ID).
				Update(ctx, db.Values{"cantidad_recibida": f.Cantidad.Round(3), "updated_at": ahora})
			if err != nil {
				return err
			}
		}
		if len(lineas) > 0 {
			compra := models.CompraDe(requerimiento.SucursalID, form.ProveedorID, tipoDoc, activos.Limpio(form.Numero),
				date.Of(models.Ahora()), condicion, nil)
			compra.RequerimientoID = &requerimiento.ID
			var contado []compras.Pago
			if condicion == models.CompraContado {
				contado = []compras.Pago{{Metodo: metodo, DesdeCaja: form.DesdeCaja, CuentaID: form.CuentaID, Operacion: bancos.Limpia(form.Operacion)}}
			}
			origen := fmt.Sprintf("Requerimiento #%d", requerimiento.ID)
			if err := compras.Registrar(ctx, &compra, lineas, contado, user.ID, origen); err != nil {
				return err
			}
		}

		return model.Update(ctx, &requerimiento, db.Values{
			"estado":       models.RequerimientoAtendido,
			"atendido_por": user.ID,
			"atendido_en":  ahora,
		})
	})
	if fail := bancos.ErrorDeFuente(err); fail != nil {
		return requerimiento, fail
	}
	if err != nil {
		return requerimiento, web.Fail(err)
	}

	return requerimiento, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Atender(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Requerimiento atendido: la compra quedó registrada")

	return web.Back()
}
