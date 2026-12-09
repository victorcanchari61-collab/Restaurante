// Package tributos configura en la empresa emisora lo que piden la detracción y la retención: la
// cuenta de detracciones del Banco de la Nación y si es agente de retención, con su tasa y mínimo.
package tributos

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/comprobantes"
	"app/models"
	"app/reglas"
)

type TributosForm struct {
	CuentaDetracciones *string         `json:"cuenta_detracciones"`
	AgenteRetencion    bool            `json:"agente_retencion"`
	RetencionTasa      numeric.Decimal `json:"retencion_tasa"`
	RetencionMinimo    numeric.Decimal `json:"retencion_minimo"`
}

func (f *TributosForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CuentaDetracciones,
			reglas.Formato(`^\d[\d-]{6,18}\d$`, "Escribe el número de la cuenta del Banco de la Nación (solo dígitos y guiones)."),
		).Label("cuenta de detracciones"),
		rule.Field(&f.RetencionTasa, rule.When(f.AgenteRetencion, reglas.Requerido), reglas.MinNumero(0), reglas.MaxNumero(100)).
			Label("tasa de retención").Invalid(reglas.NoEsNumero),
		rule.Field(&f.RetencionMinimo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("monto mínimo").Invalid(reglas.NoEsNumero),
	)
}

// Guardar lo comparten la web y la API; la empresa debe estar configurada antes.
func Guardar(r *web.Request) (models.Emisor, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	form, err := r.Validate[TributosForm]()
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}
	if emisor == nil {
		return models.Emisor{}, web.Invalid("cuenta_detracciones", "Primero guarda los datos de la empresa.")
	}

	valores := db.Values{
		"cuenta_detracciones": activos.Limpio(form.CuentaDetracciones),
		"agente_retencion":    form.AgenteRetencion,
		"retencion_tasa":      form.RetencionTasa.Round(2),
		"retencion_minimo":    form.RetencionMinimo.Round(2),
	}
	if _, err := model.Query[models.Emisor]().WhereEq("id", emisor.ID).Update(r, valores); err != nil {
		return *emisor, web.Fail(err)
	}
	actualizado, err := model.Query[models.Emisor]().WhereEq("id", emisor.ID).First(r)
	if err != nil {
		return *emisor, web.Fail(err)
	}

	return actualizado, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Detracciones y retenciones guardadas")

	return web.Back()
}
