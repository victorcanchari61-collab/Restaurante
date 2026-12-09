package guiaconsultas

import (
	"go.laravel.com/web"

	"app/handlers/guiaconsultas"
)

func Store(r *web.Request) *web.Response {
	g, fail := guiaconsultas.Consultar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": g})
}
