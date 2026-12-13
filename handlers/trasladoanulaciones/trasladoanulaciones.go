// Package trasladoanulaciones anula un traslado que aún no se recibe. Si ya se envió, lo que salió
// vuelve al stock del origen, al costo y con el vencimiento con que salió, y el requerimiento que
// atendía vuelve a quedar aprobado.
package trasladoanulaciones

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

	"app/handlers/traslados"
	"app/inventario"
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
func Anular(r *web.Request) (models.Traslado, *web.Response) {
	if err := auth.Authorize(r, models.Can("traslado.anular")); err != nil {
		return models.Traslado{}, web.Fail(err)
	}

	traslado, fail := traslados.DelOrigen(r)
	if fail != nil {
		return traslado, fail
	}

	form, err := r.Validate[AnulacionForm]()
	if err != nil {
		return traslado, web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) (err error) {
		if traslado, err = traslados.Bloqueado(ctx, traslado.ID); err != nil {
			return err
		}
		switch traslado.Estado {
		case models.TrasladoBorrador:
		case models.TrasladoEnviado:
			if err := devolver(ctx, traslado, userID); err != nil {
				return err
			}
		default:
			fail = web.Invalid("motivo", "Solo se anula un traslado que aún no se recibe.")
			return nil
		}

		return model.Update(ctx, &traslado, db.Values{
			"estado":           models.TrasladoAnulado,
			"anulado_por":      userID,
			"anulado_en":       time.Now(),
			"motivo_anulacion": strings.TrimSpace(form.Motivo),
		})
	})
	if err != nil {
		return traslado, web.Fail(err)
	}
	if fail != nil {
		return traslado, fail
	}

	traslado, err = traslados.Detalle(r, traslado.ID)
	if err != nil {
		return traslado, web.Fail(err)
	}

	return traslado, nil
}

// devolver reingresa al origen lo que salió y suelta el requerimiento que el envío dio por atendido.
func devolver(ctx context.Context, traslado models.Traslado, userID int64) error {
	items, err := model.Query[models.TrasladoItem]().WhereEq("traslado_id", traslado.ID).OrderBy("insumo_id").Get(ctx)
	if err != nil {
		return err
	}

	motivo := fmt.Sprintf("Anulación del traslado #%d", traslado.ID)
	cambios := make([]inventario.Cambio, len(items))
	for i, item := range items {
		cambios[i] = inventario.Cambio{
			InsumoID: item.InsumoID, Tipo: models.MovTraslado, Cantidad: item.Cantidad, Motivo: &motivo,
			VenceEn: item.VenceEn, Codigo: item.Codigo,
		}
		if item.Costo.Sign() > 0 {
			cambios[i].Costo = &item.Costo
		}
	}
	if _, err := inventario.Mover(ctx, traslado.OrigenID, &userID, cambios); err != nil {
		return err
	}

	if traslado.RequerimientoID == nil {
		return nil
	}
	_, err = db.Table("requerimientos").
		WhereEq("id", *traslado.RequerimientoID).WhereEq("estado", models.RequerimientoAtendido).
		Update(ctx, db.Values{
			"estado": models.RequerimientoAprobado, "atendido_por": nil, "atendido_en": nil, "updated_at": time.Now(),
		})

	return err
}

func Store(r *web.Request) *web.Response {
	traslado, fail := Anular(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Traslado #%d anulado", traslado.ID))

	return web.Back()
}
