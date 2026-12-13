package ordenescompra

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/ordenescompra"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	ordenes, fail := ordenescompra.Listar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": ordenes})
}

func Store(r *web.Request) *web.Response {
	orden, fail := ordenescompra.Crear(r)
	if fail != nil {
		return fail
	}

	return detalle(r, orden.ID, http.StatusCreated)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("ordencompra.list")); err != nil {
		return web.Fail(err)
	}

	orden, fail := ordenescompra.DelUsuario(r)
	if fail != nil {
		return fail
	}

	return detalle(r, orden.ID, http.StatusOK)
}

func Update(r *web.Request) *web.Response {
	orden, fail := ordenescompra.Actualizar(r)
	if fail != nil {
		return fail
	}

	return detalle(r, orden.ID, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	if _, fail := ordenescompra.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}

func detalle(r *web.Request, id int64, estado int) *web.Response {
	orden, err := ordenescompra.Detalle(r, id)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": orden}).WithStatus(estado)
}
