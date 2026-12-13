package ordencompraaprobaciones

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/ordencompraaprobaciones"
	"app/handlers/ordenescompra"
)

func Store(r *web.Request) *web.Response {
	orden, fail := ordencompraaprobaciones.Aprobar(r)
	if fail != nil {
		return fail
	}

	orden, err := ordenescompra.Detalle(r, orden.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": orden}).WithStatus(http.StatusOK)
}
