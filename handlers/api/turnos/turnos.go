package turnos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/turnos"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("turno.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := turnos.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Store(r *web.Request) *web.Response {
	turno, fail := turnos.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": turno}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	turno, fail := turnos.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": turno})
}

func Destroy(r *web.Request) *web.Response {
	if fail := turnos.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
