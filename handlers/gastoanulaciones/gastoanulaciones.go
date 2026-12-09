// Package gastoanulaciones anula un gasto registrado por error; el efectivo vuelve a la caja si
// esa caja sigue abierta.
package gastoanulaciones

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/gastos"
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
func Anular(r *web.Request) (models.Gasto, *web.Response) {
	if err := auth.Authorize(r, models.Can("gasto.anular")); err != nil {
		return models.Gasto{}, web.Fail(err)
	}

	gasto, fail := gastos.DelUsuario(r)
	if fail != nil {
		return gasto, fail
	}
	if gasto.Estado == models.GastoAnulado {
		return gasto, web.Invalid("motivo", "Este gasto ya está anulado.")
	}

	dePlanilla, err := model.Query[models.EmpleadoPago]().
		WhereEq("gasto_id", gasto.ID).WhereEq("estado", models.PagoRegistrado).Exists(r)
	if err != nil {
		return gasto, web.Fail(err)
	}
	if dePlanilla {
		return gasto, web.Invalid("motivo", "Este gasto es un pago al personal: anúlalo desde Pagos al personal.")
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return gasto, web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		return gastos.Anular(ctx, &gasto, userID, form.Motivo)
	})
	if err != nil {
		return gasto, web.Fail(err)
	}

	return gasto, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Anular(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Gasto anulado")

	return web.Back()
}
