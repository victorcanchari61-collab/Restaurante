package porcobrar

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/models"
)

// Destino es adonde entra un abono: el efectivo a la caja abierta de la sucursal; lo demás a una
// cuenta, con su N° de operación.
type Destino struct {
	Metodo    string
	CuentaID  *int64
	Operacion *string
}

// Abonar registra un pago del cliente a cuenta de lo que debe, con la entrada de la plata en la
// caja (o cajas.ErrSinCaja) o en la cuenta (o bancos.ErrInactiva). Cuando ya no debe nada, la
// cuenta queda pagada. Debe correr en una transacción, con la cuenta bloqueada.
func Abonar(ctx context.Context, cuenta *models.CuentaPorCobrar, destino Destino, monto numeric.Decimal,
	userID int64, nota *string) (models.Abono, error) {
	abono := models.Abono{
		CuentaPorCobrarID: cuenta.ID, UserID: &userID, Metodo: destino.Metodo, Monto: monto.Round(2),
		Nota: nota, Estado: models.AbonoVigente,
	}
	concepto, err := conceptoDe(ctx, *cuenta)
	if err != nil {
		return abono, err
	}

	if destino.CuentaID != nil {
		mov, err := bancos.Mover(ctx, *destino.CuentaID, models.CuentaIngreso, models.OrigenCobranza, abono.Monto,
			date.Of(models.Ahora()), concepto, destino.Operacion, userID)
		if err != nil {
			return abono, err
		}
		abono.CuentaMovimientoID = &mov.ID
	} else {
		ingreso, err := cajas.Ingreso(ctx, cuenta.SucursalID, userID, abono.Monto, concepto)
		if err != nil {
			return abono, err
		}
		abono.CajaMovimientoID = &ingreso
	}
	if err := model.Create(ctx, &abono); err != nil {
		return abono, err
	}

	return abono, sumar(ctx, cuenta, abono.Monto)
}

// AnularAbono deja sin efecto el abono: su entrada al banco se anula y su efectivo sale de la caja
// si esa caja sigue abierta. Lo abonado vuelve a deberse. Debe correr en una transacción, con la
// cuenta bloqueada.
func AnularAbono(ctx context.Context, cuenta *models.CuentaPorCobrar, abono *models.Abono, userID int64, motivo string) error {
	if abono.CuentaMovimientoID != nil {
		if err := bancos.Anular(ctx, *abono.CuentaMovimientoID, userID); err != nil {
			return err
		}
	}
	if abono.CajaMovimientoID != nil {
		if err := cajas.Devolver(ctx, *abono.CajaMovimientoID, userID, fmt.Sprintf("Abono #%d anulado", abono.ID)); err != nil {
			return err
		}
	}
	err := model.Update(ctx, abono, db.Values{
		"estado":           models.AbonoAnulado,
		"anulado_en":       time.Now(),
		"motivo_anulacion": strings.TrimSpace(motivo),
	})
	if err != nil {
		return err
	}

	return sumar(ctx, cuenta, abono.Monto.Neg())
}

// Anular da por perdida (o deshecha) la deuda; solo sin abonos vigentes, que se anulan antes.
func Anular(ctx context.Context, cuenta *models.CuentaPorCobrar, motivo string) error {
	return model.Update(ctx, cuenta, db.Values{
		"estado":           models.PorCobrarAnulada,
		"anulada_en":       time.Now(),
		"motivo_anulacion": strings.TrimSpace(motivo),
	})
}

// Bloqueada vuelve a leer la cuenta bloqueándola, para que dos abonos a la vez no pasen su saldo.
func Bloqueada(ctx context.Context, id int64) (models.CuentaPorCobrar, error) {
	return model.Query[models.CuentaPorCobrar]().WhereEq("id", id).LockForUpdate().First(ctx)
}

func sumar(ctx context.Context, cuenta *models.CuentaPorCobrar, monto numeric.Decimal) error {
	abonado := cuenta.Abonado.Add(monto).Round(2)
	estado := models.PorCobrarPendiente
	if abonado.Cmp(cuenta.Monto) >= 0 {
		estado = models.PorCobrarPagada
	}

	return model.Update(ctx, cuenta, db.Values{"abonado": abonado, "estado": estado})
}

func conceptoDe(ctx context.Context, cuenta models.CuentaPorCobrar) (string, error) {
	cliente, err := model.Query[models.Cliente]().WhereEq("id", cuenta.ClienteID).First(ctx)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("Cobranza #%d · %s", cuenta.ID, cliente.Nombre), nil
}
