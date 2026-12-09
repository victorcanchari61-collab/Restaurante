package credencialesgre

import (
	"go.laravel.com/web"

	"app/handlers/credencialesgre"
)

func Update(r *web.Request) *web.Response {
	emisor, fail := credencialesgre.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": emisor, "listo_gre": emisor.ListoGRE()})
}
