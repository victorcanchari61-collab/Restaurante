package turnoasignaciones

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/turnoasignaciones"
	"app/handlers/turnos"
	"app/models"
)

// Index devuelve el horario de una semana (?semana=AAAA-MM-DD, cualquier día; por defecto esta).
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("turno.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	semana, err := turnos.DeLaSemana(r, sucursal.ID, turnos.SemanaDe(r))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": semana})
}

func Update(r *web.Request) *web.Response {
	semana, fail := turnoasignaciones.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": semana})
}
