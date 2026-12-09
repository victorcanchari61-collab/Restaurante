package gastoanulaciones

import (
	"go.laravel.com/web"

	"app/handlers/gastoanulaciones"
)

func Store(r *web.Request) *web.Response {
	gasto, fail := gastoanulaciones.Anular(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": gasto})
}
