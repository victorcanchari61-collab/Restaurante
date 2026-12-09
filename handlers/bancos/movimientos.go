package bancos

import (
	"context"
	"errors"
	"slices"
	"strings"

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
	concepto string, operacion *string, userID int64) (models.CuentaMovimiento, error) {
	mov := models.CuentaMovimiento{
		CuentaID: cuentaID, UserID: &userID, Tipo: tipo, Origen: origen, Monto: monto,
		Fecha: fecha, Concepto: concepto, Operacion: operacion,
	}

	return mov, registrar(ctx, &mov)
}

func registrar(ctx context.Context, mov *models.CuentaMovimiento) error {
	if _, err := Activa(ctx, mov.CuentaID); err != nil {
		return err
	}
	if len(mov.Concepto) > 150 {
		mov.Concepto = mov.Concepto[:150]
	}
	mov.Monto = mov.Monto.Round(2)
	mov.Estado = models.MovimientoVigente

	return model.Create(ctx, mov)
}

// Salida es el pago de algo (compra, gasto) desde una cuenta, con fecha de hoy.
func Salida(ctx context.Context, cuentaID int64, origen string, monto numeric.Decimal, concepto string,
	operacion *string, userID int64) (int64, error) {
	mov, err := Mover(ctx, cuentaID, models.CuentaEgreso, origen, monto, date.Of(models.Ahora()), concepto, operacion, userID)
	if err != nil {
		return 0, err
	}

	return mov.ID, nil
}

var (
	// ErrEligeMedio: el método tiene varios medios activos (dos Yape) y no se dijo a cuál entró.
	ErrEligeMedio = errors.New("elige el medio")
	// ErrMedioAjeno: el medio elegido no es de la sucursal, de ese método, o está inactivo.
	ErrMedioAjeno = errors.New("medio ajeno")
)

// MedioDe trae el medio por el que entró un pago: el elegido o, si no se eligió, el único activo
// de ese método en la sucursal. nil si el método no tiene medio (el pago queda solo en la caja).
func MedioDe(ctx context.Context, sucursalID int64, metodo string, elegido *int64) (*models.MedioCobro, error) {
	if !slices.Contains(models.MetodosDigitales, metodo) {
		return nil, nil
	}
	medios, err := model.Query[models.MedioCobro]().
		WhereEq("sucursal_id", sucursalID).WhereEq("metodo", metodo).WhereEq("activo", true).Get(ctx)
	if err != nil {
		return nil, err
	}
	if elegido != nil {
		for _, m := range medios {
			if m.ID == *elegido {
				return &m, nil
			}
		}
		return nil, ErrMedioAjeno
	}
	switch len(medios) {
	case 0:
		return nil, nil
	case 1:
		return &medios[0], nil
	}

	return nil, ErrEligeMedio
}

// Cobrado lleva a la cuenta de su medio de cobro lo que entró por Yape, Plin, tarjeta o
// transferencia. Sin medio (o con su cuenta desactivada) el pago queda solo en la caja.
func Cobrado(ctx context.Context, pago models.Pago, concepto string) error {
	if pago.MedioCobroID == nil {
		return nil
	}
	medio, err := model.Query[models.MedioCobro]().WhereEq("id", *pago.MedioCobroID).First(ctx)
	if err != nil {
		return err
	}
	mov := models.CuentaMovimiento{
		CuentaID: medio.CuentaID, UserID: &pago.UserID, Tipo: models.CuentaIngreso, Origen: models.OrigenVenta,
		Monto: pago.Monto, Fecha: date.Of(models.Ahora()), Concepto: concepto + " · " + medio.Nombre,
		Operacion: pago.Operacion, PagoID: &pago.ID,
	}
	if err := registrar(ctx, &mov); err != ErrInactiva {
		return err
	}

	return nil
}

// Limpia deja el número de operación sin espacios; nil si viene vacío.
func Limpia(operacion *string) *string {
	if operacion == nil {
		return nil
	}
	op := strings.ToUpper(strings.Join(strings.Fields(*operacion), ""))
	if op == "" {
		return nil
	}

	return &op
}

// RevisarOperacion pide el número de operación (si es requerida) y avisa si ya está en la cuenta,
// para no contar dos veces la misma plata.
func RevisarOperacion(ctx context.Context, cuentaID int64, operacion *string, campo string, requerida bool) *web.Response {
	if operacion == nil {
		if requerida {
			return web.Invalid(campo, "Escribe el número de operación.")
		}
		return nil
	}
	repetida, err := model.Query[models.CuentaMovimiento]().WhereEq("cuenta_id", cuentaID).
		WhereEq("operacion", *operacion).WhereEq("estado", models.MovimientoVigente).Exists(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if repetida {
		return web.Invalid(campo, "Ese número de operación ya está registrado en esta cuenta.")
	}

	return nil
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
// efectivo, con su número de operación), nunca de las dos.
func RevisarFuente(ctx context.Context, metodo string, desdeCaja bool, cuentaID *int64, operacion *string) *web.Response {
	return revisarFuente(ctx, "", metodo, desdeCaja, cuentaID, operacion)
}

// revisarFuente es RevisarFuente con los errores en campos con prefijo ("pagos.1.").
func revisarFuente(ctx context.Context, prefijo, metodo string, desdeCaja bool, cuentaID *int64, operacion *string) *web.Response {
	switch {
	case desdeCaja && cuentaID != nil:
		return web.Invalid(prefijo+"cuenta_id", "El pago sale de la caja o de una cuenta, no de las dos.")
	case desdeCaja && metodo != models.PagoEfectivo:
		return web.Invalid(prefijo+"desde_caja", "Solo el efectivo sale de la caja.")
	case cuentaID != nil && metodo == models.PagoEfectivo:
		return web.Invalid(prefijo+"cuenta_id", "El efectivo no sale de una cuenta: elige otro método o la caja.")
	case cuentaID != nil:
		return RevisarOperacion(ctx, *cuentaID, operacion, prefijo+"operacion", true)
	}

	return nil
}

// ErrorDeFuente traduce los errores de sacar plata de la caja o de una cuenta (o de partes que
// no suman el total) en un 422; nil si el error es otro.
func ErrorDeFuente(err error) *web.Response {
	var descuadre NoCuadran
	if errors.As(err, &descuadre) {
		return web.Invalid("pagos", "Los pagos suman S/ "+descuadre.Suma.Round(2).String()+" y el total es S/ "+
			descuadre.Total.Round(2).String()+".")
	}
	switch err {
	case cajas.ErrSinCaja:
		return web.Invalid("desde_caja", "No hay caja abierta en esta sucursal.")
	case ErrInactiva:
		return web.Invalid("cuenta_id", "Esa cuenta no existe o está desactivada.")
	}

	return nil
}
