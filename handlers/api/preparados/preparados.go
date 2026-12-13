package preparados

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/preparados"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("produccion.list")); err != nil {
		return web.Fail(err)
	}

	lista, err := preparados.Todos(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	preparado, fail := preparados.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": preparado}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	preparado, fail := preparados.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": preparado})
}

func Destroy(r *web.Request) *web.Response {
	if fail := preparados.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
