// Package trasladoenvios despacha un traslado en borrador: sus insumos salen del stock del origen.
package trasladoenvios

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/traslados"
	"app/models"
)

var errNoSale = errors.New("el traslado no se pudo enviar")

// Enviar lo comparten la web y la API.
func Enviar(r *web.Request) (models.Traslado, *web.Response) {
	if err := auth.Authorize(r, models.Can("traslado.create")); err != nil {
		return models.Traslado{}, web.Fail(err)
	}

	traslado, fail := traslados.DelOrigen(r)
	if fail != nil {
		return traslado, fail
	}

	userID := models.CurrentUser(r).ID
	err := db.Transaction(r, func(ctx context.Context) (err error) {
		if traslado, err = traslados.Bloqueado(ctx, traslado.ID); err != nil {
			return err
		}
		if traslado.Estado != models.TrasladoBorrador {
			fail = web.Invalid("traslado", "Este traslado ya se envió o se anuló.")
			return nil
		}
		if fail, err = traslados.Despachar(ctx, &traslado, userID); err == nil && fail != nil {
			return errNoSale
		}

		return err
	})
	if fail != nil {
		return traslado, fail
	}
	if err != nil {
		return traslado, web.Fail(err)
	}

	traslado, err = traslados.Detalle(r, traslado.ID)
	if err != nil {
		return traslado, web.Fail(err)
	}

	return traslado, nil
}

func Store(r *web.Request) *web.Response {
	traslado, fail := Enviar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Traslado #%d enviado", traslado.ID))

	return web.Back()
}
