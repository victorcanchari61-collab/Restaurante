package checklists

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/checklists"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("checklist.list")); err != nil {
		return web.Fail(err)
	}

	lista, _, err := checklists.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	checklist, fail := checklists.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": checklist}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	checklist, fail := checklists.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": checklist})
}

func Destroy(r *web.Request) *web.Response {
	if fail := checklists.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
