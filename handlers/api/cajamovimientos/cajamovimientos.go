package cajamovimientos

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/cajamovimientos"
)

func Store(r *web.Request) *web.Response {
	movimiento, fail := cajamovimientos.Registrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": movimiento}).WithStatus(http.StatusCreated)
}
