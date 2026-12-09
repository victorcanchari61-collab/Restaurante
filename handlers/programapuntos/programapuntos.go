// Package programapuntos guarda cómo funciona el programa de puntos.
package programapuntos

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/descuentos"
	"app/models"
	"app/reglas"
)

type ProgramaForm struct {
	Activo        bool            `json:"activo"`
	SolesPorPunto numeric.Decimal `json:"soles_por_punto"`
	ValorPunto    numeric.Decimal `json:"valor_punto"`
	MinimoCanje   int             `json:"minimo_canje"`
}

func (f *ProgramaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SolesPorPunto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(10000)).
			Label("soles por punto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ValorPunto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(1000)).
			Label("valor del punto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.MinimoCanje, reglas.MinNumero(1), reglas.MaxNumero(1000000)).
			Label("mínimo para canjear").Invalid(reglas.NoEsNumero),
	)
}

// Guardar lo comparten la web y la API.
func Guardar(r *web.Request) (models.ProgramaPuntos, *web.Response) {
	if err := auth.Authorize(r, models.Can("puntos.config")); err != nil {
		return models.ProgramaPuntos{}, web.Fail(err)
	}

	form, err := r.Validate[ProgramaForm]()
	if err != nil {
		return models.ProgramaPuntos{}, web.Fail(err)
	}
	if form.SolesPorPunto.Sign() <= 0 {
		return models.ProgramaPuntos{}, web.Invalid("soles_por_punto", "Debe ser mayor que 0.")
	}
	if form.ValorPunto.Sign() <= 0 {
		return models.ProgramaPuntos{}, web.Invalid("valor_punto", "Debe ser mayor que 0.")
	}

	programa, err := descuentos.Programa(r)
	if err != nil {
		return programa, web.Fail(err)
	}
	programa.Activo = form.Activo
	programa.SolesPorPunto = form.SolesPorPunto.Round(2)
	programa.ValorPunto = form.ValorPunto.Round(2)
	programa.MinimoCanje = form.MinimoCanje
	if programa.ID == 0 {
		err = model.Create(r, &programa)
	} else {
		err = model.Save(r, &programa)
	}
	if err != nil {
		return programa, web.Fail(err)
	}

	return programa, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Programa de puntos guardado")

	return web.Back()
}
