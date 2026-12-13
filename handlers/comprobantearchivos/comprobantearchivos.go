// Package comprobantearchivos entrega los archivos de un comprobante: su impreso en PDF (ticket de 80 mm
// o A4), el XML firmado y la constancia (CDR) de SUNAT.
package comprobantearchivos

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

	"app/handlers/calificaciones"
	"app/handlers/comprobantes"
	"app/impresion"
	"app/models"
)

// Impreso arma el PDF del comprobante con su empresa, su local y, si salió de un cobro, la mesa y los pagos.
func Impreso(ctx context.Context, c models.Comprobante, formato string) ([]byte, error) {
	d := impresion.Documento{Comprobante: c}
	err := task.Run(ctx,
		func(ctx context.Context) error {
			return model.Load(ctx, &d.Comprobante, "lineas", "afectado")
		},
		func(ctx context.Context) (err error) {
			d.Emisor, err = comprobantes.EmisorActual(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			d.Sucursal, err = model.Query[models.Sucursal]().WhereEq("id", c.SucursalID).First(ctx)
			return err
		},
		func(ctx context.Context) error {
			// Los pagos y la mesa son de la venta, no de una nota que la corrige.
			if c.PedidoID == nil || c.EsNota() {
				return nil
			}
			pedido, err := model.Query[models.Pedido]().WhereEq("id", *c.PedidoID).With("mesa", "pagos").First(ctx)
			d.Pedido = &pedido
			return err
		},
		func(ctx context.Context) (err error) {
			if c.PedidoID == nil || c.EsNota() {
				return nil
			}
			d.Encuesta, err = calificaciones.Enlace(ctx, *c.PedidoID)
			return err
		},
	)
	if err != nil {
		return nil, err
	}
	d.Afectado = d.Comprobante.Afectado

	return impresion.PDF(d, formato)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("comprobante.list")); err != nil {
		return web.Fail(err)
	}

	c, fail := comprobantes.ComprobanteDelUsuario(r)
	if fail != nil {
		return fail
	}

	switch formato := r.PathValue("archivo"); formato {
	case impresion.Ticket, impresion.A4:
		pdf, err := Impreso(r, c, formato)
		if err != nil {
			return web.Fail(err)
		}
		// En línea: el navegador lo abre listo para imprimir.
		return web.Attachment(c.Documento()+".pdf", bytes.NewReader(pdf)).
			WithHeader("Content-Disposition", `inline; filename="`+c.Documento()+`.pdf"`)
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
