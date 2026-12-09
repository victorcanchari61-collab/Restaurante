package compradetracciones

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/compradetracciones"
)

func Store(r *web.Request) *web.Response {
	compra, fail := compradetracciones.Depositar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": compra}).WithStatus(http.StatusCreated)
}
