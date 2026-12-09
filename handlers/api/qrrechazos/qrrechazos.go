package qrrechazos

import (
	"go.laravel.com/web"

	"app/handlers/qrrechazos"
)

func Store(r *web.Request) *web.Response {
	solicitud, fail := qrrechazos.Rechazar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": solicitud})
}
