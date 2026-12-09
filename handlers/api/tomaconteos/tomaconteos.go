package tomaconteos

import (
	"go.laravel.com/web"

	"app/handlers/tomaconteos"
)

func Show(r *web.Request) *web.Response {
	toma, fail := tomaconteos.Detalle(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": toma})
}

func Update(r *web.Request) *web.Response {
	toma, fail := tomaconteos.Contar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": toma})
}
