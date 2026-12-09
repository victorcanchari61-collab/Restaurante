package cajas

import (
	"context"
	"errors"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// ErrSinCaja: se quiso sacar efectivo de la caja y la sucursal no tiene una abierta.
var ErrSinCaja = errors.New("no hay caja abierta")

// Egreso saca efectivo de la caja abierta de la sucursal para un pago (compra, gasto) y devuelve
// el movimiento registrado.
func Egreso(ctx context.Context, sucursalID, userID int64, monto numeric.Decimal, concepto string) (int64, error) {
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
	egreso := models.CajaMovimiento{
		CajaID: caja.ID, UserID: userID, Tipo: models.MovimientoEgreso, Monto: monto.Round(2), Concepto: concepto,
	}

	if err := model.Create(ctx, &egreso); err != nil {
		return 0, err
	}

	return egreso.ID, nil
}

// Devolver reingresa un egreso anulado a su caja si esa caja sigue abierta; si ya se cerró, el
// arqueo de ese turno queda como fue.
func Devolver(ctx context.Context, egresoID, userID int64, concepto string) error {
	egreso, err := model.Query[models.CajaMovimiento]().WhereEq("id", egresoID).First(ctx)
	if err != nil {
		return err
	}
	abierta, err := model.Query[models.Caja]().WhereEq("id", egreso.CajaID).WhereEq("estado", models.CajaAbierta).Exists(ctx)
	if err != nil || !abierta {
		return err
	}

	return model.Create(ctx, &models.CajaMovimiento{
		CajaID: egreso.CajaID, UserID: userID, Tipo: models.MovimientoIngreso, Monto: egreso.Monto, Concepto: concepto,
	})
}
