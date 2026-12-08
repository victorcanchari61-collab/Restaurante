package cobros

import (
	"go.laravel.com/web"

	"app/handlers/cobros"
)

func Store(r *web.Request) *web.Response {
	pedido, fail := cobros.Cobrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pedido})
}
