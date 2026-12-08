// Package comprobantearchivos descarga el XML firmado de un comprobante y la constancia (CDR) de SUNAT.
package comprobantearchivos

import (
	"bytes"
	"encoding/base64"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	c, fail := comprobantes.ComprobanteDelUsuario(r)
	if fail != nil {
		return fail
	}

	switch r.PathValue("archivo") {
	case "xml":
		if c.XML == nil {
			return web.Abort(http.StatusNotFound)
		}
		return web.Attachment(c.Documento()+".xml", strings.NewReader(*c.XML))
	case "cdr":
		if c.CDR == nil {
			return web.Abort(http.StatusNotFound)
		}
		zipeado, err := base64.StdEncoding.DecodeString(*c.CDR)
		if err != nil {
			return web.Fail(err)
		}
		return web.Attachment("R-"+c.Documento()+".zip", bytes.NewReader(zipeado))
	}

	return web.Abort(http.StatusNotFound)
}
