package activos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/areas"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("activo.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := activos.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

// Show devuelve el bien con su hoja de vida.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("activo.list")); err != nil {
		return web.Fail(err)
	}

	activo, fail := activos.DelUsuario(r)
	if fail != nil {
		return fail
	}
	if err := model.Load(r, &activo, "area", "responsable", "movimientos.user", "planes"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": activo})
}

func Store(r *web.Request) *web.Response {
	activo, fail := activos.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": activo}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	activo, fail := activos.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": activo})
}

func Destroy(r *web.Request) *web.Response {
	if fail := activos.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
