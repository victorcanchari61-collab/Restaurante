package series

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/series"
)

func Store(r *web.Request) *web.Response {
	serie, fail := series.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": serie}).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := series.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
