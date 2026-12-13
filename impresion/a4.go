package impresion

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
)

type color [3]int

var (
	tinta   = color{17, 24, 39}
	gris    = color{100, 116, 139}
	borde   = color{226, 232, 240}
	fondo   = color{248, 250, 252}
	cebra   = color{250, 251, 253}
	acento  = color{30, 58, 95}
	rojo    = color{185, 28, 28}
	rojoSua = color{254, 226, 226}
)

type hoja struct {
	*fpdf.Fpdf
	tr func(string) string
}

func (h hoja) texto(c color)   { h.SetTextColor(c[0], c[1], c[2]) }
func (h hoja) relleno(c color) { h.SetFillColor(c[0], c[1], c[2]) }
func (h hoja) linea(c color)   { h.SetDrawColor(c[0], c[1], c[2]) }

const (
	margenA4 = 15.0
	anchoA4  = 180.0
)

func a4(d Documento) *fpdf.Fpdf {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margenA4, 14, margenA4)
	pdf.SetAutoPageBreak(true, 22)
	pdf.SetTitle(d.titulo()+" "+d.Comprobante.Documento(), true)
	h := hoja{pdf, pdf.UnicodeTranslatorFromDescriptor("")}
	pdf.AliasNbPages("")
	pdf.SetFooterFunc(func() { h.pieDePagina() })
	pdf.AddPage()

	h.relleno(acento)
	pdf.Rect(0, 0, 210, 3, "F")

	h.cabecera(d)
	if aviso := d.aviso(); aviso != "" {
		h.aviso(aviso)
	}
	h.datosCliente(d)
	h.detalle(d)
	h.totales(d)
	h.validacion(d)

	return pdf
}

// cabecera: la empresa a la izquierda y el recuadro con RUC, tipo y número a la derecha.
func (h hoja) cabecera(d Documento) {
	nombre, lineas := d.empresa()
	xTexto, altoLogo := margenA4, 0.0
	if img, tipo := d.logo(); img != nil {
		w, alto := ponerLogo(h.Fpdf, img, tipo, margenA4, 14, 34, 24, false)
		if w > 0 {
			xTexto, altoLogo = margenA4+w+5, alto
		}
	}
	anchoTexto := 127 - xTexto
	h.SetLeftMargin(xTexto)
	h.SetXY(xTexto, 14)
	h.texto(tinta)
	h.SetFont("Helvetica", "B", 15)
	h.MultiCell(anchoTexto, 6.5, h.tr(nombre), "", "L", false)
	for i, l := range lineas {
		if i == 0 && d.Emisor != nil && d.Emisor.NombreComercial != nil && l == *d.Emisor.NombreComercial {
			h.texto(acento)
			h.SetFont("Helvetica", "B", 10)
			h.MultiCell(anchoTexto, 5.5, h.tr(l), "", "L", false)
			h.Ln(1)
			continue
		}
		h.texto(gris)
		h.SetFont("Helvetica", "", 8.5)
		h.MultiCell(anchoTexto, 4.3, h.tr(l), "", "L", false)
	}
	finEmpresa := max(h.GetY(), 14+altoLogo)
	h.SetLeftMargin(margenA4)

	x, y, w := 135.0, 14.0, 60.0
	h.linea(acento)
	h.SetLineWidth(0.5)
	h.relleno(acento)
	h.RoundedRect(x, y, w, 9, 2.5, "12", "FD")
	h.SetXY(x, y+1.5)
	h.texto(color{255, 255, 255})
	h.SetFont("Helvetica", "B", 10.5)
	ruc := "COMPROBANTE"
	if d.Emisor != nil {
		ruc = "R.U.C. " + d.Emisor.RUC
	}
	h.CellFormat(w, 6, h.tr(ruc), "", 2, "C", false, 0, "")
	h.SetXY(x, y+11)
	h.texto(tinta)
	h.SetFont("Helvetica", "B", 9)
	h.MultiCell(w, 4.5, h.tr(d.titulo()), "", "C", false)
	h.SetX(x)
	h.texto(acento)
	h.SetFont("Helvetica", "B", 15)
	h.CellFormat(w, 9, h.tr(d.Comprobante.Documento()), "", 1, "C", false, 0, "")
	alto := h.GetY() - y + 1.5
	h.RoundedRect(x, y, w, alto, 2.5, "1234", "D")

	h.SetY(max(finEmpresa, y+alto) + 6)
}

func (h hoja) aviso(texto string) {
	y := h.GetY()
	h.relleno(rojoSua)
	h.RoundedRect(margenA4, y, anchoA4, 7, 2, "1234", "F")
	h.SetXY(margenA4, y+0.5)
	h.texto(rojo)
	h.SetFont("Helvetica", "B", 8.5)
	h.CellFormat(anchoA4, 6, h.tr(texto), "", 1, "C", false, 0, "")
	h.SetY(y + 10)
}

// datosCliente reparte los datos en dos columnas: quién compra a la izquierda y el pedido a la derecha.
func (h hoja) datosCliente(d Documento) {
	var izquierda, derecha [][2]string
	for _, dato := range d.cliente() {
		switch dato[0] {
		case "Cliente", "DNI", "RUC", "C.E.", "Dirección":
			izquierda = append(izquierda, dato)
		default:
			derecha = append(derecha, dato)
		}
	}
	derecha = append(derecha, [2]string{"Moneda", "Soles (PEN)"})

	y := h.GetY()
	columna := func(x, w float64, datos [][2]string) float64 {
		h.SetY(y + 4)
		for _, dato := range datos {
			h.SetX(x)
			h.texto(gris)
			h.SetFont("Helvetica", "B", 7)
			h.CellFormat(w, 3.8, h.tr(strings.ToUpper(dato[0])), "", 2, "L", false, 0, "")
			h.texto(tinta)
			h.SetFont("Helvetica", "", 9.5)
			h.MultiCell(w, 4.6, h.tr(dato[1]), "", "L", false)
			h.Ln(1.4)
		}
		return h.GetY()
	}
	fin := max(columna(margenA4+5, 95, izquierda), columna(margenA4+110, 65, derecha))

	h.linea(borde)
	h.SetLineWidth(0.3)
	h.relleno(fondo)
	h.RoundedRect(margenA4, y, anchoA4, fin-y+2, 3, "1234", "D")
	h.SetY(fin + 7)
}

var columnas = []struct {
	titulo  string
	anchoA4 float64
	alinea  string
}{
	{"N°", 10, "C"}, {"Descripción", 90, "L"}, {"Und.", 14, "C"}, {"Cant.", 16, "R"},
	{"P. unit.", 24, "R"}, {"Importe", 26, "R"},
}

func (h hoja) encabezadoTabla() {
	h.relleno(acento)
	h.texto(color{255, 255, 255})
	h.SetFont("Helvetica", "B", 8)
	y := h.GetY()
	h.RoundedRect(margenA4, y, anchoA4, 8, 2, "12", "F")
	h.SetXY(margenA4, y)
	for _, c := range columnas {
		h.CellFormat(c.anchoA4, 8, " "+h.tr(strings.ToUpper(c.titulo))+" ", "", 0, c.alinea, false, 0, "")
	}
	h.Ln(-1)
}

func (h hoja) detalle(d Documento) {
	h.encabezadoTabla()
	h.SetFont("Helvetica", "", 9)
	h.linea(borde)
	h.SetLineWidth(0.2)
	const renglon = 5.0
	for i, l := range d.Comprobante.Lineas {
		desc := h.SplitLines([]byte(h.tr(l.Descripcion)), columnas[1].anchoA4-3)
		alto := renglon*float64(len(desc)) + 3
		if h.GetY()+alto > 270 {
			h.AddPage()
			h.encabezadoTabla()
			h.SetFont("Helvetica", "", 9)
		}
		y := h.GetY()
		if i%2 == 1 {
			h.relleno(cebra)
			h.Rect(margenA4, y, anchoA4, alto, "F")
		}
		valores := []string{fmt.Sprint(i + 1), "", l.Unidad, cantidad(l.Cantidad), soles(l.PrecioUnitario), soles(l.Total)}
		h.SetXY(margenA4, y+1.5)
		for k, c := range columnas {
			h.texto(tinta)
			if k == 0 || k == 2 {
				h.texto(gris)
			}
			if k == 1 {
				x := h.GetX()
				h.MultiCell(c.anchoA4, renglon, h.tr(l.Descripcion), "", "L", false)
				h.SetXY(x+c.anchoA4, y+1.5)
				continue
			}
			if k == 5 {
				h.SetFont("Helvetica", "B", 9)
			}
			h.CellFormat(c.anchoA4, renglon, " "+valores[k]+" ", "", 0, c.alinea, false, 0, "")
			h.SetFont("Helvetica", "", 9)
		}
		h.SetY(y + alto)
		h.Line(margenA4, h.GetY(), margenA4+anchoA4, h.GetY())
	}
	h.Ln(6)
}

// totales: el importe en letras y los pagos a la izquierda; la base, el IGV y el total a la derecha.
func (h hoja) totales(d Documento) {
	if h.GetY() > 230 {
		h.AddPage()
	}
	y := h.GetY()

	h.SetXY(margenA4, y)
	h.texto(gris)
	h.SetFont("Helvetica", "B", 7)
	h.CellFormat(100, 3.8, "IMPORTE EN LETRAS", "", 2, "L", false, 0, "")
	h.texto(tinta)
	h.SetFont("Helvetica", "", 9)
	h.MultiCell(100, 4.6, h.tr(d.leyenda()), "", "L", false)
	if d.Pedido != nil && len(d.Pedido.Pagos) > 0 {
		h.Ln(3)
		h.texto(gris)
		h.SetFont("Helvetica", "B", 7)
		h.CellFormat(100, 3.8, "FORMA DE PAGO", "", 2, "L", false, 0, "")
		h.texto(tinta)
		h.SetFont("Helvetica", "", 9)
		for _, p := range d.Pedido.Pagos {
			h.SetX(margenA4)
			h.CellFormat(40, 4.8, h.tr(metodos[p.Metodo]), "", 0, "L", false, 0, "")
			h.CellFormat(30, 4.8, "S/ "+soles(p.Monto), "", 1, "R", false, 0, "")
		}
	}
	finIzquierda := h.GetY()

	x, w := 125.0, 70.0
	h.SetY(y)
	h.SetFont("Helvetica", "", 9)
	for _, t := range d.totales() {
		h.SetX(x)
		h.texto(gris)
		h.CellFormat(38, 6, h.tr(t[0]), "", 0, "L", false, 0, "")
		h.texto(tinta)
		h.CellFormat(w-38, 6, "S/ "+t[1], "", 1, "R", false, 0, "")
		h.linea(borde)
		h.Line(x, h.GetY(), x+w, h.GetY())
	}
	h.Ln(2)
	yTotal := h.GetY()
	h.relleno(acento)
	h.RoundedRect(x, yTotal, w, 11, 2.5, "1234", "F")
	h.SetXY(x+3, yTotal+2.5)
	h.texto(color{255, 255, 255})
	h.SetFont("Helvetica", "B", 10)
	h.CellFormat(25, 6, "TOTAL", "", 0, "L", false, 0, "")
	h.SetFont("Helvetica", "B", 13)
	h.CellFormat(w-31, 6, "S/ "+soles(d.Comprobante.Total), "", 1, "R", false, 0, "")

	h.SetY(max(finIzquierda, yTotal+11) + 8)
}

// validacion: el QR de SUNAT con el resumen y la leyenda de la representación impresa.
func (h hoja) validacion(d Documento) {
	qr := d.qr()
	alto := 14.0
	if qr != nil {
		alto = 34
	}
	if h.GetY()+alto > 270 {
		h.AddPage()
	}
	y := h.GetY()
	h.linea(borde)
	h.SetLineWidth(0.3)
	h.RoundedRect(margenA4, y, anchoA4, alto, 3, "1234", "D")

	x, w := margenA4+5, anchoA4-10.0
	if qr != nil {
		h.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qr))
		h.ImageOptions("qr", margenA4+3, y+2, 30, 30, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		x, w = margenA4+38, anchoA4-42
	}
	h.SetXY(x, y+4)
	h.texto(tinta)
	h.SetFont("Helvetica", "B", 8.5)
	h.MultiCell(w, 4.4, h.tr(d.pie()), "", "L", false)
	h.texto(gris)
	h.SetFont("Helvetica", "", 8)
	if d.Comprobante.Hash != nil && qr != nil {
		h.SetX(x)
		h.MultiCell(w, 4.2, h.tr("Resumen: "+*d.Comprobante.Hash), "", "L", false)
	}
	if m := d.Comprobante.SunatMensaje; m != nil && d.Comprobante.Electronico() && d.aviso() == "" {
		h.SetX(x)
		h.MultiCell(w, 4.2, h.tr(*m), "", "L", false)
	}
}

func (h hoja) pieDePagina() {
	h.SetY(-14)
	h.linea(borde)
	h.SetLineWidth(0.3)
	h.Line(margenA4, h.GetY(), margenA4+anchoA4, h.GetY())
	h.Ln(2)
	h.texto(gris)
	h.SetFont("Helvetica", "", 7.5)
	h.CellFormat(anchoA4/2, 4, h.tr("¡Gracias por su preferencia!"), "", 0, "L", false, 0, "")
	h.CellFormat(anchoA4/2, 4, h.tr(fmt.Sprintf("Página %d de {nb}", h.PageNo())), "", 0, "R", false, 0, "")
}
