package guiaanulaciones

import (
	"go.laravel.com/web"

	"app/handlers/guiaanulaciones"
)

func Store(r *web.Request) *web.Response {
	g, fail := guiaanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": g})
}
