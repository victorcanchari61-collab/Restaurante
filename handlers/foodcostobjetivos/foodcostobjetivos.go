// Package foodcostobjetivos cambia el food cost que la sucursal se pone como meta.
package foodcostobjetivos

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/models"
	"app/reglas"
)

type ObjetivoForm struct {
	FoodCostObjetivo numeric.Decimal `json:"food_cost_objetivo"`
}

func (f *ObjetivoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FoodCostObjetivo, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(100)).
			Label("food cost objetivo").Invalid(reglas.NoEsNumero),
	)
}

// Guardar pone el nuevo objetivo a la sucursal de la ruta; lo comparten la web y la API.
func Guardar(r *web.Request) (models.Sucursal, *web.Response) {
	if err := auth.Authorize(r, models.Can("foodcost.edit")); err != nil {
		return models.Sucursal{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, fail
	}
	form, err := r.Validate[ObjetivoForm]()
	if err != nil {
		return sucursal, web.Fail(err)
	}

	err = model.Update(r, &sucursal, db.Values{"food_cost_objetivo": form.FoodCostObjetivo.Round(2)})
	if err != nil {
		return sucursal, web.Fail(err)
	}

	return sucursal, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Objetivo de food cost guardado")

	return web.Back()
}
