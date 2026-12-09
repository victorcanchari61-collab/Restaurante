package bancos

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/handlers/cajas"
	"app/models"
)

// ErrInactiva: se quiso mover plata de una cuenta que no existe o está desactivada.
var ErrInactiva = errors.New("cuenta inactiva")

// Activa trae la cuenta si existe y está activa; si no, ErrInactiva.
func Activa(ctx context.Context, id int64) (models.Cuenta, error) {
	cuenta, err := model.Query[models.Cuenta]().WhereEq("id", id).WhereEq("activo", true).First(ctx)
	if db.IsNotFound(err) {
		return cuenta, ErrInactiva
	}

	return cuenta, err
}

// Mover registra una entrada o salida en la cuenta (que debe estar activa).
func Mover(ctx context.Context, cuentaID int64, tipo, origen string, monto numeric.Decimal, fecha date.Date,
	concepto string, userID int64) (models.CuentaMovimiento, error) {
	if _, err := Activa(ctx, cuentaID); err != nil {
		return models.CuentaMovimiento{}, err
	}
	if len(concepto) > 150 {
		concepto = concepto[:150]
	}
	mov := models.CuentaMovimiento{
		CuentaID: cuentaID, UserID: &userID, Tipo: tipo, Origen: origen, Monto: monto.Round(2),
		Fecha: fecha, Concepto: concepto, Estado: models.MovimientoVigente,
	}

	return mov, model.Create(ctx, &mov)
}

// Salida es el pago de algo (compra, gasto) desde una cuenta, con fecha de hoy.
func Salida(ctx context.Context, cuentaID int64, origen string, monto numeric.Decimal, concepto string, userID int64) (int64, error) {
	mov, err := Mover(ctx, cuentaID, models.CuentaEgreso, origen, monto, date.Of(models.Ahora()), concepto, userID)
	if err != nil {
		return 0, err
	}

	return mov.ID, nil
}

// Anular deja sin efecto el movimiento, y también su pareja si es una transferencia. Si era un
// depósito de la caja, el efectivo vuelve a esa caja si sigue abierta.
func Anular(ctx context.Context, movID, userID int64) error {
	mov, err := model.Query[models.CuentaMovimiento]().WhereEq("id", movID).First(ctx)
	if err != nil || mov.Estado == models.MovimientoAnulado {
		return err
	}

	ids := []int64{mov.ID}
	if mov.ParejaID != nil {
		ids = append(ids, *mov.ParejaID)
	}
	if _, err := model.Query[models.CuentaMovimiento]().WhereIn("id", ids).
		Update(ctx, db.Values{"estado": models.MovimientoAnulado}); err != nil {
		return err
	}
	if mov.CajaMovimientoID != nil {
		return cajas.Devolver(ctx, *mov.CajaMovimientoID, userID, "Depósito anulado: "+mov.Concepto)
	}

	return nil
}

// Saldo es el inicial más lo que entró menos lo que salió, sin lo anulado.
func Saldo(ctx context.Context, cuenta models.Cuenta) (numeric.Decimal, error) {
	suma := func(tipo string) (numeric.Decimal, error) {
		return model.Query[models.CuentaMovimiento]().
			WhereEq("cuenta_id", cuenta.ID).WhereEq("tipo", tipo).WhereEq("estado", models.MovimientoVigente).
			Sum[numeric.Decimal](ctx, "monto")
	}
	entro, err := suma(models.CuentaIngreso)
	if err != nil {
		return entro, err
	}
	salio, err := suma(models.CuentaEgreso)
	if err != nil {
		return salio, err
	}

	return cuenta.SaldoInicial.Add(entro).Sub(salio).Round(2), nil
}

// RevisarFuente valida de dónde sale un pago: de la caja (solo efectivo) o de una cuenta (no
// efectivo), nunca de las dos.
func RevisarFuente(metodo string, desdeCaja bool, cuentaID *int64) *web.Response {
	switch {
	case desdeCaja && cuentaID != nil:
		return web.Invalid("cuenta_id", "El pago sale de la caja o de una cuenta, no de las dos.")
	case desdeCaja && metodo != models.PagoEfectivo:
		return web.Invalid("desde_caja", "Solo el efectivo sale de la caja.")
	case cuentaID != nil && metodo == models.PagoEfectivo:
		return web.Invalid("cuenta_id", "El efectivo no sale de una cuenta: elige otro método o la caja.")
	}

	return nil
}

// ErrorDeFuente traduce los errores de sacar plata de la caja o de una cuenta en un 422; nil si
// el error es otro.
func ErrorDeFuente(err error) *web.Response {
	switch err {
	case cajas.ErrSinCaja:
		return web.Invalid("desde_caja", "No hay caja abierta en esta sucursal.")
	case ErrInactiva:
		return web.Invalid("cuenta_id", "Esa cuenta no existe o está desactivada.")
	}

	return nil
}
