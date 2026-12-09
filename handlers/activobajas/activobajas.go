// Package activobajas da de baja un bien (malogrado sin arreglo, perdido, robado o vendido):
// deja de contarse, pero su hoja de vida se conserva.
package activobajas

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/models"
	"app/reglas"
)

type BajaForm struct {
	Motivo string `json:"motivo"`
}

func (f *BajaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Motivo, reglas.Requerido, reglas.MaxTexto(255)).Label("motivo"),
	)
}

// DarDeBaja lo comparten la web y la API.
func DarDeBaja(r *web.Request) (models.Activo, *web.Response) {
	if err := auth.Authorize(r, models.Can("activo.baja")); err != nil {
		return models.Activo{}, web.Fail(err)
	}

	activo, fail := activos.DelUsuario(r)
	if fail != nil {
		return activo, fail
	}
	if activo.Estado == models.ActivoBaja {
		return activo, web.Invalid("motivo", "Este bien ya fue dado de baja.")
	}

	form, err := r.Validate[BajaForm]()
	if err != nil {
		return activo, web.Fail(err)
	}

	motivo := strings.TrimSpace(form.Motivo)
	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &activo, db.Values{
			"estado":      models.ActivoBaja,
			"baja_en":     time.Now(),
			"motivo_baja": motivo,
		})
		if err != nil {
			return err
		}

		return activos.Registrar(ctx, activo.ID, &userID, models.ActivoMovBaja, motivo)
	})
	if err != nil {
		return activo, web.Fail(err)
	}

	return activo, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := DarDeBaja(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Bien dado de baja")

	return web.Back()
}
