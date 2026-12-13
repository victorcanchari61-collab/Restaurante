// Package impresion arma la representación impresa (PDF) de una nota de venta, boleta o factura:
// en ticket de 80 mm para la impresora de caja o en A4.
package impresion

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"github.com/go-pdf/fpdf"
	qrcode "github.com/skip2/go-qrcode"
	"go.laravel.com/numeric"

	"app/models"
	"app/sunat"
)

const (
	Ticket = "ticket"
	A4     = "a4"
)

// Documento es todo lo que va impreso. Emisor es nil si la empresa aún no se configuró (solo notas de venta),
// y Pedido trae la mesa y los pagos cuando el comprobante salió de un cobro.
type Documento struct {
	Comprobante models.Comprobante
	Emisor      *models.Emisor
	Sucursal    models.Sucursal
	Pedido      *models.Pedido
	// Afectado es, en una nota, la boleta o factura que corrige.
	Afectado *models.Comprobante
	// Encuesta es el enlace para que el cliente califique su visita; vacío, el ticket no lo trae.
	Encuesta string
}

var titulos = map[string]string{
	models.TipoNotaVenta:   "NOTA DE VENTA",
	models.TipoBoleta:      "BOLETA DE VENTA ELECTRÓNICA",
	models.TipoFactura:     "FACTURA ELECTRÓNICA",
	models.TipoNotaCredito: "NOTA DE CRÉDITO ELECTRÓNICA",
	models.TipoNotaDebito:  "NOTA DE DÉBITO ELECTRÓNICA",
}

var documentos = map[string]string{sunat.DocDNI: "DNI", sunat.DocRUC: "RUC", sunat.DocCE: "C.E."}

var metodos = map[string]string{
	models.PagoEfectivo: "Efectivo", models.PagoTarjeta: "Tarjeta", models.PagoYape: "Yape",
	models.PagoPlin: "Plin", models.PagoTransferencia: "Transferencia", models.PagoAdelantoReserva: "Adelanto",
}

func (d Documento) titulo() string {
	return titulos[d.Comprobante.Tipo]
}

// aviso marca en el papel un comprobante que SUNAT no aceptó.
func (d Documento) aviso() string {
	switch d.Comprobante.Estado {
	case models.ComprobanteRechazado:
		return "RECHAZADO POR SUNAT"
	case models.ComprobantePendiente, models.ComprobanteEnviando, models.ComprobanteError:
		return "PENDIENTE DE ENVÍO A SUNAT"
	}
	if d.Comprobante.Electronico() && d.Comprobante.Entorno == sunat.Beta {
		return "PRUEBA · SIN VALIDEZ TRIBUTARIA"
	}

	return ""
}

func (d Documento) empresa() (nombre string, lineas []string) {
	if d.Emisor == nil {
		return strings.ToUpper(d.Sucursal.Nombre), []string{d.Sucursal.Direccion}
	}
	e := d.Emisor
	nombre = e.RazonSocial
	if e.NombreComercial != nil && *e.NombreComercial != "" {
		lineas = append(lineas, *e.NombreComercial)
	}
	lineas = append(lineas, "RUC "+e.RUC, e.Direccion+" - "+e.Distrito+" - "+e.Provincia)
	if d.Sucursal.Direccion != "" && !strings.EqualFold(d.Sucursal.Direccion, e.Direccion) {
		lineas = append(lineas, "Local: "+d.Sucursal.Direccion)
	}
	if d.Sucursal.Telefono != nil && *d.Sucursal.Telefono != "" {
		lineas = append(lineas, "Tel. "+*d.Sucursal.Telefono)
	}

	return nombre, lineas
}

func (d Documento) cliente() [][2]string {
	c := d.Comprobante
	datos := [][2]string{{"Cliente", c.ClienteNombre}}
	if c.ClienteNumDoc != "00000000" {
		datos = append(datos, [2]string{documentos[c.ClienteTipoDoc], c.ClienteNumDoc})
	}
	if c.ClienteDireccion != nil && *c.ClienteDireccion != "" {
		datos = append(datos, [2]string{"Dirección", *c.ClienteDireccion})
	}
	datos = append(datos, [2]string{"Emisión", c.EmitidoEn.In(sunat.Lima).Format("02/01/2006 15:04")})
	if d.Pedido != nil && d.Pedido.Mesa != nil {
		datos = append(datos, [2]string{"Mesa", d.Pedido.Mesa.Numero})
	}
	if d.Pedido != nil && d.Pedido.Tipo == models.PedidoParaLlevar {
		datos = append(datos, [2]string{"Pedido", "Para llevar"})
	}
	if d.Pedido != nil && d.Pedido.Tipo == models.PedidoDelivery {
		datos = append(datos, [2]string{"Pedido", "Delivery"})
		if d.Pedido.Direccion != nil {
			datos = append(datos, [2]string{"Entregar en", *d.Pedido.Direccion})
		}
	}
	if d.Afectado != nil {
		datos = append(datos, [2]string{"Modifica", titulos[d.Afectado.Tipo] + " " + d.Afectado.Documento()})
		if c.MotivoCodigo != nil && c.MotivoDescripcion != nil {
			datos = append(datos, [2]string{"Motivo", *c.MotivoCodigo + " - " + *c.MotivoDescripcion})
		}
	}

	return datos
}

// totales son las líneas sobre el total: la base y el IGV en boletas y facturas.
func (d Documento) totales() [][2]string {
	c := d.Comprobante
	if !c.Electronico() {
		return nil
	}
	tasa := "18"
	if d.Emisor != nil {
		tasa = sinCeros(d.Emisor.TasaIGV.Round(2))
	}

	return [][2]string{
		{"Op. gravadas", soles(c.OpGravadas)},
		{"IGV " + tasa + "%", soles(c.IGV)},
	}
}

// qr es el código que SUNAT pide en boletas y facturas, con los datos para validarlas.
func (d Documento) qr() []byte {
	c := d.Comprobante
	if !c.Electronico() || c.Hash == nil || d.Emisor == nil {
		return nil
	}
	texto := strings.Join([]string{
		d.Emisor.RUC, c.Tipo, c.Serie, fmt.Sprint(c.Numero), c.IGV.Round(2).String(), c.Total.Round(2).String(),
		c.EmitidoEn.In(sunat.Lima).Format("2006-01-02"), c.ClienteTipoDoc, c.ClienteNumDoc, *c.Hash,
	}, "|") + "|"
	png, err := qrcode.Encode(texto, qrcode.Medium, 300)
	if err != nil {
		return nil
	}

	return png
}

// qrEncuesta es el código que lleva al cliente a la encuesta de su visita.
func (d Documento) qrEncuesta() []byte {
	if d.Encuesta == "" {
		return nil
	}
	png, err := qrcode.Encode(d.Encuesta, qrcode.Medium, 300)
	if err != nil {
		return nil
	}

	return png
}

// logo es la imagen de la empresa y su tipo para fpdf; nil si no tiene.
func (d Documento) logo() ([]byte, string) {
	if d.Emisor == nil || d.Emisor.Logo == nil {
		return nil, ""
	}
	img, tipo, err := LeerLogo(*d.Emisor.Logo)
	if err != nil {
		return nil, ""
	}

	return img, tipo
}

// LeerLogo separa una data URL de PNG o JPG en la imagen y su tipo para fpdf, y comprueba que fpdf la
// pueda dibujar (no acepta, por ejemplo, PNG entrelazados).
func LeerLogo(dataURL string) ([]byte, string, error) {
	cabecera, datos, ok := strings.Cut(dataURL, ";base64,")
	tipo := map[string]string{"data:image/png": "PNG", "data:image/jpeg": "JPG"}[cabecera]
	if !ok || tipo == "" {
		return nil, "", errors.New("el logo debe ser PNG o JPG")
	}
	img, err := base64.StdEncoding.DecodeString(datos)
	if err != nil {
		return nil, "", err
	}
	prueba := fpdf.New("P", "mm", "A4", "")
	prueba.RegisterImageOptionsReader("logo", fpdf.ImageOptions{ImageType: tipo}, bytes.NewReader(img))
	if err := prueba.Error(); err != nil {
		return nil, "", errors.New("no se puede usar esta imagen; guárdala de nuevo como PNG o JPG")
	}

	return img, tipo, nil
}

// ponerLogo dibuja el logo dentro de una caja de maxW × maxH sin deformarlo y devuelve su ancho y alto.
func ponerLogo(pdf *fpdf.Fpdf, img []byte, tipo string, x, y, maxW, maxH float64, centrado bool) (float64, float64) {
	opciones := fpdf.ImageOptions{ImageType: tipo}
	info := pdf.RegisterImageOptionsReader("logo", opciones, bytes.NewReader(img))
	if info == nil || info.Height() == 0 {
		return 0, 0
	}
	proporcion := info.Width() / info.Height()
	w, h := maxW, maxW/proporcion
	if h > maxH {
		h, w = maxH, maxH*proporcion
	}
	if centrado {
		x += (maxW - w) / 2
	}
	pdf.ImageOptions("logo", x, y, w, h, false, opciones, 0, "")

	return w, h
}

func (d Documento) pie() string {
	if d.Comprobante.Electronico() {
		return "Representación impresa de la " + strings.ToLower(d.titulo()) + ". Consulte su validez en www.sunat.gob.pe"
	}

	return "Este documento no es un comprobante de pago. Canjéelo por boleta o factura."
}

func soles(n numeric.Decimal) string {
	return n.Round(2).String()
}

var uno = numeric.FromInt(1)

// sinCeros muestra 2 en vez de 2.000 y 18 en vez de 18.00.
func sinCeros(n numeric.Decimal) string {
	s := n.String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}

	return s
}

func cantidad(n numeric.Decimal) string {
	return sinCeros(n.Round(3))
}

func (d Documento) leyenda() string {
	return sunat.Leyenda(d.Comprobante.Total)
}

// PDF arma el documento en el formato pedido (Ticket o A4).
func PDF(d Documento, formato string) ([]byte, error) {
	var pdf *fpdf.Fpdf
	if formato == A4 {
		pdf = a4(d)
	} else {
		// El ticket es tan largo como su contenido: se dibuja una vez para medirlo y otra en su tamaño.
		alto := ticket(d, 1000).GetY() + 6
		pdf = ticket(d, alto)
	}

	var salida bytes.Buffer
	if err := pdf.Output(&salida); err != nil {
		return nil, err
	}

	return salida.Bytes(), nil
}
