package qrconfirmaciones

import (
	"net/http"

	"go.laravel.com/web"

	"app/handlers/pedidos"
	"app/handlers/qrconfirmaciones"
)

// Store confirma el pedido QR y devuelve el pedido de la mesa con sus platos.
func Store(r *web.Request) *web.Response {
	_, pedido, fail := qrconfirmaciones.Confirmar(r)
	if fail != nil {
		return fail
	}

	conItems, err := pedidos.ConItems(r, pedido.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": conItems}).WithStatus(http.StatusCreated)
}
