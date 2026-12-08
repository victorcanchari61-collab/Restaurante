// Package cajamovimientos registra el efectivo que entra o sale de la caja sin ser una venta.
package cajamovimientos

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/cajas"
	"app/models"
	"app/reglas"
)

type MovimientoForm struct {
	Tipo     string          `json:"tipo"`
	Monto    numeric.Decimal `json:"monto"`
	Concepto string          `json:"concepto"`
}

func (f *MovimientoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.MovimientoIngreso, models.MovimientoEgreso)).Label("tipo"),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Concepto, reglas.Requerido, reglas.MaxTexto(120)).Label("concepto"),
	)
}

func Registrar(r *web.Request) (models.CajaMovimiento, *web.Response) {
	if err := auth.Authorize(r, models.Can("caja.movimiento")); err != nil {
		return models.CajaMovimiento{}, web.Fail(err)
	}

	caja, fail := cajas.CajaDelUsuario(r)
	if fail != nil {
		return models.CajaMovimiento{}, fail
	}
	if caja.Estado != models.CajaAbierta {
		return models.CajaMovimiento{}, web.Invalid("monto", "La caja ya está cerrada.")
	}

	form, err := r.Validate[MovimientoForm]()
	if err != nil {
		return models.CajaMovimiento{}, web.Fail(err)
	}
	if form.Monto.Sign() <= 0 {
		return models.CajaMovimiento{}, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}

	movimiento := models.CajaMovimiento{
		CajaID:   caja.ID,
		UserID:   models.CurrentUser(r).ID,
		Tipo:     form.Tipo,
		Monto:    form.Monto,
		Concepto: form.Concepto,
	}
	if err := model.Create(r, &movimiento); err != nil {
		return movimiento, web.Fail(err)
	}

	return movimiento, nil
}

func Store(r *web.Request) *web.Response {
	movimiento, fail := Registrar(r)
	if fail != nil {
		return fail
	}

	if movimiento.Tipo == models.MovimientoIngreso {
		inertia.Flash(r, "toast", "Ingreso registrado")
	} else {
		inertia.Flash(r, "toast", "Egreso registrado")
	}

	return web.Back()
}
