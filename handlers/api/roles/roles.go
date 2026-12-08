package roles

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/roles"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("role.list")); err != nil {
		return web.Fail(err)
	}

	lista, err := roles.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	role, fail := roles.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": role}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	role, fail := roles.Editar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": role})
}

func Destroy(r *web.Request) *web.Response {
	if fail := roles.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
