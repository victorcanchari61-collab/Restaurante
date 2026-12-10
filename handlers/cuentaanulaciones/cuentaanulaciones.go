// Package cuentaanulaciones anula un movimiento de cuenta hecho aquí (a mano, transferencia o
// depósito). Los que vienen de una compra, un gasto o un abono se anulan desde ellos.
package cuentaanulaciones

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/models"
)

// Anular lo comparten la web y la API.
func Anular(r *web.Request) (models.CuentaMovimiento, *web.Response) {
	if err := auth.Authorize(r, models.Can("cuenta.movimiento")); err != nil {
		return models.CuentaMovimiento{}, web.Fail(err)
	}

	mov, err := model.FromRoute[models.CuentaMovimiento](r, "movimiento")
	if err != nil {
		return mov, web.Fail(err)
	}
	cuenta, err := model.Query[models.Cuenta]().WhereEq("id", mov.CuentaID).First(r)
	if err != nil {
		return mov, web.Fail(err)
	}
	if !bancos.Visible(r, cuenta) {
		return mov, web.Abort(http.StatusNotFound)
	}
	switch {
	case mov.Estado == models.MovimientoAnulado:
		return mov, web.Invalid("movimiento", "Este movimiento ya está anulado.")
	case mov.Origen == models.OrigenCompra, mov.Origen == models.OrigenDetraccion:
		return mov, web.Invalid("movimiento", "Este movimiento es el pago de una compra: anula la compra.")
	case mov.Origen == models.OrigenGasto:
		return mov, web.Invalid("movimiento", "Este movimiento es un gasto: anúlalo desde Gastos o Pagos al personal.")
	case mov.Origen == models.OrigenCobranza:
		return mov, web.Invalid("movimiento", "Este movimiento es un abono de un cliente: anúlalo desde Cuentas por cobrar.")
	case mov.Origen == models.OrigenCierre, mov.Origen == models.OrigenApertura:
		return mov, web.Invalid("movimiento", "Este movimiento es del cierre o la apertura de una caja: no se anula.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		return bancos.Anular(ctx, mov.ID, models.CurrentUser(r).ID)
	})
	if err == cajas.ErrBovedaSinSaldo {
		return mov, web.Invalid("movimiento", "El efectivo de este movimiento ya salió de la bóveda.")
	}
	if err != nil {
		return mov, web.Fail(err)
	}
	mov.Estado = models.MovimientoAnulado

	return mov, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Anular(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Movimiento anulado")

	return web.Back()
}
