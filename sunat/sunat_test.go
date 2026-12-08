package sunat

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"encoding/xml"
	"regexp"
	"strings"
	"testing"
	"time"

	"go.laravel.com/numeric"
)

func TestLetras(t *testing.T) {
	casos := map[string]string{
		"115.50":     "SON CIENTO QUINCE CON 50/100 SOLES",
		"100":        "SON CIEN CON 00/100 SOLES",
		"21000.05":   "SON VEINTIUN MIL CON 05/100 SOLES",
		"1001":       "SON MIL UNO CON 00/100 SOLES",
		"1234567.89": "SON UN MILLON DOSCIENTOS TREINTA Y CUATRO MIL QUINIENTOS SESENTA Y SIETE CON 89/100 SOLES",
		"0.40":       "SON CERO CON 40/100 SOLES",
	}
	for monto, esperado := range casos {
		if got := Leyenda(numeric.MustParse(monto)); got != esperado {
			t.Errorf("%s: %q, se esperaba %q", monto, got, esperado)
		}
	}
}

// ejemplo es una boleta de dos lomos (S/ 38.50 c/u, IGV 18 %) para la empresa de pruebas de SUNAT.
func ejemplo() Comprobante {
	l := Linea{
		Codigo: "P1", Descripcion: "Lomo saltado & papas <grandes>", Unidad: "NIU", Cantidad: numeric.FromInt(2),
		Afectacion: Gravado, PrecioUnitario: numeric.MustParse("38.50"), ValorUnitario: numeric.MustParse("32.6271186441"),
		ValorVenta: numeric.MustParse("65.25"), IGV: numeric.MustParse("11.75"), Total: numeric.MustParse("77.00"),
	}
	return Comprobante{
		Tipo: Boleta, Serie: "B001", Numero: int(time.Now().Unix() % 99999999), Emision: time.Now(), Moneda: "PEN",
		TasaIGV: numeric.FromInt(18),
		Empresa: Empresa{RUC: "20000000001", RazonSocial: "EMPRESA DE PRUEBAS SAC", NombreComercial: "RESTAURANTE",
			Direccion: "AV. LARCO 123", Ubigeo: "150122", Departamento: "LIMA", Provincia: "LIMA", Distrito: "MIRAFLORES"},
		Cliente:    Cliente{TipoDoc: DocDNI, NumDoc: "00000000", Nombre: "CLIENTES VARIOS"},
		Lineas:     []Linea{l},
		OpGravadas: l.ValorVenta, IGV: l.IGV, Total: l.Total,
	}
}

func TestFirmaVerificable(t *testing.T) {
	cert, err := CertificadoDePrueba("20000000001", "EMPRESA DE PRUEBAS SAC")
	if err != nil {
		t.Fatal(err)
	}
	firmado, hash, err := Firmar(ejemplo().XML(), cert)
	if err != nil {
		t.Fatal(err)
	}

	var cualquiera any
	if err := xml.Unmarshal(firmado, &cualquiera); err != nil {
		t.Fatalf("XML mal formado: %v", err)
	}

	// Sin la firma (transformación enveloped), el documento debe dar el mismo digest.
	firma := regexp.MustCompile(`<ds:Signature .*</ds:Signature>`)
	sinFirma := firma.ReplaceAll(firmado, nil)
	digest := sha1.Sum(sinFirma[bytes.Index(sinFirma, []byte("<Invoice ")):])
	if base64.StdEncoding.EncodeToString(digest[:]) != hash {
		t.Fatal("el digest no coincide con el documento")
	}

	signedInfo := regexp.MustCompile(`<ds:SignedInfo>(.*)</ds:SignedInfo>`).FindSubmatch(firmado)[1]
	valor := regexp.MustCompile(`<ds:SignatureValue>(.*)</ds:SignatureValue>`).FindSubmatch(firmado)[1]
	firmaRSA, _ := base64.StdEncoding.DecodeString(string(valor))
	canonico := sha1.Sum([]byte(`<ds:SignedInfo ` + raiz + `>` + string(signedInfo) + `</ds:SignedInfo>`))
	if err := rsa.VerifyPKCS1v15(&cert.Clave.PublicKey, crypto.SHA1, canonico[:], firmaRSA); err != nil {
		t.Fatalf("la firma no verifica: %v", err)
	}
	if !strings.Contains(string(firmado), "Lomo saltado &amp; papas &lt;grandes&gt;") || !strings.Contains(string(facturaEjemplo().XML()), "FormaPago") {
		t.Fatal("el texto no se escapó como en C14N")
	}

	leido, err := LeerCertificado([]byte(cert.PEM()), "")
	if err != nil || !leido.Cert.Equal(cert.Cert) {
		t.Fatalf("el PEM no se vuelve a leer: %v", err)
	}
}

func TestLeeFallosDeSunat(t *testing.T) {
	r := leerRespuesta(`<soap-env:Envelope xmlns:soap-env="http://schemas.xmlsoap.org/soap/envelope/"><soap-env:Body>` +
		`<soap-env:Fault><faultcode>soap-env:Client.2335</faultcode><faultstring>El documento electronico ingresado ha sido alterado</faultstring></soap-env:Fault>` +
		`</soap-env:Body></soap-env:Envelope>`)
	if r.Estado != Rechazado || r.Codigo != "2335" {
		t.Fatalf("%+v", r)
	}

	r = leerRespuesta(`<soap-env:Envelope xmlns:soap-env="http://schemas.xmlsoap.org/soap/envelope/"><soap-env:Body>` +
		`<soap-env:Fault><faultcode>soap-env:Client.0111</faultcode><faultstring>No tiene el perfil</faultstring></soap-env:Fault>` +
		`</soap-env:Body></soap-env:Envelope>`)
	if r.Estado != Error || r.Codigo != "0111" {
		t.Fatalf("%+v", r)
	}
}

func facturaEjemplo() Comprobante {
	c := ejemplo()
	c.Tipo, c.Serie = Factura, "F001"
	c.Cliente = Cliente{TipoDoc: DocRUC, NumDoc: "20100066603", Nombre: "CLIENTE DE PRUEBA SAC", Direccion: "AV. LIMA 456"}
	return c
}
