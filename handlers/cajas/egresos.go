package cajas

import (
	"context"
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// ErrSinCaja: se quiso mover efectivo de la caja y la sucursal no tiene una abierta.
var ErrSinCaja = errors.New("no hay caja abierta")

// Egreso saca efectivo de la caja abierta de la sucursal para un pago (compra, gasto) y devuelve
// el movimiento registrado.
func Egreso(ctx context.Context, sucursalID, userID int64, monto numeric.Decimal, concepto string) (int64, error) {
	return mover(ctx, sucursalID, userID, models.MovimientoEgreso, monto, concepto)
}

// Ingreso mete a la caja abierta de la sucursal el efectivo que se cobra fuera de una venta (un
// abono de un cliente) y devuelve el movimiento registrado.
func Ingreso(ctx context.Context, sucursalID, userID int64, monto numeric.Decimal, concepto string) (int64, error) {
	return mover(ctx, sucursalID, userID, models.MovimientoIngreso, monto, concepto)
}

func mover(ctx context.Context, sucursalID, userID int64, tipo string, monto numeric.Decimal, concepto string) (int64, error) {
	caja, err := Abierta(ctx, sucursalID)
	if err != nil {
		return 0, err
	}
	if caja == nil {
		return 0, ErrSinCaja
	}
	if len(concepto) > 120 {
		concepto = concepto[:120]
	}
	mov := models.CajaMovimiento{CajaID: caja.ID, UserID: userID, Tipo: tipo, Monto: monto.Round(2), Concepto: concepto}
	if err := model.Create(ctx, &mov); err != nil {
		return 0, err
	}

	return mov.ID, nil
}

// Devolver deshace un movimiento anulado en su caja (un egreso vuelve a entrar, un ingreso vuelve
// a salir) si esa caja sigue abierta; si ya se cerró, el arqueo de ese turno queda como fue.
func Devolver(ctx context.Context, movimientoID, userID int64, concepto string) error {
	mov, err := model.Query[models.CajaMovimiento]().WhereEq("id", movimientoID).First(ctx)
	if err != nil {
		return err
	}
	abierta, err := model.Query[models.Caja]().WhereEq("id", mov.CajaID).WhereEq("estado", models.CajaAbierta).Exists(ctx)
	if err != nil || !abierta {
		return err
	}

	contrario := models.MovimientoIngreso
	if mov.Tipo == models.MovimientoIngreso {
		contrario = models.MovimientoEgreso
	}

	return model.Create(ctx, &models.CajaMovimiento{
		CajaID: mov.CajaID, UserID: userID, Tipo: contrario, Monto: mov.Monto, Concepto: concepto,
	})
}
