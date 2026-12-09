// Package guiaconsultas pregunta a SUNAT, con el ticket del envío, si ya respondió por una guía.
package guiaconsultas

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/guias"
	"app/models"
)

// Consultar lo comparten la web y la API.
func Consultar(r *web.Request) (models.Guia, *web.Response) {
	if err := auth.Authorize(r, models.Can("guia.emitir")); err != nil {
		return models.Guia{}, web.Fail(err)
	}

	g, fail := guias.DelOrigen(r)
	if fail != nil {
		return g, fail
	}
	if g.Estado != models.GuiaEnviada || g.Ticket == nil {
		return g, web.Invalid("guia", "Esta guía no espera respuesta de SUNAT.")
	}

	g, err := guias.Consultar(r, g)
	if err != nil {
		return g, web.Fail(err)
	}

	return g, nil
}

func Store(r *web.Request) *web.Response {
	g, fail := Consultar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", guias.Resultado(g))

	return web.Back()
}
