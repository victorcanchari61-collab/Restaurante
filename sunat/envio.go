package sunat

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/xml"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/httpclient"
)

// cliente habla con SUNAT en HTTP/1.1, sin comprimir y con una conexión nueva por envío: su servidor
// responde 401 a los pedidos HTTP/2, a quien pide la respuesta en gzip y al segundo envío por la misma conexión.
var cliente = func() *httpclient.Client {
	transporte := http.DefaultTransport.(*http.Transport).Clone()
	transporte.ForceAttemptHTTP2 = false
	transporte.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	transporte.DisableCompression = true
	transporte.DisableKeepAlives = true

	return httpclient.Transport(transporte).Timeout(30 * time.Second)
}()

var Servicios = map[string]string{
	Beta:       "https://e-beta.sunat.gob.pe/ol-ti-itcpfegem-beta/billService",
	Produccion: "https://e-factura.sunat.gob.pe/ol-ti-itcpfegem/billService",
}

// Estados de un comprobante según la respuesta de SUNAT.
const (
	Aceptado  = "aceptado"
	Observado = "observado"
	Rechazado = "rechazado"
	Error     = "error"
)

// Credenciales SOL: el usuario va unido al RUC (20000000001MODDATOS).
type Credenciales struct {
	RUC     string
	Usuario string
	Clave   string
}

// Respuesta es lo que SUNAT dijo del comprobante. Un Error (de conexión o del servicio) se puede reintentar;
// un Rechazado no: hay que emitir otro comprobante.
type Respuesta struct {
	Estado  string
	Codigo  string
	Mensaje string
	Notas   []string
	CDR     []byte // el zip de la constancia de recepción
	// Ticket es, en las guías de remisión, con el que se consulta si SUNAT ya respondió.
	Ticket string
	// QR es, en las guías de remisión, el enlace de consulta que SUNAT pone en la constancia.
	QR string
}

// Enviar manda el XML firmado al servicio sendBill del entorno y lee la constancia (CDR).
func Enviar(ctx context.Context, entorno string, cred Credenciales, nombre string, firmado []byte) Respuesta {
	zipeado, err := zipear(nombre, firmado)
	if err != nil {
		return Respuesta{Estado: Error, Mensaje: err.Error()}
	}

	sobre := `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:ser="http://service.sunat.gob.pe" ` +
		`xmlns:wsse="http://docs.oasis-open.org/wss/2004/01/oasis-200401-wss-wssecurity-secext-1.0.xsd">` +
		`<soapenv:Header><wsse:Security><wsse:UsernameToken>` +
		`<wsse:Username>` + escaparTexto(cred.RUC+cred.Usuario) + `</wsse:Username>` +
		`<wsse:Password>` + escaparTexto(cred.Clave) + `</wsse:Password>` +
		`</wsse:UsernameToken></wsse:Security></soapenv:Header>` +
		`<soapenv:Body><ser:sendBill><fileName>` + nombre + `.zip</fileName>` +
		`<contentFile>` + base64.StdEncoding.EncodeToString(zipeado) + `</contentFile>` +
		`</ser:sendBill></soapenv:Body></soapenv:Envelope>`

	// SUNAT responde 401 (sin sobre SOAP) cuando le llegan envíos muy seguidos: se espera y se vuelve a intentar.
	var res *httpclient.Response
	for intento, espera := range []time.Duration{0, 2 * time.Second, 5 * time.Second} {
		if intento > 0 {
			select {
			case <-ctx.Done():
				return Respuesta{Estado: Error, Mensaje: ctx.Err().Error()}
			case <-time.After(espera):
			}
		}
		res, err = cliente.Body([]byte(sobre), "text/xml; charset=utf-8").
			Header("SOAPAction", "urn:sendBill").
			Post(ctx, Servicios[entorno])
		if err != nil || res.Status != http.StatusUnauthorized {
			break
		}
	}
	if err != nil {
		return Respuesta{Estado: Error, Mensaje: "No se pudo conectar con SUNAT: " + err.Error()}
	}
	if res.Status == http.StatusUnauthorized {
		return Respuesta{Estado: Error, Codigo: "401", Mensaje: "SUNAT no aceptó la conexión (401). Inténtalo en unos segundos."}
	}

	return leerRespuesta(res.Text())
}

// zipear mete el XML firmado en el zip que SUNAT recibe, con el mismo nombre.
func zipear(nombre string, firmado []byte) ([]byte, error) {
	var zipeado bytes.Buffer
	z := zip.NewWriter(&zipeado)
	f, err := z.Create(nombre + ".xml")
	if err == nil {
		_, err = f.Write(firmado)
	}
	if err == nil {
		err = z.Close()
	}

	return zipeado.Bytes(), err
}

var digitos = regexp.MustCompile(`\d{3,4}`)

func leerRespuesta(cuerpo string) Respuesta {
	var sobre struct {
		Body struct {
			Respuesta string `xml:"sendBillResponse>applicationResponse"`
			Fallo     struct {
				Codigo  string `xml:"faultcode"`
				Mensaje string `xml:"faultstring"`
			} `xml:"Fault"`
		} `xml:"Body"`
	}
	if err := xml.Unmarshal([]byte(cuerpo), &sobre); err != nil {
		return Respuesta{Estado: Error, Mensaje: "SUNAT respondió algo que no se entiende: " + recortar(cuerpo, 200)}
	}

	if fallo := sobre.Body.Fallo; fallo.Codigo != "" || fallo.Mensaje != "" {
		codigo := digitos.FindString(fallo.Codigo)
		if codigo == "" {
			codigo = digitos.FindString(fallo.Mensaje)
		}
		return Respuesta{Estado: estadoDeFallo(codigo), Codigo: codigo, Mensaje: strings.TrimSpace(fallo.Mensaje)}
	}

	zipeado, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sobre.Body.Respuesta))
	if err != nil || len(zipeado) == 0 {
		return Respuesta{Estado: Error, Mensaje: "SUNAT no devolvió la constancia de recepción."}
	}

	return leerCDR(zipeado)
}

func leerCDR(zipeado []byte) Respuesta {
	z, err := zip.NewReader(bytes.NewReader(zipeado), int64(len(zipeado)))
	if err != nil {
		return Respuesta{Estado: Error, Mensaje: "La constancia de SUNAT no se pudo abrir."}
	}

	for _, f := range z.File {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".xml") {
			continue
		}
		archivo, err := f.Open()
		if err != nil {
			continue
		}
		contenido, _ := io.ReadAll(archivo)
		archivo.Close()

		var cdr struct {
			Notas   []string `xml:"Note"`
			Codigo  string   `xml:"DocumentResponse>Response>ResponseCode"`
			Mensaje string   `xml:"DocumentResponse>Response>Description"`
			QR      string   `xml:"DocumentResponse>DocumentReference>DocumentDescription"`
		}
		if xml.Unmarshal(contenido, &cdr) != nil || cdr.Codigo == "" {
			continue
		}

		r := Respuesta{Codigo: cdr.Codigo, Mensaje: cdr.Mensaje, Notas: cdr.Notas, CDR: zipeado}
		if strings.HasPrefix(cdr.QR, "http") {
			r.QR = strings.TrimSpace(cdr.QR)
		}
		n, _ := strconv.Atoi(cdr.Codigo)
		switch {
		case n >= 2000 && n <= 3999:
			r.Estado = Rechazado
		case n == 0 && len(cdr.Notas) == 0:
			r.Estado = Aceptado
		default:
			r.Estado = Observado
		}
		return r
	}

	return Respuesta{Estado: Error, Mensaje: "La constancia de SUNAT no trae una respuesta."}
}

// estadoDeFallo: de 2000 a 3999 SUNAT rechazó el comprobante; lo demás (0100-1999) es un error que se reintenta.
func estadoDeFallo(codigo string) string {
	if n, err := strconv.Atoi(codigo); err == nil && n >= 2000 && n <= 3999 {
		return Rechazado
	}
	return Error
}

func recortar(s string, n int) string {
	if len(s) > n {
		return s[:n] + "…"
	}
	return s
}
