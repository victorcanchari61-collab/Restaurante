// Package tomaanulaciones anula una toma de inventario en curso: se descarta lo contado y el stock
// no se toca.
package tomaanulaciones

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

	"app/handlers/tomas"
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
func Anular(r *web.Request) (models.TomaInventario, *web.Response) {
	if err := auth.Authorize(r, models.Can("toma.anular")); err != nil {
		return models.TomaInventario{}, web.Fail(err)
	}

	toma, fail := tomas.DelUsuario(r)
	if fail != nil {
		return toma, fail
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return toma, web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if toma, err = tomas.Bloqueada(ctx, toma.ID); err != nil {
			return err
		}
		if toma.Estado != models.TomaEnCurso {
			fail = web.Invalid("motivo", "Solo se anula una toma en curso.")
			return nil
		}

		return model.Update(ctx, &toma, db.Values{
			"estado":           models.TomaAnulada,
			"anulada_en":       time.Now(),
			"motivo_anulacion": strings.TrimSpace(form.Motivo),
		})
	})
	if err != nil {
		return toma, web.Fail(err)
	}

	return toma, fail
}

func Store(r *web.Request) *web.Response {
	if _, fail := Anular(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Toma de inventario anulada")

	return web.Back()
}
