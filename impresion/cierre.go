package impresion

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"go.laravel.com/numeric"

	"app/models"
	"app/sunat"
)

// CierreCaja es el cierre de un turno como va impreso. La caja trae quién la abrió (User), quién la
// cerró (Cerrador) y su sucursal; Emisor es nil si la empresa aún no se configuró.
type CierreCaja struct {
	Caja        models.Caja
	Emisor      *models.Emisor
	PorMetodo   map[string]numeric.Decimal
	Ventas      numeric.Decimal
	Cuentas     int
	Ingresos    numeric.Decimal
	Egresos     numeric.Decimal
	Movimientos []models.CajaMovimiento
	Boveda      []models.CuentaMovimiento
	ImpresoEn   time.Time
}

const tituloCierre = "CIERRE DE CAJA"

// renglon es una línea de un bloque: lo que es a la izquierda y el monto a la derecha.
type renglon struct {
	izquierda, derecha string
	fuerte             bool
}

type bloque struct {
	titulo    string
	renglones []renglon
}

func (c CierreCaja) numero() string {
	return fmt.Sprintf("Turno #%d", c.Caja.ID)
}

func (c CierreCaja) empresa() (string, []string) {
	var sucursal models.Sucursal
	if c.Caja.Sucursal != nil {
		sucursal = *c.Caja.Sucursal
	}

	return Documento{Emisor: c.Emisor, Sucursal: sucursal}.empresa()
}

func fechaHora(t time.Time) string {
	return t.In(sunat.Lima).Format("02/01/2006 15:04")
}

func duracion(d time.Duration) string {
	minutos := int(d.Round(time.Minute).Minutes())
	if minutos < 60 {
		return fmt.Sprintf("%d min", minutos)
	}

	return fmt.Sprintf("%d h %02d min", minutos/60, minutos%60)
}

func (c CierreCaja) datos() [][2]string {
	caja := c.Caja
	var datos [][2]string
	if caja.Sucursal != nil {
		datos = append(datos, [2]string{"Sucursal", caja.Sucursal.Nombre})
	}
	if caja.User != nil {
		datos = append(datos, [2]string{"Cajero", caja.User.Name})
	}
	if caja.Cerrador != nil && caja.Cerrador.ID != caja.UserID {
		datos = append(datos, [2]string{"Cerró", caja.Cerrador.Name})
	}
	datos = append(datos, [2]string{"Apertura", fechaHora(caja.CreatedAt)})
	if caja.CerradaEn != nil {
		datos = append(datos,
			[2]string{"Cierre", fechaHora(*caja.CerradaEn)},
			[2]string{"Duración", duracion(caja.CerradaEn.Sub(caja.CreatedAt))},
		)
	}

	return datos
}

func nombreMetodo(metodo string) string {
	if metodo == models.PagoCredito {
		return "Crédito"
	}
	if n, ok := metodos[metodo]; ok {
		return n
	}

	return metodo
}

func mas(n numeric.Decimal) string {
	return "+ " + soles(n)
}

func menos(n numeric.Decimal) string {
	return "- " + soles(n)
}

func (c CierreCaja) bloques() []bloque {
	caja := c.Caja

	ventas := bloque{titulo: "Ventas por método de pago"}
	for _, m := range models.MetodosCobro {
		if monto, ok := c.PorMetodo[m]; ok {
			ventas.renglones = append(ventas.renglones, renglon{izquierda: nombreMetodo(m), derecha: soles(monto)})
		}
	}
	ventas.renglones = append(ventas.renglones,
		renglon{izquierda: fmt.Sprintf("Total vendido (%d cuentas)", c.Cuentas), derecha: soles(c.Ventas), fuerte: true})

	movimientos := bloque{titulo: "Ingresos y egresos de caja"}
	for _, m := range c.Movimientos {
		monto := menos(m.Monto)
		if m.Tipo == models.MovimientoIngreso {
			monto = mas(m.Monto)
		}
		movimientos.renglones = append(movimientos.renglones,
			renglon{izquierda: m.CreatedAt.In(sunat.Lima).Format("15:04") + " " + m.Concepto, derecha: monto})
	}
	if len(c.Movimientos) == 0 {
		movimientos.renglones = append(movimientos.renglones, renglon{izquierda: "Sin movimientos"})
	}

	efectivo := bloque{titulo: "Efectivo", renglones: []renglon{{izquierda: "Fondo inicial", derecha: soles(caja.MontoInicial)}}}
	if caja.DesdeBoveda.Sign() > 0 {
		efectivo.renglones = append(efectivo.renglones,
			renglon{izquierda: "  (traído de bóveda " + soles(caja.DesdeBoveda) + ")"})
	}
	efectivo.renglones = append(efectivo.renglones,
		renglon{izquierda: "Ventas en efectivo", derecha: mas(c.PorMetodo[models.PagoEfectivo])},
		renglon{izquierda: "Ingresos", derecha: mas(c.Ingresos)},
		renglon{izquierda: "Egresos", derecha: menos(c.Egresos)},
	)
	if caja.MontoEsperado != nil && caja.MontoContado != nil {
		efectivo.renglones = append(efectivo.renglones,
			renglon{izquierda: "Esperado", derecha: soles(*caja.MontoEsperado), fuerte: true},
			renglon{izquierda: "Contado", derecha: soles(*caja.MontoContado), fuerte: true},
			renglon{izquierda: "Diferencia", derecha: diferencia(*caja.Diferencia()), fuerte: true},
		)
	}

	bloques := []bloque{ventas, movimientos, efectivo}

	if caja.Arqueo != nil && len(caja.Arqueo.V) > 0 {
		arqueo := bloque{titulo: "Arqueo"}
		var total numeric.Decimal
		for _, conteo := range caja.Arqueo.V {
			subtotal := conteo.Denominacion.Mul(numeric.FromInt(int64(conteo.Cantidad)))
			total = total.Add(subtotal)
			arqueo.renglones = append(arqueo.renglones, renglon{
				izquierda: fmt.Sprintf("%d x S/ %s", conteo.Cantidad, soles(conteo.Denominacion)), derecha: soles(subtotal),
			})
		}
		arqueo.renglones = append(arqueo.renglones, renglon{izquierda: "Total contado", derecha: soles(total), fuerte: true})
		bloques = append(bloques, arqueo)
	}

	destino := bloque{titulo: "Destino del efectivo"}
	if caja.FondoSiguiente != nil {
		destino.renglones = append(destino.renglones,
			renglon{izquierda: "Fondo para el siguiente turno", derecha: soles(*caja.FondoSiguiente)})
	}
	if a := caja.ABoveda(); a != nil {
		destino.renglones = append(destino.renglones, renglon{izquierda: "A la bóveda", derecha: soles(*a)})
	}
	for _, m := range c.Boveda {
		texto := "Bóveda: " + m.Concepto
		if m.Estado == models.MovimientoAnulado {
			texto += " (anulado)"
		}
		monto := mas(m.Monto)
		if m.Tipo == models.CuentaEgreso {
			monto = menos(m.Monto)
		}
		destino.renglones = append(destino.renglones, renglon{izquierda: texto, derecha: monto})
	}
	if len(destino.renglones) > 0 {
		bloques = append(bloques, destino)
	}

	notas := bloque{titulo: "Notas"}
	if caja.NotaApertura != nil {
		notas.renglones = append(notas.renglones, renglon{izquierda: "Apertura: " + *caja.NotaApertura})
	}
	if caja.Nota != nil {
		notas.renglones = append(notas.renglones, renglon{izquierda: "Cierre: " + *caja.Nota})
	}
	if len(notas.renglones) > 0 {
		bloques = append(bloques, notas)
	}

	return bloques
}

// diferencia dice si la caja cuadró, o cuánto sobró o faltó.
func diferencia(d numeric.Decimal) string {
	switch d.Sign() {
	case 1:
		return "Sobrante " + soles(d)
	case -1:
		return "Faltante " + soles(d.Abs())
	}

	return "Cuadra"
}

func (c CierreCaja) firmas() [2]string {
	cajero := "Cajero"
	if c.Caja.User != nil {
		cajero += ": " + c.Caja.User.Name
	}

	return [2]string{cajero, "Supervisor"}
}

func (c CierreCaja) pie() string {
	return "Impreso el " + fechaHora(c.ImpresoEn)
}

// PDFCierre arma el cierre de caja en el formato pedido (A4 o Ticket).
func PDFCierre(c CierreCaja, formato string) ([]byte, error) {
	var pdf *fpdf.Fpdf
	if formato == A4 {
		pdf = cierreA4(c)
	} else {
		alto := cierreTicket(c, 1000).GetY() + 6
		pdf = cierreTicket(c, alto)
	}

	var salida bytes.Buffer
	if err := pdf.Output(&salida); err != nil {
		return nil, err
	}

	return salida.Bytes(), nil
}

func cierreTicket(c CierreCaja, alto float64) *fpdf.Fpdf {
	pdf := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: anchoTicket, Ht: alto}})
	pdf.SetMargins(margen, margen, margen)
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetTitle(tituloCierre+" "+c.numero(), true)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	ancho := anchoTicket - 2*margen

	centro := func(estilo string, tam float64, texto string) {
		pdf.SetFont("Helvetica", estilo, tam)
		pdf.MultiCell(ancho, tam*0.45, tr(texto), "", "C", false)
	}
	separador := func() {
		pdf.Ln(1)
		pdf.SetDashPattern([]float64{0.8, 0.6}, 0)
		pdf.Line(margen, pdf.GetY(), anchoTicket-margen, pdf.GetY())
		pdf.SetDashPattern(nil, 0)
		pdf.Ln(1.5)
	}

	nombre, lineas := c.empresa()
	centro("B", 11, nombre)
	for _, l := range lineas {
		centro("", 8, l)
	}
	separador()
	centro("B", 10, tituloCierre)
	centro("B", 10, c.numero())
	separador()

	for _, dato := range c.datos() {
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(17, 3.6, tr(dato[0]+":"), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.MultiCell(ancho-17, 3.6, tr(dato[1]), "", "L", false)
	}

	for _, b := range c.bloques() {
		separador()
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.MultiCell(ancho, 4, tr(strings.ToUpper(b.titulo)), "", "L", false)
		for _, r := range b.renglones {
			estilo := ""
			if r.fuerte {
				estilo = "B"
			}
			pdf.SetFont("Helvetica", estilo, 8)
			izquierda := ancho
			if r.derecha != "" {
				izquierda = ancho - 24
			}
			for i, texto := range pdf.SplitLines([]byte(tr(r.izquierda)), izquierda) {
				derecha := ""
				if i == 0 {
					derecha = r.derecha
				}
				pdf.CellFormat(izquierda, 3.6, string(texto), "", 0, "L", false, 0, "")
				pdf.CellFormat(ancho-izquierda, 3.6, tr(derecha), "", 1, "R", false, 0, "")
			}
		}
	}

	for _, firma := range c.firmas() {
		pdf.Ln(12)
		pdf.Line(margen+8, pdf.GetY(), anchoTicket-margen-8, pdf.GetY())
		pdf.Ln(1)
		centro("", 7.5, firma)
	}
	separador()
	centro("", 6.5, c.pie())

	return pdf
}

func cierreA4(c CierreCaja) *fpdf.Fpdf {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	pdf.SetTitle(tituloCierre+" "+c.numero(), true)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	const ancho = 180.0

	nombre, lineas := c.empresa()
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.MultiCell(115, 6, tr(nombre), "", "L", false)
	pdf.SetFont("Helvetica", "", 9)
	for _, l := range lineas {
		pdf.MultiCell(115, 4.5, tr(l), "", "L", false)
	}
	finEmpresa := pdf.GetY()

	x, y := 135.0, 15.0
	pdf.SetDrawColor(31, 41, 55)
	pdf.SetLineWidth(0.4)
	pdf.Rect(x, y, 60, 20, "D")
	pdf.SetXY(x, y+2)
	pdf.SetFillColor(31, 41, 55)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.CellFormat(60, 7, tr(tituloCierre), "", 2, "C", true, 0, "")
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(60, 9, c.numero(), "", 1, "C", false, 0, "")

	pdf.SetY(max(finEmpresa, y+20) + 5)
	pdf.SetDrawColor(209, 213, 219)
	pdf.SetLineWidth(0.2)
	inicio := pdf.GetY()
	pdf.SetY(inicio + 2)
	for _, dato := range c.datos() {
		pdf.SetX(18)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(30, 5, tr(dato[0]+":"), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		pdf.MultiCell(ancho-36, 5, tr(dato[1]), "", "L", false)
	}
	pdf.Rect(15, inicio, ancho, pdf.GetY()-inicio+2, "D")
	pdf.SetY(pdf.GetY() + 6)

	for _, b := range c.bloques() {
		pdf.SetFillColor(31, 41, 55)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(ancho, 6.5, tr(" "+b.titulo), "", 1, "L", true, 0, "")
		pdf.SetTextColor(31, 41, 55)
		for _, r := range b.renglones {
			estilo := ""
			if r.fuerte {
				estilo = "B"
			}
			pdf.SetFont("Helvetica", estilo, 9)
			pdf.CellFormat(ancho-40, 5.5, tr(" "+r.izquierda), "B", 0, "L", false, 0, "")
			pdf.CellFormat(40, 5.5, tr(r.derecha+" "), "B", 1, "R", false, 0, "")
		}
		pdf.Ln(4)
	}

	pdf.Ln(18)
	yFirma := pdf.GetY()
	pdf.SetDrawColor(31, 41, 55)
	pdf.SetFont("Helvetica", "", 9)
	for i, firma := range c.firmas() {
		xFirma := 25.0 + float64(i)*90
		pdf.Line(xFirma, yFirma, xFirma+70, yFirma)
		pdf.SetXY(xFirma, yFirma+1.5)
		pdf.CellFormat(70, 5, tr(firma), "", 0, "C", false, 0, "")
	}
	pdf.SetY(yFirma + 14)
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(75, 85, 99)
	pdf.CellFormat(ancho, 4.5, tr(c.pie()), "", 1, "C", false, 0, "")

	return pdf
}
