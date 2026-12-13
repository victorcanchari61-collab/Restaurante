package combos

import (
	"go.laravel.com/web"

	"app/handlers/combos"
)

func Update(r *web.Request) *web.Response {
	producto, fail := combos.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": producto})
}
