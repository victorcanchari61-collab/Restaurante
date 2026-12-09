package compras

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/comprobantes"
	"app/handlers/detracciones"
	"app/models"
)

// Tributos fija en la compra ya totalizada su IGV, la detracción (si se pidió) y la retención (si la
// empresa es agente de retención). Una operación con detracción no lleva retención.
func Tributos(ctx context.Context, compra *models.Compra, form CompraForm) (*web.Response, error) {
	if form.IGV != nil {
		if form.IGV.Cmp(compra.Total) >= 0 {
			return web.Invalid("igv", "El IGV debe ser menor que el total."), nil
		}
		igv := form.IGV.Round(2)
		compra.IGV = &igv
	}

	var proveedor *models.Proveedor
	if compra.ProveedorID != nil {
		p, err := model.Query[models.Proveedor]().WhereEq("id", *compra.ProveedorID).First(ctx)
		if err != nil {
			return nil, err
		}
		proveedor = &p
	}

	if codigo := activos.Limpio(form.DetraccionCodigo); codigo != nil {
		if fail, err := detraer(ctx, compra, proveedor, *codigo, form.DetraccionPorcentaje); err != nil || fail != nil {
			return fail, err
		}
	}

	emisor, err := comprobantes.EmisorActual(ctx)
	if err != nil {
		return nil, err
	}
	Retener(compra, proveedor, emisor)

	return nil, nil
}

func detraer(ctx context.Context, compra *models.Compra, proveedor *models.Proveedor, codigo string,
	porcentaje *numeric.Decimal) (*web.Response, error) {
	if compra.TipoDoc != "factura" {
		return web.Invalid("detraccion_codigo", "Solo una compra con factura lleva detracción."), nil
	}
	if proveedor == nil || proveedor.TipoDoc != "ruc" {
		return web.Invalid("proveedor_id", "La detracción se deposita a la cuenta de un proveedor con RUC: elígelo."), nil
	}
	sujeto, err := detracciones.Buscar(ctx, codigo)
	if err != nil {
		return nil, err
	}
	if sujeto == nil {
		return web.Invalid("detraccion_codigo", "Ese código de detracción no existe o está desactivado."), nil
	}
	if !sujeto.Aplica(compra.Total) {
		return web.Invalid("detraccion_codigo", "La detracción de "+sujeto.Descripcion+" aplica desde S/ "+
			sujeto.Minimo.Round(2).String()+"."), nil
	}

	tasa := sujeto.Porcentaje
	if porcentaje != nil && porcentaje.Sign() > 0 {
		tasa = porcentaje.Round(2)
	}
	compra.DetraccionCodigo, compra.DetraccionPorcentaje = &sujeto.Codigo, &tasa
	compra.DetraccionMonto = models.MontoDetraccion(compra.Total, tasa)

	return nil, nil
}

// Retener aplica el régimen de retenciones (R.S. 037-2002/SUNAT): si la empresa es agente de retención,
// a una factura de un proveedor con RUC que no está exceptuado (buen contribuyente, agente de retención o
// de percepción), por más del mínimo y sin detracción, se le retiene la tasa configurada del total.
func Retener(compra *models.Compra, proveedor *models.Proveedor, emisor *models.Emisor) {
	compra.RetencionPorcentaje, compra.RetencionMonto = nil, numeric.Decimal{}
	switch {
	case emisor == nil || !emisor.AgenteRetencion || emisor.RetencionTasa.Sign() <= 0:
		return
	case compra.TipoDoc != "factura" || compra.DetraccionMonto.Sign() > 0:
		return
	case proveedor == nil || proveedor.TipoDoc != "ruc" || proveedor.ExentoRetencion:
		return
	case compra.Total.Cmp(emisor.RetencionMinimo) <= 0:
		return
	}

	tasa := emisor.RetencionTasa
	compra.RetencionPorcentaje = &tasa
	compra.RetencionMonto = models.MontoRetencion(compra.Total, tasa)
}

// Retencion es cómo retiene la empresa, para que el formulario muestre el neto antes de guardar; nil
// si no es agente de retención.
type Retencion struct {
	Tasa   numeric.Decimal `json:"tasa"`
	Minimo numeric.Decimal `json:"minimo"`
}

func RetencionDe(emisor *models.Emisor) *Retencion {
	if emisor == nil || !emisor.AgenteRetencion {
		return nil
	}

	return &Retencion{Tasa: emisor.RetencionTasa, Minimo: emisor.RetencionMinimo}
}
