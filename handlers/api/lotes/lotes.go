package lotes

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/stock"
	"app/models"
)

// Index lista los lotes con saldo de la sucursal, del que vence antes al que no vence.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("stock.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	lotes, err := stock.Lotes(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": lotes})
}
