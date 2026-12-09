package tributos

import (
	"go.laravel.com/web"

	"app/handlers/tributos"
)

func Update(r *web.Request) *web.Response {
	emisor, fail := tributos.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": emisor})
}
