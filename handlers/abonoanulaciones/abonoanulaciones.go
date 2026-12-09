// Package abonoanulaciones anula un abono registrado por error: la plata sale de donde entró y el
// cliente vuelve a deberla.
package abonoanulaciones

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/porcobrar"
	"app/models"
	"app/reglas"
)

type AnulacionForm struct {
	Motivo string `json:"motivo"`
}

func (f *AnulacionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, reglas.Requerido, reglas.MaxTexto(255)).Label("motivo"),
	)
}

// Anular lo comparten la web y la API.
func Anular(r *web.Request) (models.Abono, *web.Response) {
	if err := auth.Authorize(r, models.Can("porcobrar.anular")); err != nil {
		return models.Abono{}, web.Fail(err)
	}

	abono, err := model.FromRoute[models.Abono](r, "abono")
	if err != nil {
		return abono, web.Fail(err)
	}
	cuenta, err := model.Query[models.CuentaPorCobrar]().WhereEq("id", abono.CuentaPorCobrarID).First(r)
	if err != nil {
		return abono, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(cuenta.SucursalID) {
		return abono, web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return abono, web.Fail(err)
	}

	var fail *web.Response
	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if cuenta, err = porcobrar.Bloqueada(ctx, cuenta.ID); err != nil {
			return err
		}
		if abono, err = model.Query[models.Abono]().WhereEq("id", abono.ID).First(ctx); err != nil {
			return err
		}
		if abono.Estado == models.AbonoAnulado {
			fail = web.Invalid("motivo", "Este abono ya está anulado.")
			return nil
		}
		return porcobrar.AnularAbono(ctx, &cuenta, &abono, userID, form.Motivo)
	})
	if err != nil {
		return abono, web.Fail(err)
	}

	return abono, fail
}

func Store(r *web.Request) *web.Response {
	if _, fail := Anular(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Abono anulado")

	return web.Back()
}
