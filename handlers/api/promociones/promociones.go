package promociones

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/promociones"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("promocion.list")); err != nil {
		return web.Fail(err)
	}

	lista, err := promociones.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	creado, fail := promociones.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": creado}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	actual, fail := promociones.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": actual})
}

func Destroy(r *web.Request) *web.Response {
	if fail := promociones.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
