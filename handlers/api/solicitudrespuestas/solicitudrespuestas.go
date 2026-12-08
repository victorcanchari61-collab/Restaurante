package solicitudrespuestas

import (
	"go.laravel.com/web"

	"app/handlers/solicitudrespuestas"
)

func Store(r *web.Request) *web.Response {
	solicitud, fail := solicitudrespuestas.Responder(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": solicitud})
}
