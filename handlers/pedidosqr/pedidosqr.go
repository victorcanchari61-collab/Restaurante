// Package pedidosqr lista al personal los pedidos que los clientes mandaron desde la carta QR y
// esperan confirmación.
package pedidosqr

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/models"
)

// Pendientes son los pedidos QR de la sucursal que esperan confirmación, con su mesa y sus platos,
// del más antiguo al más nuevo.
func Pendientes(ctx context.Context, sucursalID int64) ([]models.PedidoQr, error) {
	return model.Query[models.PedidoQr]().
		WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.PedidoQrPendiente).
		With("mesa", "items").
		OrderBy("id").
		Get(ctx)
}

// Listado trae los pendientes de la sucursal de la ruta; lo usa la API.
func Listado(r *web.Request) ([]models.PedidoQr, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return nil, fail
	}

	lista, err := Pendientes(r, sucursal.ID)
	if err != nil {
		return nil, web.Fail(err)
	}

	return lista, nil
}

// DelUsuario carga el pedido QR de la ruta con sus platos; para un usuario de otra sucursal
// responde 404.
func DelUsuario(r *web.Request) (models.PedidoQr, *web.Response) {
	solicitud, err := model.FromRoute[models.PedidoQr](r, "pedidoqr")
	if err != nil {
		return solicitud, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(solicitud.SucursalID) {
		return solicitud, web.Abort(http.StatusNotFound)
	}

	solicitud.Items, err = model.Query[models.PedidoQrItem]().WhereEq("pedido_qr_id", solicitud.ID).OrderBy("id").Get(r)
	if err != nil {
		return solicitud, web.Fail(err)
	}

	return solicitud, nil
}

// SinAtender responde 422 si el pedido QR ya se confirmó o rechazó.
func SinAtender(solicitud models.PedidoQr) *web.Response {
	if solicitud.Estado == models.PedidoQrPendiente {
		return nil
	}

	return web.Invalid("pedido", "Este pedido QR ya fue atendido.")
}
