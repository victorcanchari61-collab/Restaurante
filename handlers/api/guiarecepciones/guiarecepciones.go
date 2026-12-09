package guiarecepciones

import (
	"go.laravel.com/web"

	"app/handlers/guiarecepciones"
)

func Store(r *web.Request) *web.Response {
	g, fail := guiarecepciones.Recibir(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": g})
}
