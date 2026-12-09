package requerimientoatenciones

import (
	"go.laravel.com/web"

	"app/handlers/requerimientoatenciones"
)

func Store(r *web.Request) *web.Response {
	requerimiento, fail := requerimientoatenciones.Atender(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": requerimiento})
}
