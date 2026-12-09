package sunat

import (
	"slices"
	"strings"

	"go.laravel.com/numeric"
)

const (
	nsInvoice    = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
	nsCreditNote = "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2"
	nsDebitNote  = "urn:oasis:names:specification:ubl:schema:xsd:DebitNote-2"
	nsCac        = "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
	nsCbc        = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
	nsDs         = "http://www.w3.org/2000/09/xmldsig#"
	nsExt        = "urn:oasis:names:specification:ubl:schema:xsd:CommonExtensionComponents-2"
)

// documentos son, por tipo, el elemento raíz, su espacio de nombres, el de cada línea, el de su cantidad
// y el de los totales.
var documentos = map[string]struct{ raiz, ns, linea, cantidad, totales string }{
	Factura:     {"Invoice", nsInvoice, "cac:InvoiceLine", "cbc:InvoicedQuantity", "cac:LegalMonetaryTotal"},
	Boleta:      {"Invoice", nsInvoice, "cac:InvoiceLine", "cbc:InvoicedQuantity", "cac:LegalMonetaryTotal"},
	NotaCredito: {"CreditNote", nsCreditNote, "cac:CreditNoteLine", "cbc:CreditedQuantity", "cac:LegalMonetaryTotal"},
	NotaDebito:  {"DebitNote", nsDebitNote, "cac:DebitNoteLine", "cbc:DebitedQuantity", "cac:RequestedMonetaryTotal"},
}

// espacios declara los espacios de nombres de la raíz en el orden de C14N: el de por defecto y luego por prefijo.
func espacios(ns string) string {
	return `xmlns="` + ns + `" xmlns:cac="` + nsCac + `" xmlns:cbc="` + nsCbc +
		`" xmlns:ds="` + nsDs + `" xmlns:ext="` + nsExt + `"`
}

// huecoFirma es donde va la firma; el digest se calcula con el hueco vacío (transformación enveloped).
const huecoFirma = "<ext:ExtensionContent></ext:ExtensionContent>"

// escritor arma XML canónico: elementos con apertura y cierre, y texto escapado como lo hace C14N.
type escritor struct{ strings.Builder }

// abrir escribe los atributos ordenados por nombre, como C14N: si no, SUNAT calcula otro digest.
func (w *escritor) abrir(nombre string, atributos ...string) {
	pares := make([][2]string, 0, len(atributos)/2)
	for i := 0; i+1 < len(atributos); i += 2 {
		pares = append(pares, [2]string{atributos[i], atributos[i+1]})
	}
	slices.SortFunc(pares, func(a, b [2]string) int { return strings.Compare(a[0], b[0]) })

	w.WriteString("<" + nombre)
	for _, p := range pares {
		w.WriteString(" " + p[0] + `="` + escaparAtributo(p[1]) + `"`)
	}
	w.WriteString(">")
}

func (w *escritor) cerrar(nombre string) {
	w.WriteString("</" + nombre + ">")
}

func (w *escritor) el(nombre, texto string, atributos ...string) {
	w.abrir(nombre, atributos...)
	w.WriteString(escaparTexto(texto))
	w.cerrar(nombre)
}

func (w *escritor) monto(nombre string, d numeric.Decimal, moneda string) {
	w.el(nombre, dos(d), "currencyID", moneda)
}

var textoC14N = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#xD;")
var atributoC14N = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;", "\t", "&#x9;", "\n", "&#xA;", "\r", "&#xD;")

func escaparTexto(s string) string    { return textoC14N.Replace(limpiar(s)) }
func escaparAtributo(s string) string { return atributoC14N.Replace(limpiar(s)) }

// limpiar quita los caracteres de control que XML no admite.
func limpiar(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
}

// dos formatea un importe con dos decimales.
func dos(d numeric.Decimal) string {
	return d.Round(2).String()
}

// precio formatea un precio unitario: hasta 10 decimales, sin ceros de sobra (mínimo 2).
func precio(d numeric.Decimal) string {
	s := d.Round(10).String()
	s = strings.TrimRight(s, "0")
	if i := strings.IndexByte(s, '.'); len(s)-i-1 < 2 {
		s += strings.Repeat("0", 2-(len(s)-i-1))
	}
	return s
}

func cantidad(d numeric.Decimal) string {
	s := d.Round(10).String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

var esquemas = map[string][3]string{
	Gravado:   {"1000", "IGV", "VAT"},
	Exonerado: {"9997", "EXO", "VAT"},
	Inafecto:  {"9998", "INA", "FRE"},
}

func (w *escritor) esquema(afectacion string) {
	e := esquemas[afectacion]
	w.abrir("cac:TaxScheme")
	w.el("cbc:ID", e[0])
	w.el("cbc:Name", e[1])
	w.el("cbc:TaxTypeCode", e[2])
	w.cerrar("cac:TaxScheme")
}

// XML arma el comprobante sin firmar, listo para Firmar.
func (c Comprobante) XML() []byte {
	moneda := c.Moneda
	doc := documentos[c.Tipo]
	var w escritor
	w.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	w.WriteString("<" + doc.raiz + " " + espacios(doc.ns) + ">")
	w.WriteString("<ext:UBLExtensions><ext:UBLExtension>" + huecoFirma + "</ext:UBLExtension></ext:UBLExtensions>")
	w.el("cbc:UBLVersionID", "2.1")
	w.el("cbc:CustomizationID", "2.0")
	w.el("cbc:ID", c.Documento())
	emision := c.Emision.In(Lima)
	w.el("cbc:IssueDate", emision.Format("2006-01-02"))
	w.el("cbc:IssueTime", emision.Format("15:04:05"))
	if c.Referencia == nil {
		w.el("cbc:InvoiceTypeCode", c.Tipo, "listID", c.TipoOperacion())
	}
	w.el("cbc:Note", Leyenda(c.Total), "languageLocaleID", "1000")
	if c.Detraccion != nil {
		w.el("cbc:Note", TextoLeyendaDetraccion, "languageLocaleID", LeyendaDetraccion)
	}
	w.el("cbc:DocumentCurrencyCode", moneda)
	if r := c.Referencia; r != nil {
		w.abrir("cac:DiscrepancyResponse")
		w.el("cbc:ReferenceID", r.Documento)
		w.el("cbc:ResponseCode", r.Motivo)
		w.el("cbc:Description", r.Descripcion)
		w.cerrar("cac:DiscrepancyResponse")
		w.abrir("cac:BillingReference")
		w.abrir("cac:InvoiceDocumentReference")
		w.el("cbc:ID", r.Documento)
		w.el("cbc:DocumentTypeCode", r.Tipo)
		w.cerrar("cac:InvoiceDocumentReference")
		w.cerrar("cac:BillingReference")
	}

	w.firmante(c.Empresa)

	e := c.Empresa
	w.abrir("cac:AccountingSupplierParty")
	w.abrir("cac:Party")
	w.abrir("cac:PartyIdentification")
	w.el("cbc:ID", e.RUC, "schemeID", DocRUC)
	w.cerrar("cac:PartyIdentification")
	if e.NombreComercial != "" {
		w.abrir("cac:PartyName")
		w.el("cbc:Name", e.NombreComercial)
		w.cerrar("cac:PartyName")
	}
	w.abrir("cac:PartyLegalEntity")
	w.el("cbc:RegistrationName", e.RazonSocial)
	w.abrir("cac:RegistrationAddress")
	w.el("cbc:ID", e.Ubigeo)
	w.el("cbc:AddressTypeCode", "0000")
	w.el("cbc:CityName", e.Provincia)
	w.el("cbc:CountrySubentity", e.Departamento)
	w.el("cbc:District", e.Distrito)
	w.abrir("cac:AddressLine")
	w.el("cbc:Line", e.Direccion)
	w.cerrar("cac:AddressLine")
	w.abrir("cac:Country")
	w.el("cbc:IdentificationCode", "PE")
	w.cerrar("cac:Country")
	w.cerrar("cac:RegistrationAddress")
	w.cerrar("cac:PartyLegalEntity")
	w.cerrar("cac:Party")
	w.cerrar("cac:AccountingSupplierParty")

	cl := c.Cliente
	w.abrir("cac:AccountingCustomerParty")
	w.abrir("cac:Party")
	w.abrir("cac:PartyIdentification")
	w.el("cbc:ID", cl.NumDoc, "schemeID", cl.TipoDoc)
	w.cerrar("cac:PartyIdentification")
	w.abrir("cac:PartyLegalEntity")
	w.el("cbc:RegistrationName", cl.Nombre)
	if cl.Direccion != "" {
		w.abrir("cac:RegistrationAddress")
		w.abrir("cac:AddressLine")
		w.el("cbc:Line", cl.Direccion)
		w.cerrar("cac:AddressLine")
		w.cerrar("cac:RegistrationAddress")
	}
	w.cerrar("cac:PartyLegalEntity")
	w.cerrar("cac:Party")
	w.cerrar("cac:AccountingCustomerParty")

	if d := c.Detraccion; d != nil {
		w.detraccion(*d)
	}
	if c.Tipo == Factura {
		w.abrir("cac:PaymentTerms")
		w.el("cbc:ID", "FormaPago")
		w.el("cbc:PaymentMeansID", "Contado")
		w.cerrar("cac:PaymentTerms")
	}

	w.abrir("cac:TaxTotal")
	w.monto("cbc:TaxAmount", c.IGV, moneda)
	for _, op := range []struct {
		afectacion string
		base, igv  numeric.Decimal
	}{
		{Gravado, c.OpGravadas, c.IGV},
		{Exonerado, c.OpExoneradas, numeric.Decimal{}},
		{Inafecto, c.OpInafectas, numeric.Decimal{}},
	} {
		if op.base.Sign() <= 0 {
			continue
		}
		w.abrir("cac:TaxSubtotal")
		w.monto("cbc:TaxableAmount", op.base, moneda)
		w.monto("cbc:TaxAmount", op.igv, moneda)
		w.abrir("cac:TaxCategory")
		w.esquema(op.afectacion)
		w.cerrar("cac:TaxCategory")
		w.cerrar("cac:TaxSubtotal")
	}
	w.cerrar("cac:TaxTotal")

	w.abrir(doc.totales)
	w.monto("cbc:LineExtensionAmount", c.OpGravadas.Add(c.OpExoneradas).Add(c.OpInafectas), moneda)
	w.monto("cbc:TaxInclusiveAmount", c.Total, moneda)
	w.monto("cbc:PayableAmount", c.Total, moneda)
	w.cerrar(doc.totales)

	for i, l := range c.Lineas {
		w.abrir(doc.linea)
		w.el("cbc:ID", numeric.FromInt(int64(i+1)).String())
		w.el(doc.cantidad, cantidad(l.Cantidad), "unitCode", l.Unidad)
		w.monto("cbc:LineExtensionAmount", l.ValorVenta, moneda)
		w.abrir("cac:PricingReference")
		w.abrir("cac:AlternativeConditionPrice")
		w.el("cbc:PriceAmount", precio(l.PrecioUnitario), "currencyID", moneda)
		w.el("cbc:PriceTypeCode", "01")
		w.cerrar("cac:AlternativeConditionPrice")
		w.cerrar("cac:PricingReference")
		w.abrir("cac:TaxTotal")
		w.monto("cbc:TaxAmount", l.IGV, moneda)
		w.abrir("cac:TaxSubtotal")
		w.monto("cbc:TaxableAmount", l.ValorVenta, moneda)
		w.monto("cbc:TaxAmount", l.IGV, moneda)
		w.abrir("cac:TaxCategory")
		tasa := numeric.Decimal{}
		if l.Afectacion == Gravado {
			tasa = c.TasaIGV
		}
		w.el("cbc:Percent", cantidad(tasa))
		w.el("cbc:TaxExemptionReasonCode", l.Afectacion)
		w.esquema(l.Afectacion)
		w.cerrar("cac:TaxCategory")
		w.cerrar("cac:TaxSubtotal")
		w.cerrar("cac:TaxTotal")
		w.abrir("cac:Item")
		w.el("cbc:Description", l.Descripcion)
		if l.Codigo != "" {
			w.abrir("cac:SellersItemIdentification")
			w.el("cbc:ID", l.Codigo)
			w.cerrar("cac:SellersItemIdentification")
		}
		w.cerrar("cac:Item")
		w.abrir("cac:Price")
		w.el("cbc:PriceAmount", precio(l.ValorUnitario), "currencyID", moneda)
		w.cerrar("cac:Price")
		w.cerrar(doc.linea)
	}

	w.WriteString("</" + doc.raiz + ">")

	return []byte(w.String())
}

// firmante dice quién firma el documento y dónde está la firma (la de UBLExtensions).
func (w *escritor) firmante(e Empresa) {
	w.abrir("cac:Signature")
	w.el("cbc:ID", "SignSUNAT")
	w.abrir("cac:SignatoryParty")
	w.abrir("cac:PartyIdentification")
	w.el("cbc:ID", e.RUC)
	w.cerrar("cac:PartyIdentification")
	w.abrir("cac:PartyName")
	w.el("cbc:Name", e.RazonSocial)
	w.cerrar("cac:PartyName")
	w.cerrar("cac:SignatoryParty")
	w.abrir("cac:DigitalSignatureAttachment")
	w.abrir("cac:ExternalReference")
	w.el("cbc:URI", "#SignSUNAT")
	w.cerrar("cac:ExternalReference")
	w.cerrar("cac:DigitalSignatureAttachment")
	w.cerrar("cac:Signature")
}

// detraccion va antes de la forma de pago: la cuenta del Banco de la Nación donde se deposita y el
// código, porcentaje y monto de la detracción (siempre en soles).
func (w *escritor) detraccion(d Detraccion) {
	w.abrir("cac:PaymentMeans")
	w.el("cbc:ID", "Detraccion")
	w.el("cbc:PaymentMeansCode", DepositoEnCuenta)
	w.abrir("cac:PayeeFinancialAccount")
	w.el("cbc:ID", d.Cuenta)
	w.cerrar("cac:PayeeFinancialAccount")
	w.cerrar("cac:PaymentMeans")

	w.abrir("cac:PaymentTerms")
	w.el("cbc:ID", "Detraccion")
	w.el("cbc:PaymentMeansID", d.Codigo)
	w.el("cbc:PaymentPercent", dos(d.Porcentaje))
	w.monto("cbc:Amount", d.Monto, "PEN")
	w.cerrar("cac:PaymentTerms")
}
