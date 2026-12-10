package estaciones

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/estaciones"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("estacion.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	list, err := estaciones.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	estacion, fail := estaciones.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": estacion}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	estacion, fail := estaciones.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": estacion})
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := estaciones.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
