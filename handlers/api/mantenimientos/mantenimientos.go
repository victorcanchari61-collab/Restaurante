package mantenimientos

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/mantenimientos"
)

func Index(r *web.Request) *web.Response {
	lista, fail := mantenimientos.Historial(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	m, fail := mantenimientos.Registrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": m}).WithStatus(http.StatusCreated)
}
