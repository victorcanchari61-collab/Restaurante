// Package ple arma los libros electrónicos que el contador sube al PLE de SUNAT: el Registro de Ventas
// e Ingresos (formato 14.1) y el Registro de Compras (formato 8.1), como TXT separado por barras y con
// el nombre que exige SUNAT, y como CSV para abrir en Excel con las mismas columnas.
package ple

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Identificadores de libro (anexo 2 de la R.S. 286-2009/SUNAT).
const (
	LibroVentas  = "140100"
	LibroCompras = "080100"
)

// Periodo es el mes que se declara.
type Periodo struct {
	Anio, Mes int
}

// Codigo es el periodo como va en el campo 1 de cada línea: AAAAMM00.
func (p Periodo) Codigo() string {
	return fmt.Sprintf("%04d%02d00", p.Anio, p.Mes)
}

// Desde y Hasta son el primer y el último día del mes.
func (p Periodo) Desde() date.Date {
	return date.Date{Year: p.Anio, Month: time.Month(p.Mes), Day: 1}
}

func (p Periodo) Hasta() date.Date {
	return p.Desde().AddMonths(1).AddDays(-1)
}

// Libro es un registro listo para descargar: sus columnas (para el CSV) y una fila por comprobante.
type Libro struct {
	Codigo   string
	Columnas []string
	Filas    [][]string
}

// Archivo es el nombre que pide SUNAT: LE + RUC + AAAAMM + 00 + libro + 00 (oportunidad) + 1 (empresa
// en operación) + 1/0 (con o sin información) + 1 (soles) + 1 (generado por el PLE).
func (l Libro) Archivo(ruc string, p Periodo) string {
	contenido := "0"
	if len(l.Filas) > 0 {
		contenido = "1"
	}

	return "LE" + ruc + p.Codigo()[:6] + "00" + l.Codigo + "00" + "1" + contenido + "11.txt"
}

// TXT es el archivo para el PLE: cada campo seguido de "|" y cada línea terminada en CRLF.
func (l Libro) TXT() []byte {
	var b bytes.Buffer
	for _, fila := range l.Filas {
		for _, campo := range fila {
			b.WriteString(strings.ReplaceAll(campo, "|", " "))
			b.WriteByte('|')
		}
		b.WriteString("\r\n")
	}

	return b.Bytes()
}

// CSV es el mismo libro para Excel: UTF-8 con BOM (para que respete las tildes) y separado por ";".
func (l Libro) CSV() []byte {
	var b bytes.Buffer
	b.WriteString(bom)
	w := csv.NewWriter(&b)
	w.Comma = ';'
	w.UseCRLF = true
	w.Write(l.Columnas)
	w.WriteAll(l.Filas)

	return b.Bytes()
}

// Referencia es el comprobante que modifica una nota de crédito o débito.
type Referencia struct {
	Emision date.Date
	Tipo    string
	Serie   string
	Numero  string
}

func fecha(d date.Date) string {
	return d.Format("02/01/2006")
}

func importe(d numeric.Decimal) string {
	return d.Round(2).String()
}

const cero = "0.00"

// SerieNumero separa "F001-123" en serie y número; sin guion, todo es el número.
func SerieNumero(documento string) (string, string) {
	documento = strings.ToUpper(strings.TrimSpace(documento))
	if i := strings.LastIndexByte(documento, '-'); i > 0 {
		return documento[:i], strings.TrimLeft(documento[i+1:], "0")
	}

	return "", documento
}

// bom marca el CSV como UTF-8 para Excel.
const bom = "\xEF\xBB\xBF"
