package itemestados

import (
	"go.laravel.com/web"

	"app/handlers/itemestados"
)

func Update(r *web.Request) *web.Response {
	items, fail := itemestados.Cambiar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": items})
}
