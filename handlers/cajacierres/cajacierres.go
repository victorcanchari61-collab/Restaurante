// Package cajacierres cierra el turno de caja: se cuenta el efectivo y queda la diferencia con lo esperado.
package cajacierres

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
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

type CierreForm struct {
	MontoContado numeric.Decimal `json:"monto_contado"`
	Nota         *string         `json:"nota"`
}

func (f *CierreForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MontoContado, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("efectivo contado").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

func Cerrar(r *web.Request) (models.Caja, *web.Response) {
	if err := auth.Authorize(r, models.Can("caja.cerrar")); err != nil {
		return models.Caja{}, web.Fail(err)
	}

	caja, fail := cajas.CajaDelUsuario(r)
	if fail != nil {
		return caja, fail
	}

	form, err := r.Validate[CierreForm]()
	if err != nil {
		return caja, web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		// Bloquea la caja: no se cobra en ella mientras se cierra.
		caja, err = model.Query[models.Caja]().WhereEq("id", caja.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if caja.Estado != models.CajaAbierta {
			fail = web.Invalid("monto_contado", "Esta caja ya está cerrada.")
			return nil
		}

		turno, err := cajas.CargarTurno(ctx, caja)
		if err != nil {
			return err
		}

		return model.Update(ctx, &caja, db.Values{
			"estado":         models.CajaCerrada,
			"monto_esperado": turno.Resumen.EfectivoEsperado,
			"monto_contado":  form.MontoContado,
			"nota":           form.Nota,
			"cerrada_en":     time.Now(),
			"cerrada_por":    models.CurrentUser(r).ID,
		})
	})
	if err != nil {
		return caja, web.Fail(err)
	}

	return caja, fail
}

func Store(r *web.Request) *web.Response {
	caja, fail := Cerrar(r)
	if fail != nil {
		return fail
	}

	diferencia := caja.MontoContado.Sub(*caja.MontoEsperado)
	switch diferencia.Sign() {
	case 0:
		inertia.Flash(r, "toast", "Caja cerrada: cuadra exacto")
	case 1:
		inertia.Flash(r, "toast", "Caja cerrada: sobran S/ "+diferencia.Round(2).String())
	default:
		inertia.Flash(r, "toast", "Caja cerrada: faltan S/ "+diferencia.Abs().Round(2).String())
	}

	return web.Back()
}
