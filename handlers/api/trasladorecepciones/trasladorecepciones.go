package trasladorecepciones

import (
	"go.laravel.com/web"

	"app/handlers/trasladorecepciones"
)

func Store(r *web.Request) *web.Response {
	traslado, fail := trasladorecepciones.Recibir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": traslado})
}
