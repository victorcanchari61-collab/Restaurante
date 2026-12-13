// Package ordencompraenvios marca como enviada al proveedor una orden de compra aprobada: desde ahí
// las sucursales registran lo que les llega.
package ordencompraenvios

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

// Enviar lo comparten la web y la API.
func Enviar(r *web.Request) (models.OrdenCompra, *web.Response) {
	if err := auth.Authorize(r, models.Can("ordencompra.edit")); err != nil {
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
		if orden.Estado != models.OrdenAprobada {
			fail = web.Invalid("orden", "Solo se envía una orden aprobada.")
			return nil
		}

		return model.Update(ctx, &orden, db.Values{
			"estado": models.OrdenEnviada, "enviado_por": userID, "enviado_en": time.Now(),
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
	orden, fail := Enviar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Orden de compra #%d enviada al proveedor", orden.ID))

	return web.Back()
}
