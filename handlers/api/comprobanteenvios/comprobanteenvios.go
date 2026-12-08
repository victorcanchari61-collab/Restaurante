package comprobanteenvios

import (
	"go.laravel.com/web"

	"app/handlers/comprobanteenvios"
)

func Store(r *web.Request) *web.Response {
	c, fail := comprobanteenvios.Reenviar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": c})
}
