package compraretenciones

import (
	"go.laravel.com/web"

	"app/handlers/compraretenciones"
)

func Store(r *web.Request) *web.Response {
	compra, fail := compraretenciones.Registrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": compra})
}
