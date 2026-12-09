package reportes

import (
	"go.laravel.com/web"

	"app/handlers/reportes"
)

func Show(r *web.Request) *web.Response {
	_, rep, fail := reportes.DeLaSucursal(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": rep})
}
