package tomaanulaciones

import (
	"go.laravel.com/web"

	"app/handlers/tomaanulaciones"
)

func Store(r *web.Request) *web.Response {
	toma, fail := tomaanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": toma})
}
