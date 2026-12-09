package abonoanulaciones

import (
	"go.laravel.com/web"

	"app/handlers/abonoanulaciones"
)

func Store(r *web.Request) *web.Response {
	abono, fail := abonoanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": abono})
}
