package sunat

import (
	"encoding/xml"
	"strings"
	"testing"

	"go.laravel.com/numeric"
)

func TestFacturaConDetraccion(t *testing.T) {
	c := facturaEjemplo()
	c.Detraccion = &Detraccion{
		Codigo: "037", Porcentaje: numeric.MustParse("12"), Monto: numeric.MustParse("120"), Cuenta: "00-099-025344",
	}
	doc := string(c.XML())

	var cualquiera any
	if err := xml.Unmarshal([]byte(doc), &cualquiera); err != nil {
		t.Fatalf("XML mal formado: %v", err)
	}

	partes := []string{
		`<cbc:InvoiceTypeCode listID="1001">01</cbc:InvoiceTypeCode>`,
		`<cbc:Note languageLocaleID="2006">Operación sujeta a detracción</cbc:Note>`,
		`</cac:AccountingCustomerParty><cac:PaymentMeans><cbc:ID>Detraccion</cbc:ID><cbc:PaymentMeansCode>001</cbc:PaymentMeansCode>` +
			`<cac:PayeeFinancialAccount><cbc:ID>00-099-025344</cbc:ID></cac:PayeeFinancialAccount></cac:PaymentMeans>`,
		`<cac:PaymentTerms><cbc:ID>Detraccion</cbc:ID><cbc:PaymentMeansID>037</cbc:PaymentMeansID>` +
			`<cbc:PaymentPercent>12.00</cbc:PaymentPercent><cbc:Amount currencyID="PEN">120.00</cbc:Amount></cac:PaymentTerms>` +
			`<cac:PaymentTerms><cbc:ID>FormaPago</cbc:ID>`,
	}
	for _, parte := range partes {
		if !strings.Contains(doc, parte) {
			t.Fatalf("falta %s", parte)
		}
	}
	// La leyenda de la detracción va después de la del monto en letras y antes de la moneda.
	if strings.Index(doc, `languageLocaleID="1000"`) > strings.Index(doc, `languageLocaleID="2006"`) ||
		strings.Index(doc, `languageLocaleID="2006"`) > strings.Index(doc, "cbc:DocumentCurrencyCode") {
		t.Fatal("la leyenda 2006 está fuera de orden")
	}
	if strings.Index(doc, "</cac:PaymentTerms><cac:TaxTotal>") < 0 {
		t.Fatal("la forma de pago debe ir justo antes de los impuestos")
	}

	cert, err := CertificadoDePrueba("20000000001", "EMPRESA DE PRUEBAS SAC")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := Firmar(c.XML(), cert); err != nil {
		t.Fatal(err)
	}

	sin := string(facturaEjemplo().XML())
	if !strings.Contains(sin, `listID="0101"`) || strings.Contains(sin, "<cac:PaymentMeans>") || strings.Contains(sin, `languageLocaleID="2006"`) {
		t.Fatal("una factura sin detracción es venta interna, sin cuenta ni leyenda")
	}
}
