package logos

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/logos"
)

func Store(r *web.Request) *web.Response {
	e, fail := logos.Guardar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"logo": e.Logo}).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := logos.Quitar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
