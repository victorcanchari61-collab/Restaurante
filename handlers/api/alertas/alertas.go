package alertas

import (
	"go.laravel.com/web"

	"app/alertas"
)

// Index lista las alertas del usuario del token, las críticas primero.
func Index(r *web.Request) *web.Response {
	lista, fail := alertas.DelUsuario(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}
