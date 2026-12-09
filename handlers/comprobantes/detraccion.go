package comprobantes

import (
	"context"

	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/handlers/detracciones"
	"app/models"
	"app/sunat"
)

// Detraer marca la factura como sujeta a detracción: el cliente deposita el porcentaje del código en
// nuestra cuenta del Banco de la Nación. El total debe pasar el mínimo del código.
func Detraer(ctx context.Context, c *models.Comprobante, codigo string, lineas []models.ComprobanteLinea,
	emisor *models.Emisor) (*web.Response, error) {
	const campo = "comprobante.detraccion_codigo"
	if c.Tipo != models.TipoFactura {
		return web.Invalid(campo, "Solo una factura puede ir con detracción."), nil
	}
	if emisor == nil || emisor.CuentaDetracciones == nil {
		return web.Invalid(campo, "Configura la cuenta de detracciones del Banco de la Nación (Configuración › Facturación)."), nil
	}
	sujeto, err := detracciones.Buscar(ctx, codigo)
	if err != nil {
		return nil, err
	}
	if sujeto == nil {
		return web.Invalid(campo, "Ese código de detracción no existe o está desactivado."), nil
	}

	var total numeric.Decimal
	for _, l := range lineas {
		total = total.Add(l.Total.Round(2))
	}
	if !sujeto.Aplica(total) {
		return web.Invalid(campo, "La detracción aplica desde S/ "+sujeto.Minimo.Round(2).String()+"."), nil
	}

	porcentaje := sujeto.Porcentaje
	c.DetraccionCodigo, c.DetraccionPorcentaje = &sujeto.Codigo, &porcentaje
	c.DetraccionMonto = models.MontoDetraccion(total, porcentaje)
	c.DetraccionCuenta = emisor.CuentaDetracciones

	return nil, nil
}

// detraccionDe arma, desde lo guardado, la detracción que va en el XML.
func detraccionDe(c models.Comprobante) *sunat.Detraccion {
	if c.DetraccionCodigo == nil || c.DetraccionPorcentaje == nil || c.DetraccionCuenta == nil {
		return nil
	}

	return &sunat.Detraccion{
		Codigo: *c.DetraccionCodigo, Porcentaje: *c.DetraccionPorcentaje, Monto: c.DetraccionMonto, Cuenta: *c.DetraccionCuenta,
	}
}
