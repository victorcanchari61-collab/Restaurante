package insumos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/insumos"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("insumo.list")); err != nil {
		return web.Fail(err)
	}

	list, _, err := insumos.Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": list})
}

func Store(r *web.Request) *web.Response {
	insumo, fail := insumos.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": insumo}).WithStatus(http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	insumo, fail := insumos.Actualizar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": insumo})
}

func Destroy(r *web.Request) *web.Response {
	if fail := insumos.Eliminar(r); fail != nil {
		return fail
	}

	return web.NoContent()
}
