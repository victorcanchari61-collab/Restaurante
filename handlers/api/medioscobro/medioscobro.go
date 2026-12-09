// Package medioscobro expone a la API los medios de cobro (Yape, Plin, POS, transferencia) y su cuenta.
package medioscobro

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/medioscobro"
	"app/handlers/sucursalactiva"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cuenta.list")); err != nil {
		return web.Fail(err)
	}

	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}
	medios, err := medioscobro.Listado(r, sucursales)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": medios})
}

func Store(r *web.Request) *web.Response {
	medio, fail := medioscobro.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": medio}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	medio, fail := medioscobro.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": medio})
}

func Destroy(r *web.Request) *web.Response {
	if fail := medioscobro.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
