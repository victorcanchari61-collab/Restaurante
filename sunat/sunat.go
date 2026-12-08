// Package sunat arma, firma y envía a SUNAT las boletas, facturas y sus notas de crédito y débito (UBL 2.1).
//
// El XML se escribe ya en forma canónica (C14N): sin CDATA, sin elementos vacíos abreviados y con todos los
// espacios de nombres en la raíz. Así el digest se saca de los mismos bytes que se envían.
package sunat

import (
	"fmt"
	"time"

	"go.laravel.com/numeric"
)

// Catálogo 01: tipos de comprobante.
const (
	Factura     = "01"
	Boleta      = "03"
	NotaCredito = "07"
	NotaDebito  = "08"
)

// Catálogo 09: motivos de nota de crédito que se pueden emitir.
var MotivosCredito = map[string]string{
	"01": "Anulación de la operación",
	"02": "Anulación por error en el RUC",
	"06": "Devolución total",
	"05": "Descuento por ítem",
	"07": "Devolución por ítem",
	"09": "Disminución en el valor",
}

// MotivosTotales son los motivos de crédito que dejan sin efecto todo el comprobante.
var MotivosTotales = []string{"01", "02", "06"}

// Catálogo 10: motivos de nota de débito.
var MotivosDebito = map[string]string{
	"01": "Intereses por mora",
	"02": "Aumento en el valor",
	"03": "Penalidades u otros conceptos",
}

// Catálogo 07: afectación al IGV de cada línea.
const (
	Gravado   = "10"
	Exonerado = "20"
	Inafecto  = "30"
)

// Catálogo 06: documentos de identidad.
const (
	DocDNI = "1"
	DocRUC = "6"
	DocCE  = "4"
)

const (
	Beta       = "beta"
	Produccion = "produccion"
)

// Perú no cambia de hora: la fecha y hora de emisión van siempre en UTC-5.
var Lima = time.FixedZone("PET", -5*60*60)

type Empresa struct {
	RUC             string
	RazonSocial     string
	NombreComercial string
	Direccion       string
	Ubigeo          string
	Departamento    string
	Provincia       string
	Distrito        string
}

type Cliente struct {
	TipoDoc   string
	NumDoc    string
	Nombre    string
	Direccion string
}

// Linea es un ítem del comprobante. Los precios unitarios llevan hasta 10 decimales; los importes, 2.
type Linea struct {
	Codigo         string
	Descripcion    string
	Unidad         string
	Cantidad       numeric.Decimal
	Afectacion     string
	PrecioUnitario numeric.Decimal // con IGV
	ValorUnitario  numeric.Decimal // sin IGV
	ValorVenta     numeric.Decimal
	IGV            numeric.Decimal
	Total          numeric.Decimal
}

type Comprobante struct {
	Tipo         string
	Serie        string
	Numero       int
	Emision      time.Time
	Moneda       string
	TasaIGV      numeric.Decimal // en porcentaje: 18, 10.5…
	Empresa      Empresa
	Cliente      Cliente
	Lineas       []Linea
	OpGravadas   numeric.Decimal
	OpExoneradas numeric.Decimal
	OpInafectas  numeric.Decimal
	IGV          numeric.Decimal
	Total        numeric.Decimal

	// Solo en notas: el comprobante que modifican y por qué.
	Referencia *Referencia
}

type Referencia struct {
	Tipo        string // 01 o 03
	Documento   string // F001-25
	Motivo      string // catálogo 09 o 10
	Descripcion string
}

// Documento es la serie y el número, como F001-123.
func (c Comprobante) Documento() string {
	return fmt.Sprintf("%s-%d", c.Serie, c.Numero)
}

// Nombre es el nombre del archivo que SUNAT espera: RUC-TIPO-SERIE-NUMERO.
func (c Comprobante) Nombre() string {
	return fmt.Sprintf("%s-%s-%s", c.Empresa.RUC, c.Tipo, c.Documento())
}
