package inventariomovimientos

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/inventariomovimientos"
	"app/handlers/stock"
	"app/models"
)

// Index es el kardex de la sucursal; ?insumo=ID lo limita a un insumo.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("stock.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var filtro stock.Filtro
	if err := r.QueryInto(&filtro); err != nil {
		return web.Fail(err)
	}

	movimientos, err := stock.Kardex(r, sucursal.ID, filtro.Insumo)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": movimientos})
}

func Store(r *web.Request) *web.Response {
	movimiento, fail := inventariomovimientos.Registrar(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": movimiento}).WithStatus(http.StatusCreated)
}
