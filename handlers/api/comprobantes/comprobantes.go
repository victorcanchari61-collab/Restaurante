package comprobantes

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/comprobantes"
	"app/models"
)

// Index lista los últimos comprobantes de la sucursal, del más reciente al más antiguo.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lista, err := comprobantes.DeSucursal(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lista})
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	c, fail := comprobantes.ComprobanteDelUsuario(r)
	if fail != nil {
		return fail
	}
	if err := model.Load(r, &c, "lineas"); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": c})
}
