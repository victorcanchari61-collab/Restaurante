package ventas

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/ventas"
	"app/models"
)

// Index lista los pedidos cobrados o anulados de la sucursal en el periodo, con su resumen.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("venta.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	filtros, pedidos, resumen, fail := ventas.Buscar(r, sucursal.ID)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": pedidos, "resumen": resumen, "filtros": filtros})
}
