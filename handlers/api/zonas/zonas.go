package zonas

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/zonas"
	"app/models"
)

// Index devuelve todas las zonas de la sucursal, activas o no.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("zona.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := zonas.DeLaSucursal(r, sucursal.ID, false)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	zona, fail := zonas.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": zona}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	zona, fail := zonas.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": zona})
}

func Destroy(r *web.Request) *web.Response {
	if fail := zonas.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
