// Package ordencompraarchivos entrega la orden de compra impresa en A4, para mandarla al proveedor.
package ordencompraarchivos

import (
	"bytes"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/handlers/ordenescompra"
	"app/impresion"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("ordencompra.list")); err != nil {
		return web.Fail(err)
	}

	orden, fail := ordenescompra.DelUsuario(r)
	if fail != nil {
		return fail
	}
	orden, err := ordenescompra.Detalle(r, orden.ID)
	if err != nil {
		return web.Fail(err)
	}
	emisor, err := comprobantes.EmisorActual(r)
	if err != nil {
		return web.Fail(err)
	}

	pdf, err := impresion.PDFOrdenCompra(impresion.OrdenImpresa{Orden: orden, Emisor: emisor, ImpresoEn: models.Ahora()})
	if err != nil {
		return web.Fail(err)
	}
	nombre := fmt.Sprintf("orden-compra-%d.pdf", orden.ID)

	return web.Attachment(nombre, bytes.NewReader(pdf)).
		WithHeader("Content-Disposition", `inline; filename="`+nombre+`"`)
}
