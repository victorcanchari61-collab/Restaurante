package comensales

import (
	"go.laravel.com/web"

	"app/handlers/comensales"
)

func Update(r *web.Request) *web.Response {
	pedido, fail := comensales.Cambiar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pedido})
}
