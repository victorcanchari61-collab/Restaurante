// Package depositos lleva efectivo de la caja abierta de una sucursal a una cuenta: sale de la caja
// y entra al banco en un solo paso.
package depositos

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/models"
	"app/reglas"
)

type DepositoForm struct {
	SucursalID int64           `json:"sucursal_id"`
	Monto      numeric.Decimal `json:"monto"`
	Concepto   *string         `json:"concepto"`
	Operacion  *string         `json:"operacion"`
}

func (f *DepositoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SucursalID, reglas.Requerido).Label("sucursal").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(999999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Concepto, reglas.MaxTexto(100)).Label("concepto"),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
	)
}

// Depositar lo comparten la web y la API.
func Depositar(r *web.Request) (models.CuentaMovimiento, *web.Response) {
	var mov models.CuentaMovimiento
	if err := auth.Authorize(r, models.Can("cuenta.movimiento")); err != nil {
		return mov, web.Fail(err)
	}

	cuenta, fail := bancos.DeRuta(r)
	if fail != nil {
		return mov, fail
	}

	form, err := r.Validate[DepositoForm]()
	if err != nil {
		return mov, web.Fail(err)
	}
	if form.Monto.Sign() <= 0 {
		return mov, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}
	operacion := bancos.Limpia(form.Operacion)
	if fail := bancos.RevisarOperacion(r, cuenta.ID, operacion, "operacion", !cuenta.EsBoveda()); fail != nil {
		return mov, fail
	}
	user := models.CurrentUser(r)
	if !user.EnSucursal(form.SucursalID) {
		return mov, web.Invalid("sucursal_id", "Esa sucursal no es tuya.")
	}
	if cuenta.EsBoveda() && *cuenta.SucursalID != form.SucursalID {
		return mov, web.Invalid("sucursal_id", "A la bóveda solo entra efectivo de la caja de su sucursal.")
	}
	sucursal, err := model.Query[models.Sucursal]().WhereEq("id", form.SucursalID).First(r)
	if db.IsNotFound(err) {
		return mov, web.Invalid("sucursal_id", "Esa sucursal no existe.")
	}
	if err != nil {
		return mov, web.Fail(err)
	}

	concepto := "Depósito de caja · " + sucursal.Nombre
	if form.Concepto != nil && strings.TrimSpace(*form.Concepto) != "" {
		concepto += " · " + strings.TrimSpace(*form.Concepto)
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		egreso, err := cajas.Egreso(ctx, sucursal.ID, user.ID, form.Monto, "Depósito a "+cuenta.Nombre)
		if err != nil {
			return err
		}
		mov, err = bancos.Mover(ctx, cuenta.ID, models.CuentaIngreso, models.OrigenDeposito, form.Monto,
			date.Of(models.Ahora()), concepto, operacion, user.ID)
		if err != nil {
			return err
		}

		return model.Update(ctx, &mov, db.Values{"caja_movimiento_id": egreso})
	})
	switch {
	case err == cajas.ErrSinCaja:
		return mov, web.Invalid("sucursal_id", "Esa sucursal no tiene caja abierta.")
	case err == bancos.ErrInactiva:
		return mov, web.Invalid("monto", "Esta cuenta está desactivada.")
	case err != nil:
		return mov, web.Fail(err)
	}

	return mov, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Depositar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Depósito registrado")

	return web.Back()
}
