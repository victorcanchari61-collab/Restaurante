package empleados

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/empleados"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("empleado.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := empleados.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	empleado, fail := empleados.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": empleado}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	empleado, fail := empleados.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": empleado})
}

func Destroy(r *web.Request) *web.Response {
	if fail := empleados.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
