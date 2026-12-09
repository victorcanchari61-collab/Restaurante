// Package guiaenvios emite una guía de remisión (el borrador toma su número) y la envía a SUNAT; si
// quedó pendiente o con error de envío, la reenvía con el mismo número y XML.
package guiaenvios

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/handlers/guias"
	"app/models"
)

// Enviar lo comparten la web y la API.
func Enviar(r *web.Request) (models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.emitir")); err != nil {
		return models.Guia{}, web.Fail(err)
	}

	g, fail := guias.DelOrigen(r)
	if fail != nil {
		return g, fail
	}

	switch {
	case g.Estado == models.GuiaBorrador:
		emisor, err := comprobantes.EmisorActual(r)
		if err != nil {
			return g, web.Fail(err)
		}
		if emisor == nil || !emisor.ListoGRE() {
			return g, web.Invalid("guia", guias.FaltaConfigurar)
		}
		var fail *web.Response
		err = db.Transaction(r, func(ctx context.Context) (err error) {
			fail, err = guias.Emitir(ctx, &g, *emisor)
			return err
		})
		if err != nil {
			return g, web.Fail(err)
		}
		if fail != nil {
			return g, fail
		}
	case g.Estado == models.GuiaEnviada:
		return g, web.Invalid("guia", "SUNAT ya recibió esta guía: consulta su estado.")
	case !slices.Contains([]string{models.GuiaPendiente, models.GuiaError, models.GuiaEnviando}, g.Estado):
		return g, web.Invalid("guia", "SUNAT ya respondió por esta guía.")
	}

	g, err := guias.Enviar(r, g.ID)
	if err != nil {
		return g, web.Fail(err)
	}

	return g, nil
}

func Store(r *web.Request) *web.Response {
	g, fail := Enviar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", guias.Resultado(g))

	return web.Back()
}
