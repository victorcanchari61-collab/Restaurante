// Package guiaarchivos entrega los archivos de una guía de remisión: su impreso en PDF (A4 o ticket
// de 80 mm), el XML firmado y la constancia (CDR) de SUNAT.
package guiaarchivos

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/handlers/guias"
	"app/impresion"
	"app/models"
)

// Impreso arma el PDF de la guía con su empresa y sus bienes.
func Impreso(ctx context.Context, g models.Guia, formato string) ([]byte, error) {
	d := impresion.GuiaImpresa{Guia: g}
	err := task.Run(ctx,
		func(ctx context.Context) error {
			return model.Load(ctx, &d.Guia, "items", "sucursal", "destino_sucursal")
		},
		func(ctx context.Context) (err error) {
			d.Emisor, err = comprobantes.EmisorActual(ctx)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	return impresion.PDFGuia(d, formato)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("guia.list")); err != nil {
		return web.Fail(err)
	}

	g, fail := guias.DelUsuario(r)
	if fail != nil {
		return fail
	}
	nombre := g.Documento()
	if nombre == "" {
		nombre = "borrador"
	}

	switch formato := r.PathValue("archivo"); formato {
	case impresion.Ticket, impresion.A4:
		pdf, err := Impreso(r, g, formato)
		if err != nil {
			return web.Fail(err)
		}
		return web.Attachment(nombre+".pdf", bytes.NewReader(pdf)).
			WithHeader("Content-Disposition", `inline; filename="`+nombre+`.pdf"`)
	case "xml":
		if g.XML == nil {
			return web.Abort(http.StatusNotFound)
		}
		return web.Attachment(nombre+".xml", strings.NewReader(*g.XML))
	case "cdr":
		if g.CDR == nil {
			return web.Abort(http.StatusNotFound)
		}
		zipeado, err := base64.StdEncoding.DecodeString(*g.CDR)
		if err != nil {
			return web.Fail(err)
		}
		return web.Attachment("R-"+nombre+".zip", bytes.NewReader(zipeado))
	}

	return web.Abort(http.StatusNotFound)
}
