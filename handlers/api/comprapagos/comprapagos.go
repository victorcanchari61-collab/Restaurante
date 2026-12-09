package comprapagos

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/comprapagos"
)

func Store(r *web.Request) *web.Response {
	pago, fail := comprapagos.Abonar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pago}).WithStatus(http.StatusCreated)
}
