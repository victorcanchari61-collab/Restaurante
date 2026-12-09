package models

import (
	"time"

	"go.laravel.com/numeric"
)

// DetraccionCodigo es un bien o servicio del SPOT (catálogo 54 de SUNAT) con su porcentaje y el monto
// de la operación desde el que se detrae. Se edita en Facturación si SUNAT cambia las tasas.
type DetraccionCodigo struct {
	ID          int64           `json:"id"`
	Codigo      string          `json:"codigo"`
	Descripcion string          `json:"descripcion"`
	Porcentaje  numeric.Decimal `json:"porcentaje"`
	Minimo      numeric.Decimal `json:"minimo"`
	Activo      bool            `json:"activo"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (DetraccionCodigo) TableName() string {
	return "detraccion_codigos"
}

// Aplica dice si una operación por ese total está sujeta: debe pasar el mínimo del código.
func (d DetraccionCodigo) Aplica(total numeric.Decimal) bool {
	return total.Cmp(d.Minimo) > 0
}

var cien = numeric.FromInt(100)

// MontoDetraccion es el porcentaje del total redondeado a soles enteros, porque el depósito en el
// Banco de la Nación se hace sin decimales (R.S. 343-2014/SUNAT).
func MontoDetraccion(total, porcentaje numeric.Decimal) numeric.Decimal {
	return total.Mul(porcentaje).Div(cien, 4).Round(0).Round(2)
}

// MontoRetencion es la tasa (3 %) sobre el total del comprobante, con céntimos.
func MontoRetencion(total, tasa numeric.Decimal) numeric.Decimal {
	return total.Mul(tasa).Div(cien, 2)
}
