package recetas

import (
	"go.laravel.com/web"

	"app/handlers/recetas"
)

func Update(r *web.Request) *web.Response {
	producto, fail := recetas.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": producto})
}
