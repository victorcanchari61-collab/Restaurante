package cajas

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

// ErrBovedaSinSaldo: se quiso sacar de la bóveda más efectivo del que tiene.
var ErrBovedaSinSaldo = errors.New("la bóveda no tiene ese efectivo")

// BovedaDe es la bóveda de la sucursal; nil si aún no tiene (se crea con su primer cierre).
func BovedaDe(ctx context.Context, sucursalID int64) (*models.Cuenta, error) {
	boveda, err := model.Query[models.Cuenta]().
		WhereEq("tipo", models.CuentaBoveda).WhereEq("sucursal_id", sucursalID).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &boveda, nil
}

// Boveda trae la bóveda de la sucursal y la crea si aún no tiene.
func Boveda(ctx context.Context, sucursalID int64) (models.Cuenta, error) {
	existente, err := BovedaDe(ctx, sucursalID)
	if err != nil {
		return models.Cuenta{}, err
	}
	if existente != nil {
		return *existente, nil
	}

	sucursal, err := model.Query[models.Sucursal]().WhereEq("id", sucursalID).First(ctx)
	if err != nil {
		return models.Cuenta{}, err
	}
	nombre := []rune("Bóveda – " + sucursal.Nombre)
	if len(nombre) > 100 {
		nombre = nombre[:100]
	}
	boveda := models.Cuenta{Nombre: string(nombre), Tipo: models.CuentaBoveda, SucursalID: &sucursalID, Activo: true}

	return boveda, model.Create(ctx, &boveda)
}

// Alcanza revisa, bloqueando la cuenta hasta el fin de la transacción, que una bóveda tenga al
// menos ese monto: su saldo nunca queda en negativo. Las otras cuentas no se revisan.
func Alcanza(ctx context.Context, cuentaID int64, monto numeric.Decimal) error {
	cuenta, err := model.Query[models.Cuenta]().WhereEq("id", cuentaID).LockForUpdate().First(ctx)
	if err != nil || !cuenta.EsBoveda() {
		return err
	}
	saldo, err := cuenta.Saldo(ctx)
	if err != nil {
		return err
	}
	if saldo.Cmp(monto) < 0 {
		return ErrBovedaSinSaldo
	}

	return nil
}

// MoverBoveda registra la entrada (cierre) o salida (apertura) de efectivo de la caja en la bóveda.
func MoverBoveda(ctx context.Context, boveda models.Cuenta, caja models.Caja, tipo, origen string,
	monto numeric.Decimal, concepto string, userID int64) error {
	return model.Create(ctx, &models.CuentaMovimiento{
		CuentaID: boveda.ID, UserID: &userID, Tipo: tipo, Origen: origen, Monto: monto.Round(2),
		Fecha: date.Of(models.Ahora()), Concepto: concepto, CajaID: &caja.ID, Estado: models.MovimientoVigente,
	})
}
