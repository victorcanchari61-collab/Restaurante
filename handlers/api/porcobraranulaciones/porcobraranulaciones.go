package porcobraranulaciones

import (
	"go.laravel.com/web"

	"app/handlers/porcobraranulaciones"
)

func Store(r *web.Request) *web.Response {
	cuenta, fail := porcobraranulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": cuenta})
}
