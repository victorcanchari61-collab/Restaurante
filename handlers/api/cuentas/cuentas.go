package cuentas

import (
	"go.laravel.com/web"

	"app/handlers/cuentas"
)

func Store(r *web.Request) *web.Response {
	pedido, fail := cuentas.Pedir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pedido})
}
