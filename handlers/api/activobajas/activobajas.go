package activobajas

import (
	"go.laravel.com/web"

	"app/handlers/activobajas"
)

func Store(r *web.Request) *web.Response {
	activo, fail := activobajas.DarDeBaja(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": activo})
}
