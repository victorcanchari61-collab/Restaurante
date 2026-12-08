// Package mesaposiciones guarda dónde está una mesa en el plano del área.
package mesaposiciones

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/mesas"
	"app/models"
	"app/reglas"
)

// El plano mide 1000 x 600 unidades; el frontend lo escala al ancho de la pantalla.
const (
	AnchoPlano = 1000
	AltoPlano  = 600
)

type PosicionForm struct {
	PosicionX int `json:"posicion_x"`
	PosicionY int `json:"posicion_y"`
}

func (f *PosicionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PosicionX, reglas.MinNumero(0), reglas.MaxNumero(AnchoPlano)).
			Label("posición X").Invalid(reglas.NoEsNumero),
		rule.Field(&f.PosicionY, reglas.MinNumero(0), reglas.MaxNumero(AltoPlano)).
			Label("posición Y").Invalid(reglas.NoEsNumero),
	)
}

// Mover aplica la posición validada a la mesa del usuario; lo comparten la web y la API.
func Mover(r *web.Request) (models.Mesa, *web.Response) {
	if err := auth.Authorize(r, models.Can("mesa.edit")); err != nil {
		return models.Mesa{}, web.Fail(err)
	}

	mesa, fail := mesas.MesaDelUsuario(r)
	if fail != nil {
		return mesa, fail
	}

	form, err := r.Validate[PosicionForm]()
	if err != nil {
		return mesa, web.Fail(err)
	}

	mesa.PosicionX = form.PosicionX
	mesa.PosicionY = form.PosicionY
	if err := model.Save(r, &mesa); err != nil {
		return mesa, web.Fail(err)
	}

	return mesa, nil
}

func Update(r *web.Request) *web.Response {
	mesa, fail := Mover(r)
	if fail != nil {
		return fail
	}

	return web.RedirectRoute("mesas.index", "sucursal", mesa.Area.SucursalID)
}
