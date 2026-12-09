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

// guiaEjemplo traslada arroz y aceite del local de Miraflores al de San Isidro, en el camión de la empresa.
func guiaEjemplo() Guia {
	return Guia{
		Serie: "T001", Numero: 7, Emision: time.Date(2026, 12, 9, 15, 30, 0, 0, Lima),
		Empresa:      Empresa{RUC: "20000000001", RazonSocial: "EMPRESA DE PRUEBAS SAC"},
		Destinatario: Cliente{TipoDoc: DocRUC, NumDoc: "20000000001", Nombre: "EMPRESA DE PRUEBAS SAC"},
		Motivo:       "04", DescripcionMotivo: "Traslado entre establecimientos de la misma empresa",
		Modalidad:      TransportePrivado,
		InicioTraslado: time.Date(2026, 12, 10, 0, 0, 0, 0, Lima),
		PesoBruto:      numeric.MustParse("25.5"), UnidadPeso: "KGM", Bultos: 3,
		Partida: Punto{Ubigeo: "150122", Direccion: "Av. Larco 123", Establecimiento: "0000", RUC: "20000000001"},
		Llegada: Punto{Ubigeo: "150131", Direccion: "Av. Conquistadores 456", Establecimiento: "0001", RUC: "20000000001"},
		Conductor: &Conductor{TipoDoc: DocDNI, NumDoc: "12345678", Nombres: "JUAN", Apellidos: "PEREZ ROJAS",
			Licencia: "Q12345678"},
		Placa: "ABC123",
		Items: []ItemGuia{
			{Codigo: "I1", Descripcion: "Arroz extra & superior", Unidad: "KGM", Cantidad: numeric.MustParse("20")},
			{Codigo: "I2", Descripcion: "Aceite vegetal", Unidad: "LTR", Cantidad: numeric.MustParse("5.5")},
		},
		Relacionado:   &Relacionado{Tipo: "01", Numero: "F001-15", RUC: "20100066603"},
		Observaciones: "Entregar en almacén",
	}
}

type despacho struct {
	ID           string `xml:"ID"`
	Tipo         string `xml:"DespatchAdviceTypeCode"`
	Fecha        string `xml:"IssueDate"`
	Hora         string `xml:"IssueTime"`
	Nota         string `xml:"Note"`
	Relacionado  string `xml:"AdditionalDocumentReference>ID"`
	TipoRel      string `xml:"AdditionalDocumentReference>DocumentTypeCode"`
	EmisorRel    string `xml:"AdditionalDocumentReference>IssuerParty>PartyIdentification>ID"`
	Remitente    string `xml:"DespatchSupplierParty>Party>PartyIdentification>ID"`
	Destinatario struct {
		ID     string `xml:"Party>PartyIdentification>ID"`
		Nombre string `xml:"Party>PartyLegalEntity>RegistrationName"`
	} `xml:"DeliveryCustomerParty"`
	Envio struct {
		Motivo      string `xml:"HandlingCode"`
		Descripcion string `xml:"HandlingInstructions"`
		Peso        struct {
			Valor  string `xml:",chardata"`
			Unidad string `xml:"unitCode,attr"`
		} `xml:"GrossWeightMeasure"`
		Bultos    string `xml:"TotalTransportHandlingUnitQuantity"`
		Modalidad string `xml:"ShipmentStage>TransportModeCode"`
		Inicio    string `xml:"ShipmentStage>TransitPeriod>StartDate"`
		Carrier   struct {
			RUC    string `xml:"PartyIdentification>ID"`
			Nombre string `xml:"PartyLegalEntity>RegistrationName"`
			MTC    string `xml:"PartyLegalEntity>CompanyID"`
		} `xml:"ShipmentStage>CarrierParty"`
		Conductor struct {
			DNI       string `xml:"ID"`
			Nombres   string `xml:"FirstName"`
			Apellidos string `xml:"FamilyName"`
			Licencia  string `xml:"IdentityDocumentReference>ID"`
		} `xml:"ShipmentStage>DriverPerson"`
		Llegada struct {
			Ubigeo          string `xml:"ID"`
			Establecimiento string `xml:"AddressTypeCode"`
			Direccion       string `xml:"AddressLine>Line"`
		} `xml:"Delivery>DeliveryAddress"`
		Partida struct {
			Ubigeo    string `xml:"ID"`
			Direccion string `xml:"AddressLine>Line"`
		} `xml:"Delivery>Despatch>DespatchAddress"`
		Placa string `xml:"TransportHandlingUnit>TransportEquipment>ID"`
	} `xml:"Shipment"`
	Lineas []struct {
		ID       string `xml:"ID"`
		Cantidad struct {
			Valor  string `xml:",chardata"`
			Unidad string `xml:"unitCode,attr"`
		} `xml:"DeliveredQuantity"`
		Descripcion string `xml:"Item>Description"`
		Codigo      string `xml:"Item>SellersItemIdentification>ID"`
	} `xml:"DespatchLine"`
	Firma string `xml:"UBLExtensions>UBLExtension>ExtensionContent>Signature>SignatureValue"`
}

func leerGuia(t *testing.T, contenido []byte) despacho {
	t.Helper()
	var d despacho
	if err := xml.Unmarshal(contenido, &d); err != nil {
		t.Fatalf("XML mal formado: %v", err)
	}

	return d
}

func TestGuiaTransportePrivadoFirmada(t *testing.T) {
	cert, err := CertificadoDePrueba("20000000001", "EMPRESA DE PRUEBAS SAC")
	if err != nil {
		t.Fatal(err)
	}
	g := guiaEjemplo()
	if g.Nombre() != "20000000001-09-T001-7" {
		t.Fatalf("nombre %s", g.Nombre())
	}

	firmado, hash, err := Firmar(g.XML(), cert)
	if err != nil {
		t.Fatal(err)
	}
	d := leerGuia(t, firmado)

	if d.ID != "T001-7" || d.Tipo != "09" || d.Fecha != "2026-12-09" || d.Hora != "15:30:00" || d.Nota != "Entregar en almacén" {
		t.Errorf("cabecera: %+v", d)
	}
	if d.Relacionado != "F001-15" || d.TipoRel != "01" || d.EmisorRel != "20100066603" {
		t.Errorf("documento relacionado: %+v", d)
	}
	if d.Remitente != "20000000001" || d.Destinatario.ID != "20000000001" || d.Destinatario.Nombre != "EMPRESA DE PRUEBAS SAC" {
		t.Errorf("remitente y destinatario: %+v", d)
	}
	e := d.Envio
	if e.Motivo != "04" || e.Peso.Valor != "25.500" || e.Peso.Unidad != "KGM" || e.Bultos != "3" || e.Modalidad != "02" ||
		e.Inicio != "2026-12-10" {
		t.Errorf("envío: %+v", e)
	}
	if e.Conductor.DNI != "12345678" || e.Conductor.Nombres != "JUAN" || e.Conductor.Apellidos != "PEREZ ROJAS" ||
		e.Conductor.Licencia != "Q12345678" || e.Placa != "ABC123" || e.Carrier.RUC != "" {
		t.Errorf("conductor y vehículo: %+v", e)
	}
	if e.Partida.Ubigeo != "150122" || e.Partida.Direccion != "Av. Larco 123" || e.Llegada.Ubigeo != "150131" ||
		e.Llegada.Establecimiento != "0001" || e.Llegada.Direccion != "Av. Conquistadores 456" {
		t.Errorf("puntos de partida y llegada: %+v", e)
	}
	if len(d.Lineas) != 2 || d.Lineas[0].Cantidad.Valor != "20" || d.Lineas[0].Cantidad.Unidad != "KGM" ||
		d.Lineas[0].Descripcion != "Arroz extra & superior" || d.Lineas[0].Codigo != "I1" ||
		d.Lineas[1].ID != "2" || d.Lineas[1].Cantidad.Valor != "5.5" || d.Lineas[1].Cantidad.Unidad != "LTR" {
		t.Errorf("líneas: %+v", d.Lineas)
	}
	if d.Firma == "" {
		t.Fatal("la guía no lleva firma")
	}
	if !strings.Contains(string(firmado), `<cbc:AddressTypeCode listAgencyName="PE:SUNAT" listID="20000000001" `+
		`listName="Establecimientos anexos">0001</cbc:AddressTypeCode>`) {
		t.Error("los atributos van en el orden de C14N (alfabético)")
	}

	// UBL valida el orden de los elementos.
	texto := string(firmado)
	orden := []string{"<cbc:DespatchAdviceTypeCode", "<cbc:Note>", "<cac:AdditionalDocumentReference>", "<cac:Signature>",
		"<cac:DespatchSupplierParty>", "<cac:DeliveryCustomerParty>", "<cac:Shipment>", "<cbc:HandlingCode",
		"<cbc:GrossWeightMeasure", "<cac:ShipmentStage>", "<cac:DriverPerson>", "<cac:Delivery>", "<cac:DeliveryAddress>",
		"<cac:Despatch>", "<cac:TransportHandlingUnit>", "<cac:DespatchLine>"}
	for i := 1; i < len(orden); i++ {
		if strings.Index(texto, orden[i-1]) > strings.Index(texto, orden[i]) {
			t.Errorf("%s debe ir antes de %s", orden[i-1], orden[i])
		}
	}

	// La firma cubre el documento (enveloped) y verifica con el certificado.
	sinFirma := regexp.MustCompile(`<ds:Signature .*</ds:Signature>`).ReplaceAll(firmado, nil)
	digest := sha1.Sum(sinFirma[bytes.Index(sinFirma, []byte("<DespatchAdvice ")):])
	if base64.StdEncoding.EncodeToString(digest[:]) != hash {
		t.Fatal("el digest no coincide con el documento")
	}
	signedInfo := regexp.MustCompile(`<ds:SignedInfo>(.*)</ds:SignedInfo>`).FindSubmatch(firmado)[1]
	valor, _ := base64.StdEncoding.DecodeString(d.Firma)
	canonico := sha1.Sum([]byte(`<ds:SignedInfo ` + espacios(nsDespatchAdvice) + `>` + string(signedInfo) + `</ds:SignedInfo>`))
	if err := rsa.VerifyPKCS1v15(&cert.Clave.PublicKey, crypto.SHA1, canonico[:], valor); err != nil {
		t.Fatalf("la firma no verifica: %v", err)
	}
}

func TestGuiaTransportePublico(t *testing.T) {
	g := guiaEjemplo()
	g.Motivo, g.DescripcionMotivo = "06", "Devolución"
	g.Destinatario = Cliente{TipoDoc: DocRUC, NumDoc: "20100066603", Nombre: "PROVEEDOR SAC"}
	g.Modalidad, g.Conductor, g.Placa, g.Bultos, g.Relacionado = TransportePublico, nil, "", 0, nil
	g.Llegada = Punto{Ubigeo: "150101", Direccion: "Jr. Lampa 100"}
	g.Transportista = &Transportista{RUC: "20512345678", RazonSocial: "TRANSPORTES RAPIDOS SAC", MTC: "1500123CNG"}

	contenido := g.XML()
	d := leerGuia(t, contenido)
	e := d.Envio
	if e.Motivo != "06" || e.Modalidad != "01" || e.Carrier.RUC != "20512345678" ||
		e.Carrier.Nombre != "TRANSPORTES RAPIDOS SAC" || e.Carrier.MTC != "1500123CNG" {
		t.Errorf("transportista: %+v", e)
	}
	if d.Destinatario.ID != "20100066603" || e.Llegada.Ubigeo != "150101" {
		t.Errorf("destinatario y llegada: %+v", d)
	}
	for _, ausente := range []string{"<cac:DriverPerson>", "<cac:TransportHandlingUnit>", "TotalTransportHandlingUnitQuantity",
		"<cac:AdditionalDocumentReference>", `listID="20100066603"`} {
		if bytes.Contains(contenido, []byte(ausente)) {
			t.Errorf("el transporte público no lleva %s", ausente)
		}
	}
	if !bytes.Contains(contenido, []byte(`<cbc:Description>Arroz extra &amp; superior</cbc:Description>`)) {
		t.Error("el texto no se escapó como en C14N")
	}
}
