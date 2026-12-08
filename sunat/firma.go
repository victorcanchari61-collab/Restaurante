package sunat

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/pkcs12"
)

// Certificado es la clave privada y el certificado digital con que se firma.
type Certificado struct {
	Clave *rsa.PrivateKey
	Cert  *x509.Certificate
}

// LeerCertificado acepta un .pem (clave privada y certificado, sin contraseña) o un .pfx/.p12 con su contraseña.
func LeerCertificado(contenido []byte, clave string) (Certificado, error) {
	if len(contenido) == 0 || len(contenido) > 512*1024 {
		return Certificado{}, errors.New("El certificado está vacío o pesa más de 512 KB.")
	}

	var bloques []*pem.Block
	if bytes.Contains(contenido, []byte("-----BEGIN")) {
		for resto := contenido; ; {
			var b *pem.Block
			if b, resto = pem.Decode(resto); b == nil {
				break
			}
			bloques = append(bloques, b)
		}
	} else {
		var err error
		if bloques, err = pkcs12.ToPEM(contenido, clave); err != nil {
			return Certificado{}, errors.New("No se pudo abrir el .pfx/.p12: revisa la contraseña. Si es correcta, " +
				"conviértelo a .pem con \"openssl pkcs12 -in certificado.pfx -out certificado.pem -nodes\" y sube el .pem.")
		}
	}

	var c Certificado
	var certs []*x509.Certificate
	for _, b := range bloques {
		switch {
		case strings.Contains(b.Type, "PRIVATE KEY"):
			if k, err := x509.ParsePKCS1PrivateKey(b.Bytes); err == nil {
				c.Clave = k
			} else if k, err := x509.ParsePKCS8PrivateKey(b.Bytes); err == nil {
				if rsaKey, ok := k.(*rsa.PrivateKey); ok {
					c.Clave = rsaKey
				}
			}
		case b.Type == "CERTIFICATE":
			if cert, err := x509.ParseCertificate(b.Bytes); err == nil {
				certs = append(certs, cert)
			}
		}
	}
	if c.Clave == nil {
		return c, errors.New("El archivo no trae una clave privada RSA legible. El .pem debe ir sin contraseña.")
	}

	// La cadena puede traer certificados intermedios: se usa el de la clave privada.
	i := slices.IndexFunc(certs, func(cert *x509.Certificate) bool {
		pub, ok := cert.PublicKey.(*rsa.PublicKey)
		return ok && pub.Equal(&c.Clave.PublicKey)
	})
	if i < 0 {
		return c, errors.New("Falta el certificado que corresponde a la clave privada.")
	}
	c.Cert = certs[i]
	if c.Cert.NotAfter.Before(time.Now()) {
		return c, fmt.Errorf("El certificado venció el %s.", c.Cert.NotAfter.Format("02/01/2006"))
	}

	return c, nil
}

// CertificadoDePrueba crea un certificado autofirmado: el entorno beta de SUNAT no revisa quién lo emitió.
func CertificadoDePrueba(ruc, nombre string) (Certificado, error) {
	clave, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return Certificado{}, err
	}

	plantilla := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: nombre + " (PRUEBA)", Organization: []string{nombre}, SerialNumber: ruc, Country: []string{"PE"}},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().AddDate(1, 0, 0),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageContentCommitment,
	}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		return Certificado{}, err
	}
	cert, err := x509.ParseCertificate(der)

	return Certificado{Clave: clave, Cert: cert}, err
}

// PEM es la clave y el certificado en texto, para guardarlos (cifrados) y volver a leerlos con LeerCertificado.
func (c Certificado) PEM() string {
	clave, _ := x509.MarshalPKCS8PrivateKey(c.Clave)

	return string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: clave})) +
		string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: c.Cert.Raw}))
}

// Titular es a nombre de quién está el certificado.
func (c Certificado) Titular() string {
	if len(c.Cert.Subject.Organization) > 0 {
		return c.Cert.Subject.Organization[0]
	}
	return c.Cert.Subject.CommonName
}

var patronRUC = regexp.MustCompile(`(?:^|\D)((?:10|15|16|17|20)\d{9})(?:\D|$)`)

// RUCs son los RUC que aparecen en el sujeto del certificado (cada emisor los pone en un campo distinto).
func (c Certificado) RUCs() []string {
	var rucs []string
	for _, m := range patronRUC.FindAllStringSubmatch(c.Cert.Subject.String(), -1) {
		if !slices.Contains(rucs, m[1]) {
			rucs = append(rucs, m[1])
		}
	}
	return rucs
}

// Firmar mete la firma XMLDSig (RSA-SHA1, como pide SUNAT) en el hueco de UBLExtensions.
// Devuelve el XML firmado y el hash (DigestValue) que se imprime en el comprobante.
func Firmar(documento []byte, c Certificado) ([]byte, string, error) {
	hueco := bytes.Index(documento, []byte(huecoFirma))
	if hueco < 0 {
		return nil, "", errors.New("el XML no tiene dónde poner la firma")
	}

	// C14N quita la declaración XML; el resto del documento ya está en forma canónica.
	// SignedInfo hereda los espacios de nombres de la raíz (Invoice, CreditNote o DebitNote).
	_, cuerpo, ok := bytes.Cut(documento, []byte("?>\n"))
	raiz, _, cerrada := bytes.Cut(cuerpo, []byte(">"))
	_, atributos, conEspacios := bytes.Cut(raiz, []byte(" "))
	if !ok || !cerrada || !conEspacios {
		return nil, "", errors.New("el XML no empieza como se espera")
	}
	inicio := len(documento) - len(cuerpo)
	digest := sha1.Sum(documento[inicio:])
	hash := base64.StdEncoding.EncodeToString(digest[:])

	signedInfo := `<ds:CanonicalizationMethod Algorithm="http://www.w3.org/TR/2001/REC-xml-c14n-20010315"></ds:CanonicalizationMethod>` +
		`<ds:SignatureMethod Algorithm="http://www.w3.org/2000/09/xmldsig#rsa-sha1"></ds:SignatureMethod>` +
		`<ds:Reference URI=""><ds:Transforms><ds:Transform Algorithm="http://www.w3.org/2000/09/xmldsig#enveloped-signature"></ds:Transform></ds:Transforms>` +
		`<ds:DigestMethod Algorithm="http://www.w3.org/2000/09/xmldsig#sha1"></ds:DigestMethod>` +
		`<ds:DigestValue>` + hash + `</ds:DigestValue></ds:Reference>`

	// En C14N inclusivo, SignedInfo lleva todos los espacios de nombres que hereda de la raíz.
	canonico := sha1.Sum([]byte(`<ds:SignedInfo ` + string(atributos) + `>` + signedInfo + `</ds:SignedInfo>`))
	valor, err := rsa.SignPKCS1v15(rand.Reader, c.Clave, crypto.SHA1, canonico[:])
	if err != nil {
		return nil, "", err
	}

	firma := `<ds:Signature Id="SignSUNAT"><ds:SignedInfo>` + signedInfo + `</ds:SignedInfo>` +
		`<ds:SignatureValue>` + base64.StdEncoding.EncodeToString(valor) + `</ds:SignatureValue>` +
		`<ds:KeyInfo><ds:X509Data><ds:X509Certificate>` + base64.StdEncoding.EncodeToString(c.Cert.Raw) +
		`</ds:X509Certificate></ds:X509Data></ds:KeyInfo></ds:Signature>`

	abre := hueco + len("<ext:ExtensionContent>")
	firmado := make([]byte, 0, len(documento)+len(firma))
	firmado = append(firmado, documento[:abre]...)
	firmado = append(firmado, firma...)
	firmado = append(firmado, documento[abre:]...)

	return firmado, hash, nil
}
