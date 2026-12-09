package reservaestados

import (
	"go.laravel.com/web"

	"app/handlers/reservaestados"
)

func Update(r *web.Request) *web.Response {
	reserva, fail := reservaestados.Cambiar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": reserva})
}
