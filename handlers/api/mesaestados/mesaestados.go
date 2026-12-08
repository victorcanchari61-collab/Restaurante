package mesaestados

import (
	"go.laravel.com/web"

	"app/handlers/mesaestados"
)

func Update(r *web.Request) *web.Response {
	mesa, fail := mesaestados.Cambiar(r)
	if fail != nil {
		return fail
	}
	mesa.Area = nil

	return web.JSON(map[string]any{"data": mesa})
}
