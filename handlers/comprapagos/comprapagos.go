// Package comprapagos abona a lo que se le debe a un proveedor por una compra.
package comprapagos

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
	"app/handlers/compras"
	"app/models"
	"app/reglas"
)

type PagoForm struct {
	Metodo    string          `json:"metodo"`
	Monto     numeric.Decimal `json:"monto"`
	DesdeCaja bool            `json:"desde_caja"`
	CuentaID  *int64          `json:"cuenta_id"`
	Operacion *string         `json:"operacion"`
	Nota      *string         `json:"nota"`
}

func (f *PagoForm) Rules() validation.Rules {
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
func Abonar(r *web.Request) (models.CompraPago, *web.Response) {
	var pago models.CompraPago
	if err := auth.Authorize(r, models.Can("compra.pagar")); err != nil {
		return pago, web.Fail(err)
	}

	compra, fail := compras.DelUsuario(r)
	if fail != nil {
		return pago, fail
	}
	if compra.Estado == models.CompraAnulada {
		return pago, web.Invalid("monto", "Esta compra está anulada.")
	}

	form, err := r.Validate[PagoForm]()
	if err != nil {
		return pago, web.Fail(err)
	}
	debe := compra.Debe()
	if form.Monto.Sign() <= 0 {
		return pago, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}
	if form.Monto.Round(2).Cmp(debe) > 0 {
		return pago, web.Invalid("monto", "Es más de lo que se debe (S/ "+debe.Round(2).String()+").")
	}
	if fail := bancos.RevisarFuente(r, form.Metodo, form.DesdeCaja, form.CuentaID, bancos.Limpia(form.Operacion)); fail != nil {
		return pago, fail
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		fuente := compras.Pago{Metodo: form.Metodo, DesdeCaja: form.DesdeCaja, CuentaID: form.CuentaID, Operacion: bancos.Limpia(form.Operacion)}
		pago, err = compras.Pagar(ctx, &compra, fuente, form.Monto, userID, activos.Limpio(form.Nota))
		return err
	})
	if fail := bancos.ErrorDeFuente(err); fail != nil {
		return pago, fail
	}
	if err != nil {
		return pago, web.Fail(err)
	}

	return pago, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Abonar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Pago registrado")

	return web.Back()
}
