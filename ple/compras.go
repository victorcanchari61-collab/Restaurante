package ple

import (
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Estados del campo 42 del Registro de Compras.
const (
	CompraSinCredito = "0" // boletas y tickets: no dan derecho a crédito fiscal
	CompraConCredito = "1" // emitida en el mismo periodo en que se anota
)

// Compra es un comprobante de compra tal como se anota en el Registro de Compras.
type Compra struct {
	CUO              string
	Emision          date.Date
	Tipo             string
	Serie            string
	Numero           string
	ProveedorTipoDoc string
	ProveedorNumDoc  string
	ProveedorNombre  string
	BaseGravada      numeric.Decimal
	IGV              numeric.Decimal
	NoGravada        numeric.Decimal
	Total            numeric.Decimal
	Moneda           string
	// Detracción depositada: fecha y número de la constancia del Banco de la Nación.
	DetraccionFecha      *date.Date
	DetraccionConstancia string
	Retencion            bool
	Estado               string
}

// ColumnasCompras son los 42 campos del formato 8.1 (con el ICBPER), en su orden.
var ColumnasCompras = []string{
	"Periodo", "CUO", "Correlativo", "Fecha de emisión", "Fecha de vencimiento o pago", "Tipo de comprobante",
	"Serie", "Año de la DUA o DSI", "Número", "Número final", "Tipo de documento del proveedor",
	"Número de documento del proveedor", "Apellidos y nombres o razón social",
	"Base imponible (destino gravado)", "IGV (destino gravado)",
	"Base imponible (destino gravado y no gravado)", "IGV (destino gravado y no gravado)",
	"Base imponible (destino no gravado)", "IGV (destino no gravado)", "Valor de adquisiciones no gravadas", "ISC",
	"ICBPER", "Otros tributos", "Importe total", "Moneda", "Tipo de cambio", "Fecha del comprobante modificado",
	"Tipo del comprobante modificado", "Serie del comprobante modificado", "Dependencia aduanera",
	"Número del comprobante modificado", "Fecha de la constancia de detracción", "Número de la constancia de detracción",
	"Sujeto a retención", "Clasificación de bienes y servicios", "Contrato o proyecto", "Error tipo 1", "Error tipo 2",
	"Error tipo 3", "Error tipo 4", "Indicador de medios de pago", "Estado",
}

// RegistroCompras arma el formato 8.1 con la constancia de la detracción y la marca de retención.
func RegistroCompras(p Periodo, compras []Compra) Libro {
	libro := Libro{Codigo: LibroCompras, Columnas: ColumnasCompras, Filas: make([][]string, 0, len(compras))}
	for i, c := range compras {
		var constanciaFecha, retencion string
		if c.DetraccionFecha != nil {
			constanciaFecha = fecha(*c.DetraccionFecha)
		}
		if c.Retencion {
			retencion = "1"
		}
		libro.Filas = append(libro.Filas, []string{
			p.Codigo(), c.CUO, "M" + strconv.Itoa(i+1), fecha(c.Emision), "", c.Tipo, c.Serie, "", c.Numero, "",
			c.ProveedorTipoDoc, c.ProveedorNumDoc, c.ProveedorNombre,
			importe(c.BaseGravada), importe(c.IGV), cero, cero, cero, cero, importe(c.NoGravada), cero, cero, cero,
			importe(c.Total), c.Moneda, "1.000", "", "", "", "", "",
			constanciaFecha, c.DetraccionConstancia, retencion, "", "", "", "", "", "", "", c.Estado,
		})
	}

	return libro
}
