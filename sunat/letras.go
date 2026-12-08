package sunat

import (
	"fmt"
	"strings"

	"go.laravel.com/numeric"
)

var (
	unidades = []string{"", "UNO", "DOS", "TRES", "CUATRO", "CINCO", "SEIS", "SIETE", "OCHO", "NUEVE",
		"DIEZ", "ONCE", "DOCE", "TRECE", "CATORCE", "QUINCE", "DIECISEIS", "DIECISIETE", "DIECIOCHO", "DIECINUEVE",
		"VEINTE", "VEINTIUNO", "VEINTIDOS", "VEINTITRES", "VEINTICUATRO", "VEINTICINCO", "VEINTISEIS",
		"VEINTISIETE", "VEINTIOCHO", "VEINTINUEVE"}
	decenas  = []string{"", "", "", "TREINTA", "CUARENTA", "CINCUENTA", "SESENTA", "SETENTA", "OCHENTA", "NOVENTA"}
	centenas = []string{"", "CIENTO", "DOSCIENTOS", "TRESCIENTOS", "CUATROCIENTOS", "QUINIENTOS", "SEISCIENTOS",
		"SETECIENTOS", "OCHOCIENTOS", "NOVECIENTOS"}
)

// Leyenda es el importe en letras que va en el comprobante: "SON CIENTO QUINCE CON 50/100 SOLES".
func Leyenda(total numeric.Decimal) string {
	centimos := total.Round(2).Mul(numeric.FromInt(100)).Round(0)
	var n int64
	fmt.Sscan(centimos.String(), &n)

	return fmt.Sprintf("SON %s CON %02d/100 SOLES", Letras(n/100), n%100)
}

// Letras escribe un número entero en palabras, en mayúsculas.
func Letras(n int64) string {
	if n == 0 {
		return "CERO"
	}

	var partes []string
	if millones := n / 1_000_000; millones > 0 {
		if millones == 1 {
			partes = append(partes, "UN MILLON")
		} else {
			partes = append(partes, cientos(millones, true)+" MILLONES")
		}
	}
	if miles := n / 1000 % 1000; miles > 0 {
		if miles == 1 {
			partes = append(partes, "MIL")
		} else {
			partes = append(partes, cientos(miles, true)+" MIL")
		}
	}
	if resto := n % 1000; resto > 0 {
		partes = append(partes, cientos(resto, false))
	}

	return strings.Join(partes, " ")
}

// cientos escribe de 1 a 999; antes de MIL o MILLONES, "UNO" se acorta a "UN" (VEINTIUN MIL).
func cientos(n int64, apocope bool) string {
	if n == 100 {
		return "CIEN"
	}

	var partes []string
	if c := n / 100; c > 0 {
		partes = append(partes, centenas[c])
	}
	switch d := n % 100; {
	case d == 0:
	case d < 30:
		partes = append(partes, unidades[d])
	default:
		texto := decenas[d/10]
		if u := d % 10; u > 0 {
			texto += " Y " + unidades[u]
		}
		partes = append(partes, texto)
	}

	texto := strings.Join(partes, " ")
	if apocope {
		switch {
		case strings.HasSuffix(texto, "VEINTIUNO"):
			texto = strings.TrimSuffix(texto, "VEINTIUNO") + "VEINTIUN"
		case strings.HasSuffix(texto, "UNO"):
			texto = strings.TrimSuffix(texto, "UNO") + "UN"
		}
	}

	return texto
}
