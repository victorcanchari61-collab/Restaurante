package cupones

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/cupones"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cupon.list")); err != nil {
		return web.Fail(err)
	}

	lista, _, err := cupones.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	creado, fail := cupones.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": creado}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	actual, fail := cupones.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": actual})
}

func Destroy(r *web.Request) *web.Response {
	if fail := cupones.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
