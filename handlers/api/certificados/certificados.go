package certificados

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/certificados"
)

func Store(r *web.Request) *web.Response {
	e, fail := certificados.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": e, "listo": e.Listo()}).WithStatus(http.StatusCreated)
}
