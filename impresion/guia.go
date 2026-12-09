package impresion

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
	qrcode "github.com/skip2/go-qrcode"

	"app/models"
	"app/sunat"
)

// GuiaImpresa es la guía de remisión con lo que va en su representación impresa. La guía trae sus
// bienes y sus sucursales; Emisor es nil si la empresa aún no se configuró.
type GuiaImpresa struct {
	Guia   models.Guia
	Emisor *models.Emisor
}

const tituloGuia = "GUÍA DE REMISIÓN ELECTRÓNICA REMITENTE"

var modalidades = map[string]string{
	models.TransportePublico: "Transporte público",
	models.TransportePrivado: "Transporte privado",
}

func (d GuiaImpresa) documento() string {
	if doc := d.Guia.Documento(); doc != "" {
		return doc
	}

	return "BORRADOR"
}

// aviso marca en el papel una guía que no vale como sustento del traslado.
func (d GuiaImpresa) aviso() string {
	switch d.Guia.Estado {
	case models.GuiaBorrador:
		return "BORRADOR · SIN VALIDEZ"
	case models.GuiaAnulada:
		return "ANULADA"
	case models.GuiaRechazada:
		return "RECHAZADA POR SUNAT"
	case models.GuiaPendiente, models.GuiaEnviando, models.GuiaEnviada, models.GuiaError:
		return "PENDIENTE DE RESPUESTA DE SUNAT"
	}
	if d.Guia.Entorno != nil && *d.Guia.Entorno == sunat.Beta {
		return "PRUEBA · SIN VALIDEZ TRIBUTARIA"
	}

	return ""
}

func (d GuiaImpresa) empresa() (nombre string, lineas []string) {
	if d.Emisor == nil {
		if s := d.Guia.Sucursal; s != nil {
			return strings.ToUpper(s.Nombre), []string{s.Direccion}
		}
		return "", nil
	}
	e := d.Emisor
	if e.NombreComercial != nil && *e.NombreComercial != "" {
		lineas = append(lineas, *e.NombreComercial)
	}

	return e.RazonSocial, append(lineas, "RUC "+e.RUC, e.Direccion+" - "+e.Distrito+" - "+e.Provincia)
}

func punto(ubigeo, direccion string, codigo *string) string {
	texto := direccion + " (ubigeo " + ubigeo
	if codigo != nil {
		texto += ", establecimiento " + *codigo
	}

	return texto + ")"
}

// datos son los del traslado, en el orden en que se leen.
func (d GuiaImpresa) datos() [][2]string {
	g := d.Guia
	var datos [][2]string
	if g.EmitidaEn != nil {
		datos = append(datos, [2]string{"Emisión", g.EmitidaEn.In(sunat.Lima).Format("02/01/2006 15:04")})
	}
	datos = append(datos,
		[2]string{"Inicio traslado", g.TrasladoEn.Format("02/01/2006")},
		[2]string{"Motivo", g.Motivo + " - " + models.MotivosTraslado[g.Motivo]},
	)
	if g.MotivoDescripcion != nil {
		datos = append(datos, [2]string{"Detalle", *g.MotivoDescripcion})
	}
	datos = append(datos,
		[2]string{"Destinatario", documentos[g.DestinatarioTipoDoc] + " " + g.DestinatarioNumDoc + " - " + g.DestinatarioNombre},
		[2]string{"Partida", punto(g.PartidaUbigeo, g.PartidaDireccion, g.PartidaCodigo)},
		[2]string{"Llegada", punto(g.LlegadaUbigeo, g.LlegadaDireccion, g.LlegadaCodigo)},
		[2]string{"Modalidad", modalidades[g.Modalidad]},
	)
	if g.Modalidad == models.TransportePublico {
		transportista := "RUC " + deref(g.TransportistaRUC) + " - " + deref(g.TransportistaNombre)
		if g.TransportistaMTC != nil {
			transportista += " (MTC " + *g.TransportistaMTC + ")"
		}
		datos = append(datos, [2]string{"Transportista", transportista})
	} else {
		datos = append(datos,
			[2]string{"Conductor", "DNI " + deref(g.ConductorDoc) + " - " + deref(g.ConductorNombres) + " " +
				deref(g.ConductorApellidos) + " (licencia " + deref(g.ConductorLicencia) + ")"},
			[2]string{"Placa", deref(g.VehiculoPlaca)},
		)
	}
	peso := sinCeros(g.PesoBruto.Round(3)) + " " + g.PesoUnidad
	if g.Bultos != nil && *g.Bultos > 0 {
		peso += fmt.Sprintf(" · %d bultos", *g.Bultos)
	}
	datos = append(datos, [2]string{"Peso bruto", peso})
	if g.DocTipo != nil && g.DocNumero != nil {
		datos = append(datos, [2]string{"Documento", models.DocsRelacionados[*g.DocTipo] + " " + *g.DocNumero})
	}
	if g.Observaciones != nil {
		datos = append(datos, [2]string{"Observaciones", *g.Observaciones})
	}

	return datos
}

// qr lleva el enlace de consulta que SUNAT pone en la constancia; sin él, los datos de la guía.
func (d GuiaImpresa) qr() []byte {
	g := d.Guia
	texto := deref(g.SunatQR)
	if texto == "" && g.Hash != nil && d.Emisor != nil {
		texto = strings.Join([]string{d.Emisor.RUC, sunat.GuiaRemitente, deref(g.Serie), fmt.Sprint(*g.Numero),
			g.DestinatarioTipoDoc, g.DestinatarioNumDoc, *g.Hash}, "|") + "|"
	}
	if texto == "" {
		return nil
	}
	png, err := qrcode.Encode(texto, qrcode.Medium, 300)
	if err != nil {
		return nil
	}

	return png
}

const pieGuia = "Representación impresa de la guía de remisión electrónica remitente. Consulte su validez en www.sunat.gob.pe"

// PDFGuia arma la guía en el formato pedido (A4 o Ticket).
func PDFGuia(d GuiaImpresa, formato string) ([]byte, error) {
	var pdf *fpdf.Fpdf
	if formato == A4 {
		pdf = guiaA4(d)
	} else {
		alto := guiaTicket(d, 1000).GetY() + 6
		pdf = guiaTicket(d, alto)
	}

	var salida bytes.Buffer
	if err := pdf.Output(&salida); err != nil {
		return nil, err
	}

	return salida.Bytes(), nil
}

func guiaA4(d GuiaImpresa) *fpdf.Fpdf {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(15, 15, 15)
	pdf.SetAutoPageBreak(true, 20)
	pdf.SetTitle(tituloGuia+" "+d.documento(), true)
	pdf.AddPage()
	tr := pdf.UnicodeTranslatorFromDescriptor("")
	const ancho = 180.0

	nombre, lineas := d.empresa()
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
	pdf.Rect(x, y, 60, 28, "D")
	pdf.SetXY(x, y+3)
	pdf.SetFont("Helvetica", "B", 11)
	if d.Emisor != nil {
		pdf.CellFormat(60, 6, "R.U.C. "+d.Emisor.RUC, "", 2, "C", false, 0, "")
	}
	pdf.SetFillColor(31, 41, 55)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.MultiCell(60, 5, tr(tituloGuia), "", "C", true)
	pdf.SetX(x)
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "B", 12)
	pdf.CellFormat(60, 8, d.documento(), "", 1, "C", false, 0, "")

	pdf.SetY(max(finEmpresa, y+28) + 5)
	if aviso := d.aviso(); aviso != "" {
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
	for _, dato := range d.datos() {
		pdf.SetX(18)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.CellFormat(30, 5, tr(dato[0]+":"), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 9)
		pdf.MultiCell(ancho-36, 5, tr(dato[1]), "", "L", false)
	}
	pdf.Rect(15, inicio, ancho, pdf.GetY()-inicio+2, "D")
	pdf.SetY(pdf.GetY() + 6)

	columnas := []struct {
		titulo string
		ancho  float64
		alinea string
	}{{"Ítem", 12, "C"}, {"Código", 22, "L"}, {"Descripción", 102, "L"}, {"Unidad", 18, "C"}, {"Cantidad", 26, "R"}}
	pdf.SetFillColor(31, 41, 55)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 9)
	for _, c := range columnas {
		pdf.CellFormat(c.ancho, 7, tr(c.titulo), "", 0, c.alinea, true, 0, "")
	}
	pdf.Ln(-1)
	pdf.SetTextColor(31, 41, 55)
	pdf.SetFont("Helvetica", "", 9)
	for i, item := range d.Guia.Items {
		renglones := pdf.SplitLines([]byte(tr(item.Descripcion)), columnas[2].ancho-2)
		alto := 5.5 * float64(len(renglones))
		valores := []string{fmt.Sprint(i + 1), deref(item.Codigo), "", item.Unidad, cantidad(item.Cantidad)}
		yFila := pdf.GetY()
		for k, c := range columnas {
			if k == 2 {
				xDesc := pdf.GetX()
				pdf.MultiCell(c.ancho, 5.5, tr(item.Descripcion), "", "L", false)
				pdf.SetXY(xDesc+c.ancho, yFila)
				continue
			}
			pdf.CellFormat(c.ancho, 5.5, tr(valores[k]), "", 0, c.alinea, false, 0, "")
		}
		pdf.SetY(yFila + alto)
		pdf.Line(15, pdf.GetY(), 15+ancho, pdf.GetY())
	}
	pdf.Ln(6)

	pdf.SetFont("Helvetica", "", 8)
	pdf.SetTextColor(75, 85, 99)
	if qr := d.qr(); qr != nil {
		yQR := pdf.GetY()
		pdf.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qr))
		pdf.ImageOptions("qr", 15, yQR, 30, 30, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		pdf.SetXY(50, yQR+8)
		if d.Guia.Hash != nil {
			pdf.MultiCell(145, 4.5, tr("Resumen: "+*d.Guia.Hash), "", "L", false)
			pdf.SetX(50)
		}
		pdf.MultiCell(145, 4.5, tr(pieGuia), "", "L", false)
	} else {
		pdf.MultiCell(ancho, 4.5, tr(pieGuia), "", "C", false)
	}

	return pdf
}

func guiaTicket(d GuiaImpresa, alto float64) *fpdf.Fpdf {
	pdf := fpdf.NewCustom(&fpdf.InitType{UnitStr: "mm", Size: fpdf.SizeType{Wd: anchoTicket, Ht: alto}})
	pdf.SetMargins(margen, margen, margen)
	pdf.SetAutoPageBreak(false, 0)
	pdf.SetTitle(tituloGuia+" "+d.documento(), true)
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

	nombre, lineas := d.empresa()
	centro("B", 11, nombre)
	for _, l := range lineas {
		centro("", 8, l)
	}
	separador()
	centro("B", 9, tituloGuia)
	centro("B", 10, d.documento())
	if aviso := d.aviso(); aviso != "" {
		centro("B", 8, "*** "+aviso+" ***")
	}
	separador()

	for _, dato := range d.datos() {
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.MultiCell(ancho, 3.4, tr(dato[0]+":"), "", "L", false)
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.MultiCell(ancho, 3.4, tr(dato[1]), "", "L", false)
	}
	separador()

	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(ancho-20, 4, tr("Descripción"), "", 0, "L", false, 0, "")
	pdf.CellFormat(20, 4, tr("Cantidad"), "", 1, "R", false, 0, "")
	for _, item := range d.Guia.Items {
		pdf.SetFont("Helvetica", "", 8)
		renglones := pdf.SplitLines([]byte(tr(item.Descripcion)), ancho-20)
		for i, r := range renglones {
			derecha := ""
			if i == 0 {
				derecha = cantidad(item.Cantidad) + " " + item.Unidad
			}
			pdf.CellFormat(ancho-20, 3.6, string(r), "", 0, "L", false, 0, "")
			pdf.CellFormat(20, 3.6, derecha, "", 1, "R", false, 0, "")
		}
	}

	if qr := d.qr(); qr != nil {
		separador()
		pdf.RegisterImageOptionsReader("qr", fpdf.ImageOptions{ImageType: "PNG"}, bytes.NewReader(qr))
		lado := 28.0
		pdf.ImageOptions("qr", (anchoTicket-lado)/2, pdf.GetY(), lado, lado, false, fpdf.ImageOptions{ImageType: "PNG"}, 0, "")
		pdf.SetY(pdf.GetY() + lado + 1)
		if d.Guia.Hash != nil {
			centro("", 6.5, "Resumen: "+*d.Guia.Hash)
		}
	}
	separador()
	centro("", 6.5, pieGuia)

	return pdf
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
