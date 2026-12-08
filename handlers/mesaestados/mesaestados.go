// Package mesaestados cambia el estado de una mesa: libre, ocupada o reservada.
package mesaestados

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/mesas"
	"app/models"
	"app/reglas"
)

type EstadoForm struct {
	Estado string `json:"estado"`
}

func (f *EstadoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Estado, reglas.Requerido, reglas.Opcion(models.EstadosMesa...)).Label("estado"),
	)
}

// Cambiar aplica el estado validado a la mesa del usuario; lo comparten la web y la API.
func Cambiar(r *web.Request) (models.Mesa, *web.Response) {
	if err := auth.Authorize(r, models.Can("mesa.estado")); err != nil {
		return models.Mesa{}, web.Fail(err)
	}

	mesa, fail := mesas.MesaDelUsuario(r)
	if fail != nil {
		return mesa, fail
	}

	if fail := mesas.NoUnida(mesa); fail != nil {
		return mesa, fail
	}

	form, err := r.Validate[EstadoForm]()
	if err != nil {
		return mesa, web.Fail(err)
	}

	if err := mesas.CambiarEstado(r, mesa.ID, form.Estado); err != nil {
		return mesa, web.Fail(err)
	}
	mesa.Estado = form.Estado

	return mesa, nil
}

func Update(r *web.Request) *web.Response {
	mesa, fail := Cambiar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Mesa "+mesa.Numero+": "+mesa.Estado)

	return web.RedirectRoute("mesas.index", "sucursal", mesa.Area.SucursalID)
}
