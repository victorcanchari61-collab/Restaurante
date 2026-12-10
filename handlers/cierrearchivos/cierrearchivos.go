// Package cierrearchivos entrega el cierre de un turno de caja impreso en PDF: ticket de 80 mm o A4.
package cierrearchivos

import (
	"bytes"
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/web"

	"app/handlers/cajacierres"
	"app/handlers/comprobantes"
	"app/impresion"
	"app/models"
)

// Impreso arma el PDF del cierre con su empresa, sus ventas, movimientos, arqueo y bóveda.
func Impreso(ctx context.Context, caja models.Caja, formato string) ([]byte, error) {
	detalle, err := cajacierres.DetalleDe(ctx, caja)
	if err != nil {
		return nil, err
	}
	emisor, err := comprobantes.EmisorActual(ctx)
	if err != nil {
		return nil, err
	}

	r := detalle.Resumen
	return impresion.PDFCierre(impresion.CierreCaja{
		Caja: detalle.Caja, Emisor: emisor, PorMetodo: r.PorMetodo, Ventas: r.Ventas, Cuentas: r.Cuentas,
		Ingresos: r.Ingresos, Egresos: r.Egresos, Movimientos: detalle.Movimientos, Boveda: detalle.Boveda,
		ImpresoEn: models.Ahora(),
	}, formato)
}

func Show(r *web.Request) *web.Response {
	caja, fail := cajacierres.Cerrada(r)
	if fail != nil {
		return fail
	}

	formato := r.PathValue("archivo")
	if formato != impresion.Ticket && formato != impresion.A4 {
		return web.Abort(http.StatusNotFound)
	}
	pdf, err := Impreso(r, caja, formato)
	if err != nil {
		return web.Fail(err)
	}
	nombre := fmt.Sprintf("cierre-caja-%d.pdf", caja.ID)

	return web.Attachment(nombre, bytes.NewReader(pdf)).
		WithHeader("Content-Disposition", `inline; filename="`+nombre+`"`)
}
