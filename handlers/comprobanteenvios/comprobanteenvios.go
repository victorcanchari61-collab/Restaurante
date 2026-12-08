// Package comprobanteenvios reenvía a SUNAT una boleta o factura que quedó pendiente o con error.
package comprobanteenvios

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/models"
)

func Reenviar(r *web.Request) (models.Comprobante, *web.Response) {
	if err := auth.Authorize(r, models.Can("comprobante.enviar")); err != nil {
		return models.Comprobante{}, web.Fail(err)
	}

	c, fail := comprobantes.ComprobanteDelUsuario(r)
	if fail != nil {
		return c, fail
	}
	if !c.Electronico() {
		return c, web.Invalid("comprobante", "Una nota de venta no se envía a SUNAT.")
	}
	if !slices.Contains([]string{models.ComprobantePendiente, models.ComprobanteError, models.ComprobanteEnviando}, c.Estado) {
		return c, web.Invalid("comprobante", "SUNAT ya respondió por este comprobante.")
	}

	c, err := comprobantes.Enviar(r, c.ID)
	if err != nil {
		return c, web.Fail(err)
	}

	return c, nil
}

func Store(r *web.Request) *web.Response {
	c, fail := Reenviar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", comprobantes.Resultado(c))

	return web.Back()
}
