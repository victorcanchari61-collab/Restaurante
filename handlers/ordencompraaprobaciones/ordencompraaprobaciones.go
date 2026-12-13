// Package ordencompraaprobaciones aprueba una orden de compra en borrador: desde ahí ya no se edita
// y queda lista para enviarse al proveedor.
package ordencompraaprobaciones

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/ordenescompra"
	"app/models"
)

// Aprobar lo comparten la web y la API.
func Aprobar(r *web.Request) (models.OrdenCompra, *web.Response) {
	if err := auth.Authorize(r, models.Can("ordencompra.aprobar")); err != nil {
		return models.OrdenCompra{}, web.Fail(err)
	}

	orden, fail := ordenescompra.Gestionable(r)
	if fail != nil {
		return orden, fail
	}

	userID := models.CurrentUser(r).ID
	err := db.Transaction(r, func(ctx context.Context) (err error) {
		if orden, err = ordenescompra.Bloqueada(ctx, orden.ID); err != nil {
			return err
		}
		if orden.Estado != models.OrdenBorrador {
			fail = web.Invalid("orden", "Solo se aprueba una orden en borrador.")
			return nil
		}

		return model.Update(ctx, &orden, db.Values{
			"estado": models.OrdenAprobada, "aprobado_por": userID, "aprobado_en": time.Now(),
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
	orden, fail := Aprobar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Orden de compra #%d aprobada", orden.ID))

	return web.Back()
}
