package cocina

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/cocina"
	"app/models"
)

// Index lista los platos que la cocina de la sucursal aún no entregó, con su pedido, mesa y mozo.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cocina.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	items, err := cocina.EnCurso(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": items})
}
