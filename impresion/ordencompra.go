package impresion

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
	"go.laravel.com/numeric"

	"app/models"
)

// OrdenImpresa es la orden de compra como se manda al proveedor. La orden trae su proveedor, quién la
// hizo y la aprobó, y sus ítems con lo que va a cada sucursal; Emisor es nil si la empresa aún no se
// configuró.
type OrdenImpresa struct {
	Orden     models.OrdenCompra
	Emisor    *models.Emisor
	ImpresoEn time.Time
}

const tituloOrden = "ORDEN DE COMPRA"

func (o OrdenImpresa) numero() string {
	return fmt.Sprintf("N° %06d", o.Orden.ID)
}

func (o OrdenImpresa) aviso() string {
	switch o.Orden.Estado {
	case models.OrdenBorrador:
		return "BORRADOR · AÚN NO APROBADA"
	case models.OrdenAnulada:
		return "ANULADA"
	}

	return ""
}

func (o OrdenImpresa) empresa() (string, []string) {
	return Documento{Emisor: o.Emisor}.empresa()
}

func (o OrdenImpresa) proveedor() [][2]string {
	orden := o.Orden
	var datos [][2]string
	if p := orden.Proveedor; p != nil {
		datos = append(datos, [2]string{"Proveedor", p.RazonSocial})
		if p.NumDoc != nil {
			datos = append(datos, [2]string{strings.ToUpper(p.TipoDoc), *p.NumDoc})
		}
		if p.Direccion != nil && *p.Direccion != "" {
			datos = append(datos, [2]string{"Dirección", *p.Direccion})
		}
		contacto := strings.TrimSpace(deref(p.Contacto) + " " + deref(p.Telefono))
		if contacto != "" {
			datos = append(datos, [2]string{"Contacto", contacto})
		}
	}
	datos = append(datos, [2]string{"Emisión", orden.Fecha.Format("02/01/2006")})
	if orden.EntregaEn != nil {
		datos = append(datos, [2]string{"Entrega", orden.EntregaEn.Format("02/01/2006")})
	}
	condicion := "Contado"
	if orden.Condicion == models.CompraCredito {
		condicion = "Crédito"
		if orden.Proveedor != nil && orden.Proveedor.DiasCredito > 0 {
			condicion += fmt.Sprintf(" a %d días", orden.Proveedor.DiasCredito)
		}
	}

	return append(datos, [2]string{"Condición", condicion})
}

// entrega es lo que va a una sucursal: su nombre, su dirección y cada insumo con su cantidad.
type entrega struct {
	sucursal  string
	direccion string
	renglones []string
}

func (o OrdenImpresa) entregas() []entrega {
	var lista []entrega
	porSucursal := map[int64]int{}
	for _, item := range o.Orden.Items {
		for _, d := range item.Destinos {
			n, ok := porSucursal[d.SucursalID]
			if !ok {
				n = len(lista)
				porSucursal[d.SucursalID] = n
				e := entrega{sucursal: fmt.Sprintf("Sucursal %d", d.SucursalID)}
				if d.Sucursal != nil {
					e.sucursal, e.direccion = d.Sucursal.Nombre, d.Sucursal.Direccion
				}
				lista = append(lista, e)
			}
			lista[n].renglones = append(lista[n].renglones,
				fmt.Sprintf("%s %s  %s", cantidad(d.Cantidad), item.Unidad, item.Descripcion))
		}
	}

	return lista
}

func (o OrdenImpresa) firmas() [2]string {
	elaboro, aprobo := "Elaborado por", "Aprobado por"
	if o.Orden.User != nil {
		elaboro += ": " + o.Orden.User.Name
	}
	if o.Orden.Aprobador != nil {
		aprobo += ": " + o.Orden.Aprobador.Name
	}

	return [2]string{elaboro, aprobo}
}

// PDFOrdenCompra arma la orden de compra en A4.
func PDFOrdenCompra(o OrdenImpresa) ([]byte, error) {
	var salida bytes.Buffer
	if err := ordenA4(o).Output(&salida); err != nil {
		return nil, err
	}

	return salida.Bytes(), nil
}

func ordenA4(o OrdenImpresa) *fpdf.Fpdf {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	pdf.SetTitle(tituloOrden+" "+o.numero(), true)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	const ancho = 180.0

	nombre, lineas := o.empresa()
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
	pdf.CellFormat(60, 7, tr(tituloOrden), "", 2, "C", true, 0, "")
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(60, 9, tr(o.numero()), "", 1, "C", false, 0, "")

	pdf.SetY(max(finEmpresa, y+20) + 5)
	if aviso := o.aviso(); aviso != "" {
		pdf.SetTextColor(185, 28, 28)
		pdf.SetFont("Helvetica", "B", 10)
		pdf.CellFormat(ancho, 6, tr(aviso), "", 1, "C", false, 0, "")
		pdf.SetTextColor(31, 41, 55)
		pdf.Ln(1)
	}

	pdf.SetDrawColor(209, 213, 219)
	pdf.SetLineWidth(0.2)
	inicio := pdf.GetY()
	pdf.SetY(inicio + 2)
	for _, dato := range o.proveedor() {
		pdf.SetX(18)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(25, 5, tr(dato[0]+":"), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		pdf.MultiCell(ancho-31, 5, tr(dato[1]), "", "L", false)
	}
	pdf.Rect(15, inicio, ancho, pdf.GetY()-inicio+2, "D")
	pdf.SetY(pdf.GetY() + 6)

	columnas := []struct {
		titulo string
		ancho  float64
		alinea string
	}{
		{"Ítem", 12, "C"}, {"Cant.", 20, "R"}, {"Und.", 14, "C"}, {"Descripción", 84, "L"},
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
	for i, item := range o.Orden.Items {
		renglones := pdf.SplitLines([]byte(tr(item.Descripcion)), columnas[3].ancho-2)
		alto := 5.5 * float64(len(renglones))
		valores := []string{
			fmt.Sprint(i + 1), cantidad(item.Cantidad), item.Unidad, "", precio(item.Costo), soles(item.Subtotal),
		}
		yFila := pdf.GetY()
		for k, c := range columnas {
			if k == 3 {
				xDesc := pdf.GetX()
				pdf.MultiCell(c.ancho, 5.5, tr(item.Descripcion), "", "L", false)
				pdf.SetXY(xDesc+c.ancho, yFila)
				continue
			}
			pdf.CellFormat(c.ancho, 5.5, valores[k], "", 0, c.alinea, false, 0, "")
		}
		pdf.SetY(yFila + alto)
		pdf.Line(15, pdf.GetY(), 15+ancho, pdf.GetY())
	}
	pdf.Ln(2)
	pdf.SetX(125)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(40, 8, "TOTAL", "T", 0, "R", false, 0, "")
	pdf.CellFormat(30, 8, "S/ "+soles(o.Orden.Total), "T", 1, "R", false, 0, "")
	pdf.Ln(4)

	pdf.SetFillColor(31, 41, 55)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.CellFormat(ancho, 6, tr(" Entrega por sucursal"), "", 1, "L", true, 0, "")
	pdf.SetTextColor(31, 41, 55)
	for _, e := range o.entregas() {
		pdf.SetFont("Helvetica", "B", 9)
		titulo := e.sucursal
		if e.direccion != "" {
			titulo += " · " + e.direccion
		}
		pdf.MultiCell(ancho, 5.5, tr(" "+titulo), "B", "L", false)
		pdf.SetFont("Helvetica", "", 9)
		for _, r := range e.renglones {
			pdf.MultiCell(ancho, 5, tr("   "+r), "", "L", false)
		}
		pdf.Ln(1.5)
	}

	if nota := o.Orden.Nota; nota != nil {
		pdf.Ln(2)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(15, 5, "Nota:", "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		pdf.MultiCell(ancho-15, 5, tr(*nota), "", "L", false)
	}

	if pdf.GetY() > 297-20-35 {
		pdf.AddPage()
	}
	pdf.Ln(16)
	yFirma := pdf.GetY()
	pdf.SetDrawColor(31, 41, 55)
	pdf.SetFont("Helvetica", "", 9)
	for i, firma := range o.firmas() {
		xFirma := 25.0 + float64(i)*90
		pdf.Line(xFirma, yFirma, xFirma+70, yFirma)
		pdf.SetXY(xFirma, yFirma+1.5)
		pdf.CellFormat(70, 5, tr(firma), "", 0, "C", false, 0, "")
	}
	pdf.SetY(yFirma + 14)
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(75, 85, 99)
	pdf.CellFormat(ancho, 4.5, tr("Impreso el "+fechaHora(o.ImpresoEn)), "", 1, "C", false, 0, "")

	return pdf
}

// precio muestra el precio unitario con hasta 4 decimales, y al menos 2.
func precio(n numeric.Decimal) string {
	s := sinCeros(n.Round(4))
	switch i := strings.Index(s, "."); {
	case i < 0:
		return s + ".00"
	case len(s)-i == 2:
		return s + "0"
	}

	return s
}
