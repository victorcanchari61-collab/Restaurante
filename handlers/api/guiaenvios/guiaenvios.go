package guiaenvios

import (
	"go.laravel.com/web"

	"app/handlers/guiaenvios"
)

func Store(r *web.Request) *web.Response {
	g, fail := guiaenvios.Enviar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": g})
}
