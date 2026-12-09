package porpagar

import (
	"go.laravel.com/web"

	"app/handlers/porpagar"
)

func Index(r *web.Request) *web.Response {
	deudas, _, fail := porpagar.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": deudas})
}
