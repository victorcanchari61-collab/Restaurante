package ple

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Estados del campo 35 del Registro de Ventas.
const (
	VentaDelPeriodo = "1"
	VentaAnulada    = "2"
)

// Venta es una factura, boleta o nota tal como se anota en el Registro de Ventas. Las notas de crédito
// van con importes negativos y con el comprobante que modifican.
type Venta struct {
	CUO            string
	Emision        date.Date
	Tipo           string
	Serie          string
	Numero         int
	ClienteTipoDoc string
	ClienteNumDoc  string
	ClienteNombre  string
	BaseGravada    numeric.Decimal
	IGV            numeric.Decimal
	Exonerada      numeric.Decimal
	Inafecta       numeric.Decimal
	Total          numeric.Decimal
	Moneda         string
	Referencia     *Referencia
	Estado         string
}

// ColumnasVentas son los 35 campos del formato 14.1 (con el ICBPER), en su orden.
var ColumnasVentas = []string{
	"Periodo", "CUO", "Correlativo", "Fecha de emisión", "Fecha de vencimiento", "Tipo de comprobante", "Serie",
	"Número", "Número final", "Tipo de documento del cliente", "Número de documento del cliente",
	"Apellidos y nombres o razón social", "Valor facturado de exportación", "Base imponible gravada",
	"Descuento de la base imponible", "IGV", "Descuento del IGV", "Importe exonerado", "Importe inafecto", "ISC",
	"Base imponible IVAP", "IVAP", "ICBPER", "Otros tributos", "Importe total", "Moneda", "Tipo de cambio",
	"Fecha del comprobante modificado", "Tipo del comprobante modificado", "Serie del comprobante modificado",
	"Número del comprobante modificado", "Contrato o proyecto", "Error tipo 1", "Indicador de medios de pago",
	"Estado",
}

// RegistroVentas arma el formato 14.1. Un comprobante anulado (estado 2) va con importes en cero.
func RegistroVentas(p Periodo, ventas []Venta) Libro {
	libro := Libro{Codigo: LibroVentas, Columnas: ColumnasVentas, Filas: make([][]string, 0, len(ventas))}
	for i, v := range ventas {
		base, igv, exonerada, inafecta, total := importe(v.BaseGravada), importe(v.IGV), importe(v.Exonerada),
			importe(v.Inafecta), importe(v.Total)
		if v.Estado == VentaAnulada {
			base, igv, exonerada, inafecta, total = cero, cero, cero, cero, cero
		}
		var refFecha, refTipo, refSerie, refNumero string
		if r := v.Referencia; r != nil {
			refFecha, refTipo, refSerie, refNumero = fecha(r.Emision), r.Tipo, r.Serie, r.Numero
		}
		libro.Filas = append(libro.Filas, []string{
			p.Codigo(), v.CUO, "M" + strconv.Itoa(i+1), fecha(v.Emision), "", v.Tipo, v.Serie, strconv.Itoa(v.Numero), "",
			v.ClienteTipoDoc, v.ClienteNumDoc, v.ClienteNombre,
			cero, base, cero, igv, cero, exonerada, inafecta, cero, cero, cero, cero, cero, total,
			v.Moneda, "1.000", refFecha, refTipo, refSerie, refNumero, "", "", "", v.Estado,
		})
	}

	return libro
}
