package impresion

import (
	"bytes"
	"fmt"

	"github.com/go-pdf/fpdf"
)

func a4(d Documento) *fpdf.Fpdf {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	pdf.SetTitle(d.titulo()+" "+d.Comprobante.Documento(), true)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	const ancho = 180.0

	// Cabecera: la empresa a la izquierda y el recuadro con RUC, tipo y número a la derecha.
	nombre, lineas := d.empresa()
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.MultiCell(115, 6, tr(nombre), "", "L", false)
	pdf.SetFont("Helvetica", "", 9)
	for _, l := range lineas {
		pdf.MultiCell(115, 4.5, tr(l), "", "L", false)
	}
	finEmpresa := pdf.GetY()

	ruc := ""
	if d.Emisor != nil {
		ruc = "R.U.C. " + d.Emisor.RUC
	}
	x, y := 135.0, 15.0
	pdf.SetDrawColor(31, 41, 55)
	pdf.SetLineWidth(0.4)
	pdf.Rect(x, y, 60, 24, "D")
	pdf.SetXY(x, y+3)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.CellFormat(60, 6, tr(ruc), "", 2, "C", false, 0, "")
	pdf.SetFillColor(31, 41, 55)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.MultiCell(60, 5.5, tr(d.titulo()), "", "C", true)
	pdf.SetX(x)
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(60, 8, d.Comprobante.Documento(), "", 1, "C", false, 0, "")

	pdf.SetY(max(finEmpresa, y+24) + 5)
	if aviso := d.aviso(); aviso != "" {
		pdf.SetTextColor(185, 28, 28)
		pdf.SetFont("Helvetica", "B", 10)
		pdf.CellFormat(ancho, 6, tr(aviso), "", 1, "C", false, 0, "")
		pdf.SetTextColor(31, 41, 55)
		pdf.Ln(1)
	}

	// Cliente
	pdf.SetDrawColor(209, 213, 219)
	pdf.SetLineWidth(0.2)
	inicio := pdf.GetY()
	pdf.SetY(inicio + 2)
	for _, dato := range d.cliente() {
		pdf.SetX(18)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(25, 5, tr(dato[0]+":"), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		pdf.MultiCell(ancho-31, 5, tr(dato[1]), "", "L", false)
	}
	pdf.Rect(15, inicio, ancho, pdf.GetY()-inicio+2, "D")
	pdf.SetY(pdf.GetY() + 6)

	// Detalle
	columnas := []struct {
		titulo string
		ancho  float64
		alinea string
	}{
		{"Ítem", 12, "C"}, {"Cant.", 18, "R"}, {"Und.", 14, "C"}, {"Descripción", 86, "L"},
		{"P. unit.", 24, "R"}, {"Importe", 26, "R"},
	}
	pdf.SetFillColor(31, 41, 55)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 9)
	for _, c := range columnas {
		pdf.CellFormat(c.ancho, 7, tr(c.titulo), "", 0, c.alinea, true, 0, "")
	}
	pdf.Ln(-1)
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "", 9)
	for i, l := range d.Comprobante.Lineas {
		renglones := pdf.SplitLines([]byte(tr(l.Descripcion)), columnas[3].ancho-2)
		alto := 5.5 * float64(len(renglones))
		valores := []string{
			fmt.Sprint(i + 1), cantidad(l.Cantidad), l.Unidad, "", soles(l.PrecioUnitario), soles(l.Total),
		}
		yFila := pdf.GetY()
		for k, c := range columnas {
			if k == 3 {
				xDesc := pdf.GetX()
				pdf.MultiCell(c.ancho, 5.5, tr(l.Descripcion), "", "L", false)
				pdf.SetXY(xDesc+c.ancho, yFila)
				continue
			}
			pdf.CellFormat(c.ancho, 5.5, valores[k], "", 0, c.alinea, false, 0, "")
		}
		pdf.SetY(yFila + alto)
		pdf.Line(15, pdf.GetY(), 15+ancho, pdf.GetY())
	}
	pdf.Ln(4)

	// Importe en letras y totales
	yTotales := pdf.GetY()
	pdf.SetFont("Helvetica", "", 9)
	pdf.MultiCell(110, 5, tr(d.leyenda()), "", "L", false)
	finLeyenda := pdf.GetY()
	pdf.SetY(yTotales)
	for _, t := range d.totales() {
		pdf.SetX(125)
		pdf.CellFormat(40, 5.5, tr(t[0]), "", 0, "R", false, 0, "")
		pdf.CellFormat(30, 5.5, "S/ "+t[1], "", 1, "R", false, 0, "")
	}
	pdf.SetX(125)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(40, 8, "TOTAL", "T", 0, "R", false, 0, "")
	pdf.CellFormat(30, 8, "S/ "+soles(d.Comprobante.Total), "T", 1, "R", false, 0, "")
	pdf.SetY(max(pdf.GetY(), finLeyenda) + 6)

	// QR y pie legal
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(75, 85, 99)
	if qr := d.qr(); qr != nil {
		yQR := pdf.GetY()
		pdf.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qr))
		pdf.ImageOptions("qr", 15, yQR, 30, 30, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		pdf.SetXY(50, yQR+8)
		pdf.MultiCell(145, 4.5, tr("Resumen: "+*d.Comprobante.Hash), "", "L", false)
		if m := d.Comprobante.SunatMensaje; m != nil && d.aviso() == "" {
			pdf.SetX(50)
			pdf.MultiCell(145, 4.5, tr(*m), "", "L", false)
		}
		pdf.SetX(50)
		pdf.MultiCell(145, 4.5, tr(d.pie()), "", "L", false)
	} else {
		pdf.MultiCell(ancho, 4.5, tr(d.pie()), "", "C", false)
	}

	return pdf
}
