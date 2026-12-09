package requerimientodecisiones

import (
	"go.laravel.com/web"

	"app/handlers/requerimientodecisiones"
)

func Store(r *web.Request) *web.Response {
	requerimiento, fail := requerimientodecisiones.Decidir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": requerimiento})
}
