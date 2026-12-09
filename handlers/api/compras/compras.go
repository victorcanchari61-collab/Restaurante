package compras

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/compras"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("compra.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := compras.Listado(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("compra.list")); err != nil {
		return web.Fail(err)
	}

	compra, fail := compras.DelUsuario(r)
	if fail != nil {
		return fail
	}
	if err := model.Load(r, &compra, "proveedor", "user", "items", "pagos.user"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": compra})
}

func Store(r *web.Request) *web.Response {
	compra, fail := compras.Crear(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": compra}).WithStatus(http.StatusCreated)
}
