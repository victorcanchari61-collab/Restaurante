package compraanulaciones

import (
	"go.laravel.com/web"

	"app/handlers/compraanulaciones"
)

func Store(r *web.Request) *web.Response {
	compra, fail := compraanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": compra})
}
