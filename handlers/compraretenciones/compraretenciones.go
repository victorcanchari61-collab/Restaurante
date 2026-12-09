// Package compraretenciones registra el comprobante de retención (serie R) que se le entrega al
// proveedor por lo que se le retuvo en una compra.
package compraretenciones

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/compras"
	"app/models"
	"app/reglas"
)

type RetencionForm struct {
	Comprobante string     `json:"comprobante"`
	Fecha       *date.Date `json:"fecha"`
}

func (f *RetencionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Comprobante, reglas.Requerido,
			reglas.Formato(`^[Rr][A-Za-z0-9]{3}-\d{1,8}$`, "Escribe el comprobante de retención como R001-123."),
		).Label("comprobante de retención"),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
	)
}

// Registrar lo comparten la web y la API; se puede corregir mientras la compra no esté anulada.
func Registrar(r *web.Request) (models.Compra, *web.Response) {
	if err := auth.Authorize(r, models.Can("compra.pagar")); err != nil {
		return models.Compra{}, web.Fail(err)
	}

	compra, fail := compras.DelUsuario(r)
	if fail != nil {
		return compra, fail
	}
	if compra.Estado == models.CompraAnulada {
		return compra, web.Invalid("comprobante", "Esta compra está anulada.")
	}
	if compra.RetencionMonto.Sign() <= 0 {
		return compra, web.Invalid("comprobante", "A esta compra no se le retuvo.")
	}

	form, err := r.Validate[RetencionForm]()
	if err != nil {
		return compra, web.Fail(err)
	}
	hoy := date.Of(models.Ahora())
	fecha := hoy
	if form.Fecha != nil {
		fecha = *form.Fecha
	}
	if hoy.Before(fecha) {
		return compra, web.Invalid("fecha", "La fecha no puede ser futura.")
	}

	numero := strings.ToUpper(form.Comprobante)
	repetido, err := model.Query[models.Compra]().WhereEq("retencion_comprobante", numero).WhereNe("id", compra.ID).Exists(r)
	if err != nil {
		return compra, web.Fail(err)
	}
	if repetido {
		return compra, web.Invalid("comprobante", "Ese comprobante de retención ya está en otra compra.")
	}

	if err := model.Update(r, &compra, db.Values{"retencion_comprobante": numero, "retencion_fecha": fecha}); err != nil {
		return compra, web.Fail(err)
	}

	return compra, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Registrar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Comprobante de retención registrado")

	return web.Back()
}
