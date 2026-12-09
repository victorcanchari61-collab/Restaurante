// Package cuentas cierra la toma de pedido: la mesa pide la cuenta y queda por cobrar en caja.
package cuentas

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/pedidos"
	"app/models"
)

func Pedir(r *web.Request) (models.Pedido, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.cuenta")); err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	pedido, fail := pedidos.PedidoDelUsuario(r)
	if fail != nil {
		return pedido, fail
	}
	if pedido.Estado != models.PedidoAbierto {
		return pedido, web.Invalid("pedido", "La cuenta de este pedido ya fue pedida.")
	}
	if pedido.Rondas == 0 {
		return pedido, web.Invalid("pedido", "El pedido aún no tiene platos.")
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &pedido, db.Values{"estado": models.PedidoPorCobrar}); err != nil {
			return err
		}

		return pedidos.CambiarMesa(ctx, pedido, models.MesaPorCobrar)
	})
	if err != nil {
		return pedido, web.Fail(err)
	}

	return pedido, nil
}

func Store(r *web.Request) *web.Response {
	pedido, fail := Pedir(r)
	if fail != nil {
		return fail
	}

	if pedido.MesaID == nil {
		inertia.Flash(r, "toast", "Cuenta pedida: el pedido pasa a caja")

		return web.RedirectRoute("llevar.show", "sucursal", pedido.SucursalID)
	}
	inertia.Flash(r, "toast", "Cuenta pedida: la mesa pasa a caja")

	return web.RedirectRoute("pedidos.index", "sucursal", pedido.SucursalID)
}
