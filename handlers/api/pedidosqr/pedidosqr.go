package pedidosqr

import (
	"go.laravel.com/web"

	"app/handlers/pedidosqr"
)

// Index lista los pedidos QR de la sucursal que esperan confirmación.
func Index(r *web.Request) *web.Response {
	lista, fail := pedidosqr.Listado(r)
	if fail != nil {
		return fail
	}

	return web.JSON(map[string]any{"data": lista})
}
