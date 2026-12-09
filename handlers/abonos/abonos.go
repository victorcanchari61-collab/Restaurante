// Package abonos cobra a cuenta de lo que un cliente debe por una venta al crédito.
package abonos

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/porcobrar"
	"app/models"
	"app/reglas"
)

type AbonoForm struct {
	Metodo    string          `json:"metodo"`
	Monto     numeric.Decimal `json:"monto"`
	CuentaID  *int64          `json:"cuenta_id"`
	Operacion *string         `json:"operacion"`
	Nota      *string         `json:"nota"`
}

func (f *AbonoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Metodo, reglas.Requerido, reglas.Opcion(models.MetodosPago...)).Label("método de pago"),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.CuentaID).Label("cuenta").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&f.Nota, reglas.MaxTexto(150)).Label("nota"),
	)
}

// Abonar lo comparten la web y la API.
func Abonar(r *web.Request) (models.Abono, *web.Response) {
	var abono models.Abono
	if err := auth.Authorize(r, models.Can("porcobrar.cobrar")); err != nil {
		return abono, web.Fail(err)
	}

	cuenta, fail := porcobrar.DelUsuario(r)
	if fail != nil {
		return abono, fail
	}

	form, err := r.Validate[AbonoForm]()
	if err != nil {
		return abono, web.Fail(err)
	}
	if form.Monto.Sign() <= 0 {
		return abono, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}
	destino, fail := destinoDe(r, form)
	if fail != nil {
		return abono, fail
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if cuenta, err = porcobrar.Bloqueada(ctx, cuenta.ID); err != nil {
			return err
		}
		if fail = alcanza(cuenta, form.Monto); fail != nil {
			return nil
		}
		abono, err = porcobrar.Abonar(ctx, &cuenta, destino, form.Monto, userID, activos.Limpio(form.Nota))
		return err
	})
	switch err {
	case nil:
		return abono, fail
	case cajas.ErrSinCaja:
		return abono, web.Invalid("metodo", "No hay caja abierta en esta sucursal: ábrela o cobra a una cuenta.")
	case bancos.ErrInactiva:
		return abono, web.Invalid("cuenta_id", "Esa cuenta no existe o está desactivada.")
	}

	return abono, web.Fail(err)
}

// destinoDe valida adonde entra la plata: el efectivo a la caja; lo demás a una cuenta, con su
// N° de operación, que no puede repetirse en esa cuenta.
func destinoDe(ctx context.Context, form AbonoForm) (porcobrar.Destino, *web.Response) {
	destino := porcobrar.Destino{Metodo: form.Metodo}
	if form.Metodo == models.PagoEfectivo {
		if form.CuentaID != nil {
			return destino, web.Invalid("cuenta_id", "El efectivo entra a la caja, no a una cuenta.")
		}
		return destino, nil
	}
	if form.CuentaID == nil {
		return destino, web.Invalid("cuenta_id", "Elige a qué cuenta entró.")
	}

	destino.CuentaID, destino.Operacion = form.CuentaID, bancos.Limpia(form.Operacion)

	return destino, bancos.RevisarOperacion(ctx, *destino.CuentaID, destino.Operacion, "operacion", true)
}

func alcanza(cuenta models.CuentaPorCobrar, monto numeric.Decimal) *web.Response {
	if cuenta.Estado != models.PorCobrarPendiente {
		return web.Invalid("monto", "Esta cuenta ya no tiene saldo por cobrar.")
	}
	if saldo := cuenta.Saldo(); monto.Round(2).Cmp(saldo) > 0 {
		return web.Invalid("monto", "Es más de lo que se debe (S/ "+saldo.String()+").")
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Abonar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Abono registrado")

	return web.Back()
}
