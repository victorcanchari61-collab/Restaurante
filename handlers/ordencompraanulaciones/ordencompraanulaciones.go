// Package ordencompraanulaciones anula una orden de compra a la que aún no le llegó nada: los
// requerimientos que consolidaba vuelven a estar aprobados. Si ya llegó algo, primero se anulan las
// compras de sus recepciones.
package ordencompraanulaciones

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

	"app/handlers/ordenescompra"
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
func Anular(r *web.Request) (models.OrdenCompra, *web.Response) {
	if err := auth.Authorize(r, models.Can("ordencompra.anular")); err != nil {
		return models.OrdenCompra{}, web.Fail(err)
	}

	orden, fail := ordenescompra.Gestionable(r)
	if fail != nil {
		return orden, fail
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return orden, web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) (err error) {
		if orden, err = ordenescompra.Bloqueada(ctx, orden.ID); err != nil {
			return err
		}
		switch orden.Estado {
		case models.OrdenBorrador, models.OrdenAprobada, models.OrdenEnviada:
		case models.OrdenAnulada:
			fail = web.Invalid("motivo", "Esta orden ya está anulada.")
			return nil
		default:
			fail = web.Invalid("motivo", "Ya llegó mercadería de esta orden: anula primero las compras de sus recepciones.")
			return nil
		}
		if err := ordenescompra.Liberar(ctx, orden.ID); err != nil {
			return err
		}

		return model.Update(ctx, &orden, db.Values{
			"estado":           models.OrdenAnulada,
			"anulado_por":      userID,
			"anulado_en":       time.Now(),
			"motivo_anulacion": strings.TrimSpace(form.Motivo),
		})
	})
	if err != nil {
		return orden, web.Fail(err)
	}
	if fail != nil {
		return orden, fail
	}

	return orden, nil
}

func Store(r *web.Request) *web.Response {
	orden, fail := Anular(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Orden de compra #%d anulada", orden.ID))

	return web.Back()
}
