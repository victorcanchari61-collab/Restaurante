package lotebajas

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/lotebajas"
)

func Store(r *web.Request) *web.Response {
	movimiento, fail := lotebajas.DarDeBaja(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": movimiento}).WithStatus(http.StatusCreated)
}
