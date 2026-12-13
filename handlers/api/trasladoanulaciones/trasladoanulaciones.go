package trasladoanulaciones

import (
	"go.laravel.com/web"

	"app/handlers/trasladoanulaciones"
)

func Store(r *web.Request) *web.Response {
	traslado, fail := trasladoanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": traslado})
}
