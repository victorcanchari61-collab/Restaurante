package tomas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/tomas"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("toma.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := tomas.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	toma, fail := tomas.Crear(r)
	if fail != nil {
		return fail
	}

	toma, err := tomas.Detalle(r, toma.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": toma}).WithStatus(http.StatusCreated)
}
