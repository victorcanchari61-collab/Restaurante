package mesaposiciones

import (
	"go.laravel.com/web"

	"app/handlers/mesaposiciones"
)

func Update(r *web.Request) *web.Response {
	mesa, fail := mesaposiciones.Mover(r)
	if fail != nil {
		return fail
	}
	mesa.Area = nil

	return web.JSON(map[string]any{"data": mesa})
}
