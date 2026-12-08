package solicitudespermiso

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/solicitudespermiso"
)

func Create(r *web.Request) *web.Response {
	return solicitudespermiso.Create(r)
}

func Store(r *web.Request) *web.Response {
	solicitud, fail := solicitudespermiso.Solicitar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": solicitud}).WithStatus(http.StatusCreated)
}
