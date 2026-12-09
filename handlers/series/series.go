// Package series administra las series de comprobantes y guías de cada sucursal (F001, B001, NV01, T001...).
package series

import (
	"fmt"
	"regexp"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/models"
	"app/reglas"
)

type SerieForm struct {
	Tipo   string `json:"tipo"`
	Serie  string `json:"serie"`
	Ultimo int    `json:"ultimo"`
}

func (f *SerieForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.TipoNotaVenta, models.TipoBoleta, models.TipoFactura,
			models.TipoNotaCredito, models.TipoNotaDebito, models.TipoGuia)).Label("tipo"),
		rule.Field(&f.Serie, reglas.Requerido).Label("serie"),
		rule.Field(&f.Ultimo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("último número").Invalid(reglas.NoEsNumero),
	)
}

// SUNAT exige que la serie empiece con F en facturas y con B en boletas, seguida de 3 letras o números.
// Las notas van en F… si corrigen facturas y en B… si corrigen boletas; la guía de remisión, en T….
var formatos = map[string]*regexp.Regexp{
	models.TipoFactura:     regexp.MustCompile(`^F[A-Z0-9]{3}$`),
	models.TipoBoleta:      regexp.MustCompile(`^B[A-Z0-9]{3}$`),
	models.TipoNotaCredito: regexp.MustCompile(`^[FB][A-Z0-9]{3}$`),
	models.TipoNotaDebito:  regexp.MustCompile(`^[FB][A-Z0-9]{3}$`),
	models.TipoNotaVenta:   regexp.MustCompile(`^[A-Z0-9]{1,4}$`),
	models.TipoGuia:        regexp.MustCompile(`^T[A-Z0-9]{3}$`),
}

var ejemplos = map[string]string{
	models.TipoFactura:     "F001",
	models.TipoBoleta:      "B001",
	models.TipoNotaCredito: "FC01 o BC01",
	models.TipoNotaDebito:  "FD01 o BD01",
	models.TipoNotaVenta:   "NV01",
	models.TipoGuia:        "T001",
}

func Crear(r *web.Request) (models.Serie, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Serie{}, web.Fail(err)
	}

	sucursal, err := model.FromRoute[models.Sucursal](r, "sucursal")
	if err != nil {
		return models.Serie{}, web.Fail(err)
	}

	form, err := r.Validate[SerieForm]()
	if err != nil {
		return models.Serie{}, web.Fail(err)
	}
	form.Serie = strings.ToUpper(strings.TrimSpace(form.Serie))
	if !formatos[form.Tipo].MatchString(form.Serie) {
		return models.Serie{}, web.Invalid("serie", fmt.Sprintf("La serie de %s se escribe como %s.",
			comprobantes.NombresTipo[form.Tipo], ejemplos[form.Tipo]))
	}

	existe, err := model.Query[models.Serie]().WhereEq("tipo", form.Tipo).WhereEq("serie", form.Serie).Exists(r)
	if err != nil {
		return models.Serie{}, web.Fail(err)
	}
	if existe {
		return models.Serie{}, web.Invalid("serie", "Esa serie ya está en uso.")
	}

	serie := models.Serie{SucursalID: sucursal.ID, Tipo: form.Tipo, Serie: form.Serie, Ultimo: form.Ultimo}
	if err := model.Create(r, &serie); err != nil {
		return serie, web.Fail(err)
	}

	return serie, nil
}

func Store(r *web.Request) *web.Response {
	serie, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Serie "+serie.Serie+" creada")

	return web.Back()
}

// Eliminar quita una serie que aún no emitió comprobantes.
func Eliminar(r *web.Request) (models.Serie, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Serie{}, web.Fail(err)
	}

	serie, err := model.FromRoute[models.Serie](r, "serie")
	if err != nil {
		return serie, web.Fail(err)
	}

	var usada bool
	if serie.Tipo == models.TipoGuia {
		usada, err = model.Query[models.Guia]().WhereEq("serie", serie.Serie).Exists(r)
	} else {
		usada, err = model.Query[models.Comprobante]().WhereEq("tipo", serie.Tipo).WhereEq("serie", serie.Serie).Exists(r)
	}
	if err != nil {
		return serie, web.Fail(err)
	}
	if usada {
		return serie, web.Invalid("serie", "La serie "+serie.Serie+" ya emitió comprobantes; no se puede eliminar.")
	}

	if err := model.Delete(r, &serie); err != nil {
		return serie, web.Fail(err)
	}

	return serie, nil
}

func Destroy(r *web.Request) *web.Response {
	serie, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Serie "+serie.Serie+" eliminada")

	return web.Back()
}
