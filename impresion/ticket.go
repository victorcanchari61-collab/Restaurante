package impresion

import (
	"bytes"

	"github.com/go-pdf/fpdf"
)

const (
	anchoTicket = 80.0
	margen      = 4.0
)

func ticket(d Documento, alto float64) *fpdf.Fpdf {
	pdf := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: anchoTicket, Ht: alto}})
	pdf.SetMargins(margen, margen, margen)
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetTitle(d.titulo()+" "+d.Comprobante.Documento(), true)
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
	fila := func(estilo string, tam float64, izquierda, derecha string) {
		pdf.SetFont("Helvetica", estilo, tam)
		pdf.CellFormat(ancho-25, tam*0.5, tr(izquierda), "", 0, "L", false, 0, "")
		pdf.CellFormat(25, tam*0.5, tr(derecha), "", 1, "R", false, 0, "")
	}

	nombre, lineas := d.empresa()
	if img, tipo := d.logo(); img != nil {
		if _, alto := ponerLogo(pdf, img, tipo, margen+(ancho-44)/2, pdf.GetY(), 44, 18, true); alto > 0 {
			pdf.SetY(pdf.GetY() + alto + 2)
		}
	}
	centro("B", 11, nombre)
	for _, l := range lineas {
		centro("", 8, l)
	}
	separador()
	centro("B", 10, d.titulo())
	centro("B", 10, d.Comprobante.Documento())
	if aviso := d.aviso(); aviso != "" {
		centro("B", 8, "*** "+aviso+" ***")
	}
	separador()

	pdf.SetFont("Helvetica", "", 8)
	for _, dato := range d.cliente() {
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(17, 3.6, tr(dato[0]+":"), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.MultiCell(ancho-17, 3.6, tr(dato[1]), "", "L", false)
	}
	separador()

	fila("B", 8, "Cant.  Descripción", "Importe")
	pdf.Ln(0.5)
	for _, l := range d.Comprobante.Lineas {
		pdf.SetFont("Helvetica", "", 8)
		texto := cantidad(l.Cantidad) + "  " + l.Descripcion
		renglones := pdf.SplitLines([]byte(tr(texto)), ancho-22)
		for i, r := range renglones {
			derecha := ""
			if i == 0 {
				derecha = soles(l.Total)
			}
			pdf.CellFormat(ancho-22, 3.6, string(r), "", 0, "L", false, 0, "")
			pdf.CellFormat(22, 3.6, derecha, "", 1, "R", false, 0, "")
		}
		if l.Cantidad.Cmp(uno) != 0 {
			pdf.SetFont("Helvetica", "", 7)
			pdf.CellFormat(ancho, 3.2, tr("     P. unit. "+soles(l.PrecioUnitario)), "", 1, "L", false, 0, "")
		}
	}
	separador()

	for _, t := range d.totales() {
		fila("", 8, t[0], "S/ "+t[1])
	}
	fila("B", 11, "TOTAL", "S/ "+soles(d.Comprobante.Total))
	pdf.Ln(0.5)
	pdf.SetFont("Helvetica", "", 7)
	pdf.MultiCell(ancho, 3.2, tr(d.leyenda()), "", "L", false)

	if d.Pedido != nil && len(d.Pedido.Pagos) > 0 {
		separador()
		for _, p := range d.Pedido.Pagos {
			fila("", 8, metodos[p.Metodo], "S/ "+soles(p.Monto))
			if p.Recibido != nil && p.Vuelto.Sign() > 0 {
				fila("", 7, "   Recibido S/ "+soles(*p.Recibido), "Vuelto S/ "+soles(p.Vuelto))
			}
		}
		if d.Pedido.Propina.Sign() > 0 {
			fila("", 8, "Propina", "S/ "+soles(d.Pedido.Propina))
		}
	}

	if qr := d.qr(); qr != nil {
		separador()
		pdf.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qr))
		lado := 28.0
		pdf.ImageOptions("qr", (anchoTicket-lado)/2, pdf.GetY(), lado, lado, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		pdf.SetY(pdf.GetY() + lado + 1)
		centro("", 6.5, "Resumen: "+*d.Comprobante.Hash)
	}
	if qr := d.qrEncuesta(); qr != nil {
		separador()
		centro("B", 8, "¿Cómo te atendimos?")
		pdf.RegisterImageOptionsReader("encuesta", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qr))
		lado := 24.0
		pdf.ImageOptions("encuesta", (anchoTicket-lado)/2, pdf.GetY()+0.5, lado, lado, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		pdf.SetY(pdf.GetY() + lado + 1.5)
		centro("", 7, "Escanea y califica tu visita")
	}
	separador()
	centro("", 6.5, d.pie())
	centro("B", 8, "¡Gracias por su visita!")

	return pdf
}
