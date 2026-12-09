package mesaqr

import (
	"go.laravel.com/web"

	"app/handlers/mesaqr"
)

func Store(r *web.Request) *web.Response {
	mesa, fail := mesaqr.Regenerar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": mesa})
}

func Update(r *web.Request) *web.Response {
	mesa, fail := mesaqr.Cambiar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": mesa})
}
