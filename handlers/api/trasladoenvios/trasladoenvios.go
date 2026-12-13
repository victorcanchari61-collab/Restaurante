package trasladoenvios

import (
	"go.laravel.com/web"

	"app/handlers/trasladoenvios"
)

func Store(r *web.Request) *web.Response {
	traslado, fail := trasladoenvios.Enviar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": traslado})
}
