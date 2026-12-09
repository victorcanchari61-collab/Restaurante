// Package gastoanulaciones anula un gasto registrado por error; el efectivo vuelve a la caja si
// esa caja sigue abierta.
package gastoanulaciones

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/cajas"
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

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return gasto, web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if gasto.CajaMovimientoID != nil {
			concepto := fmt.Sprintf("Gasto #%d anulado", gasto.ID)
			if err := cajas.Devolver(ctx, *gasto.CajaMovimientoID, userID, concepto); err != nil {
				return err
			}
		}

		return model.Update(ctx, &gasto, db.Values{
			"estado":           models.GastoAnulado,
			"anulado_en":       time.Now(),
			"motivo_anulacion": strings.TrimSpace(form.Motivo),
		})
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
