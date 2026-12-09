// Package planillaanulaciones anula un pago al personal: su gasto se anula y, si era un sueldo,
// los adelantos que descontó vuelven a quedar pendientes.
package planillaanulaciones

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/gastos"
	"app/handlers/planilla"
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
func Anular(r *web.Request) (models.EmpleadoPago, *web.Response) {
	if err := auth.Authorize(r, models.Can("planilla.anular")); err != nil {
		return models.EmpleadoPago{}, web.Fail(err)
	}

	pago, fail := planilla.DelUsuario(r)
	if fail != nil {
		return pago, fail
	}
	if pago.Estado == models.PagoAnulado {
		return pago, web.Invalid("motivo", "Este pago ya está anulado.")
	}
	if pago.DescontadoEn != nil {
		return pago, web.Invalid("motivo", fmt.Sprintf("Este adelanto ya se descontó en el pago #%d; anula ese sueldo primero.", *pago.DescontadoEn))
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return pago, web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if pago.GastoID != nil {
			gasto, err := model.Query[models.Gasto]().WhereEq("id", *pago.GastoID).First(ctx)
			if err != nil {
				return err
			}
			if gasto.Estado != models.GastoAnulado {
				if err := gastos.Anular(ctx, &gasto, userID, form.Motivo); err != nil {
					return err
				}
			}
		}
		if _, err := model.Query[models.EmpleadoPago]().WhereEq("descontado_en", pago.ID).
			Update(ctx, db.Values{"descontado_en": nil}); err != nil {
			return err
		}

		return model.Update(ctx, &pago, db.Values{"estado": models.PagoAnulado})
	})
	if err != nil {
		return pago, web.Fail(err)
	}

	return pago, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Anular(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Pago anulado")

	return web.Back()
}
