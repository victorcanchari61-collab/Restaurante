package flujo

import (
	"go.laravel.com/web"

	"app/handlers/flujo"
)

func Index(r *web.Request) *web.Response {
	f, _, fail := flujo.DelUsuario(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": f})
}
