// Package cuentamovimientos registra a mano una entrada o salida en una cuenta: intereses,
// comisiones, un cobro que llegó por transferencia.
package cuentamovimientos

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/models"
	"app/reglas"
)

type MovimientoForm struct {
	Tipo      string          `json:"tipo"`
	Monto     numeric.Decimal `json:"monto"`
	Fecha     *date.Date      `json:"fecha"`
	Concepto  string          `json:"concepto"`
	Operacion *string         `json:"operacion"`
}

func (f *MovimientoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.CuentaIngreso, models.CuentaEgreso)).Label("tipo"),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(999999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Concepto, reglas.Requerido, reglas.MaxTexto(150)).Label("concepto"),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
	)
}

// Fecha toma la fecha del formulario (hoy si no viene) y responde 422 si es futura.
func Fecha(f *date.Date) (date.Date, *web.Response) {
	hoy := date.Of(models.Ahora())
	if f == nil {
		return hoy, nil
	}
	if hoy.Before(*f) {
		return *f, web.Invalid("fecha", "La fecha no puede ser futura.")
	}

	return *f, nil
}

// Registrar lo comparten la web y la API.
func Registrar(r *web.Request) (models.CuentaMovimiento, *web.Response) {
	var mov models.CuentaMovimiento
	if err := auth.Authorize(r, models.Can("cuenta.movimiento")); err != nil {
		return mov, web.Fail(err)
	}

	cuenta, fail := bancos.DeRuta(r)
	if fail != nil {
		return mov, fail
	}

	form, err := r.Validate[MovimientoForm]()
	if err != nil {
		return mov, web.Fail(err)
	}
	if form.Monto.Sign() <= 0 {
		return mov, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}
	fecha, fail := Fecha(form.Fecha)
	if fail != nil {
		return mov, fail
	}
	operacion := bancos.Limpia(form.Operacion)
	if fail := bancos.RevisarOperacion(r, cuenta.ID, operacion, "operacion", !cuenta.EsBoveda()); fail != nil {
		return mov, fail
	}

	mov, err = bancos.Mover(r, cuenta.ID, form.Tipo, models.OrigenManual, form.Monto, fecha,
		strings.TrimSpace(form.Concepto), operacion, models.CurrentUser(r).ID)
	switch err {
	case bancos.ErrInactiva:
		return mov, web.Invalid("monto", "Esta cuenta está desactivada.")
	case cajas.ErrBovedaSinSaldo:
		return mov, web.Invalid("monto", "La bóveda no tiene ese efectivo.")
	}
	if err != nil {
		return mov, web.Fail(err)
	}

	return mov, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Registrar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Movimiento registrado")

	return web.Back()
}
