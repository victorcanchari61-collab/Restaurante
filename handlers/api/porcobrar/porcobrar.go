package porcobrar

import (
	"go.laravel.com/web"

	"app/handlers/porcobrar"
)

func Index(r *web.Request) *web.Response {
	cuentas, _, fail := porcobrar.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cuentas})
}

func Show(r *web.Request) *web.Response {
	cuenta, fail := porcobrar.Detalle(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cuenta})
}
