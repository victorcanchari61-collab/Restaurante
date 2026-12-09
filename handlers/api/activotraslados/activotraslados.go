package activotraslados

import (
	"go.laravel.com/web"

	"app/handlers/activotraslados"
)

func Store(r *web.Request) *web.Response {
	activo, fail := activotraslados.Trasladar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": activo})
}
