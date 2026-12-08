// Package pos es la entrada del mesero: lo lleva al salón de su sucursal.
package pos

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/sucursalactiva"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "pedidos.index")
}
