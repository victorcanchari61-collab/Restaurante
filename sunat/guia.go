package sunat

import (
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/numeric"
)

// GuiaRemitente es el tipo de la guía de remisión remitente (catálogo 01).
const GuiaRemitente = "09"

// Catálogo 18: modalidad de transporte.
const (
	TransportePublico = "01"
	TransportePrivado = "02"
)

const nsDespatchAdvice = "urn:oasis:names:specification:ubl:schema:xsd:DespatchAdvice-2"

// Punto es el lugar de partida o de llegada. Establecimiento es el código del anexo en SUNAT del
// RUC dueño del local (0000 su domicilio fiscal); va solo si el local es de una empresa.
type Punto struct {
	Ubigeo          string
	Direccion       string
	Establecimiento string
	RUC             string
}

// Transportista es la empresa que lleva los bienes en el transporte público.
type Transportista struct {
	RUC         string
	RazonSocial string
	MTC         string // registro en el MTC, opcional
}

// Conductor maneja el vehículo propio en el transporte privado.
type Conductor struct {
	TipoDoc   string
	NumDoc    string
	Nombres   string
	Apellidos string
	Licencia  string
}

type ItemGuia struct {
	Codigo      string
	Descripcion string
	Unidad      string // catálogo 03
	Cantidad    numeric.Decimal
}

// Relacionado es el documento que sustenta el traslado (catálogo 61) y el RUC de quien lo emitió.
type Relacionado struct {
	Tipo   string
	Numero string
	RUC    string
}

// Guia es la guía de remisión remitente (UBL 2.1 DespatchAdvice, versión 2022 de SUNAT).
type Guia struct {
	Serie             string
	Numero            int
	Emision           time.Time
	Observaciones     string
	Empresa           Empresa
	Destinatario      Cliente
	Motivo            string // catálogo 20
	DescripcionMotivo string
	Modalidad         string
	InicioTraslado    time.Time
	PesoBruto         numeric.Decimal
	UnidadPeso        string // KGM o TNE
	Bultos            int
	Partida           Punto
	Llegada           Punto
	Transportista     *Transportista
	Conductor         *Conductor
	Placa             string
	Items             []ItemGuia
	Relacionado       *Relacionado
}

// Documento es la serie y el número, como T001-15.
func (g Guia) Documento() string {
	return fmt.Sprintf("%s-%d", g.Serie, g.Numero)
}

// Nombre es el nombre del archivo que SUNAT espera: RUC-09-SERIE-NUMERO.
func (g Guia) Nombre() string {
	return fmt.Sprintf("%s-%s-%s", g.Empresa.RUC, GuiaRemitente, g.Documento())
}

var catalogo = func(n string) string { return "urn:pe:gob:sunat:cpe:see:gem:catalogos:catalogo" + n }

// documentoDe escribe el documento de identidad con su esquema (catálogo 06).
func (w *escritor) documentoDe(nombre, tipo, numero string) {
	w.el(nombre, numero, "schemeID", tipo, "schemeName", "Documento de Identidad", "schemeAgencyName", "PE:SUNAT",
		"schemeURI", catalogo("06"))
}

func (w *escritor) parte(contenedor, tipo, numero, nombre string) {
	w.abrir(contenedor)
	w.abrir("cac:Party")
	w.abrir("cac:PartyIdentification")
	w.documentoDe("cbc:ID", tipo, numero)
	w.cerrar("cac:PartyIdentification")
	w.abrir("cac:PartyLegalEntity")
	w.el("cbc:RegistrationName", nombre)
	w.cerrar("cac:PartyLegalEntity")
	w.cerrar("cac:Party")
	w.cerrar(contenedor)
}

func (w *escritor) punto(nombre string, p Punto) {
	w.abrir(nombre)
	w.el("cbc:ID", p.Ubigeo, "schemeAgencyName", "PE:INEI", "schemeName", "Ubigeos")
	if p.Establecimiento != "" {
		w.el("cbc:AddressTypeCode", p.Establecimiento, "listID", p.RUC, "listAgencyName", "PE:SUNAT",
			"listName", "Establecimientos anexos")
	}
	w.abrir("cac:AddressLine")
	w.el("cbc:Line", p.Direccion)
	w.cerrar("cac:AddressLine")
	w.cerrar(nombre)
}

// XML arma la guía sin firmar, lista para Firmar.
func (g Guia) XML() []byte {
	var w escritor
	w.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	w.WriteString("<DespatchAdvice " + espacios(nsDespatchAdvice) + ">")
	w.WriteString("<ext:UBLExtensions><ext:UBLExtension>" + huecoFirma + "</ext:UBLExtension></ext:UBLExtensions>")
	w.el("cbc:UBLVersionID", "2.1")
	w.el("cbc:CustomizationID", "2.0")
	w.el("cbc:ID", g.Documento())
	emision := g.Emision.In(Lima)
	w.el("cbc:IssueDate", emision.Format("2006-01-02"))
	w.el("cbc:IssueTime", emision.Format("15:04:05"))
	w.el("cbc:DespatchAdviceTypeCode", GuiaRemitente, "listAgencyName", "PE:SUNAT", "listName", "Tipo de Documento",
		"listURI", catalogo("01"))
	if g.Observaciones != "" {
		w.el("cbc:Note", g.Observaciones)
	}
	if r := g.Relacionado; r != nil {
		w.abrir("cac:AdditionalDocumentReference")
		w.el("cbc:ID", r.Numero)
		w.el("cbc:DocumentTypeCode", r.Tipo, "listAgencyName", "PE:SUNAT", "listName", "Documento relacionado al transporte",
			"listURI", catalogo("61"))
		w.abrir("cac:IssuerParty")
		w.abrir("cac:PartyIdentification")
		w.documentoDe("cbc:ID", DocRUC, r.RUC)
		w.cerrar("cac:PartyIdentification")
		w.cerrar("cac:IssuerParty")
		w.cerrar("cac:AdditionalDocumentReference")
	}

	w.firmante(g.Empresa)
	w.parte("cac:DespatchSupplierParty", DocRUC, g.Empresa.RUC, g.Empresa.RazonSocial)
	w.parte("cac:DeliveryCustomerParty", g.Destinatario.TipoDoc, g.Destinatario.NumDoc, g.Destinatario.Nombre)

	w.abrir("cac:Shipment")
	w.el("cbc:ID", "SUNAT_Envio")
	w.el("cbc:HandlingCode", g.Motivo, "listAgencyName", "PE:SUNAT", "listName", "Motivo de traslado",
		"listURI", catalogo("20"))
	if g.DescripcionMotivo != "" {
		w.el("cbc:HandlingInstructions", g.DescripcionMotivo)
	}
	w.el("cbc:GrossWeightMeasure", g.PesoBruto.Round(3).String(), "unitCode", g.UnidadPeso)
	if g.Bultos > 0 {
		w.el("cbc:TotalTransportHandlingUnitQuantity", strconv.Itoa(g.Bultos))
	}

	w.abrir("cac:ShipmentStage")
	w.el("cbc:TransportModeCode", g.Modalidad, "listName", "Modalidad de traslado", "listAgencyName", "PE:SUNAT",
		"listURI", catalogo("18"))
	w.abrir("cac:TransitPeriod")
	w.el("cbc:StartDate", g.InicioTraslado.Format("2006-01-02"))
	w.cerrar("cac:TransitPeriod")
	if t := g.Transportista; t != nil {
		w.abrir("cac:CarrierParty")
		w.abrir("cac:PartyIdentification")
		w.documentoDe("cbc:ID", DocRUC, t.RUC)
		w.cerrar("cac:PartyIdentification")
		w.abrir("cac:PartyLegalEntity")
		w.el("cbc:RegistrationName", t.RazonSocial)
		if t.MTC != "" {
			w.el("cbc:CompanyID", t.MTC)
		}
		w.cerrar("cac:PartyLegalEntity")
		w.cerrar("cac:CarrierParty")
	}
	if c := g.Conductor; c != nil {
		w.abrir("cac:DriverPerson")
		w.documentoDe("cbc:ID", c.TipoDoc, c.NumDoc)
		w.el("cbc:FirstName", c.Nombres)
		w.el("cbc:FamilyName", c.Apellidos)
		w.el("cbc:JobTitle", "Principal")
		w.abrir("cac:IdentityDocumentReference")
		w.el("cbc:ID", c.Licencia)
		w.cerrar("cac:IdentityDocumentReference")
		w.cerrar("cac:DriverPerson")
	}
	w.cerrar("cac:ShipmentStage")

	w.abrir("cac:Delivery")
	w.punto("cac:DeliveryAddress", g.Llegada)
	w.abrir("cac:Despatch")
	w.punto("cac:DespatchAddress", g.Partida)
	w.cerrar("cac:Despatch")
	w.cerrar("cac:Delivery")
	if g.Placa != "" {
		w.abrir("cac:TransportHandlingUnit")
		w.abrir("cac:TransportEquipment")
		w.el("cbc:ID", g.Placa)
		w.cerrar("cac:TransportEquipment")
		w.cerrar("cac:TransportHandlingUnit")
	}
	w.cerrar("cac:Shipment")

	for i, item := range g.Items {
		n := strconv.Itoa(i + 1)
		w.abrir("cac:DespatchLine")
		w.el("cbc:ID", n)
		w.el("cbc:DeliveredQuantity", cantidad(item.Cantidad), "unitCode", item.Unidad, "unitCodeListID", "UN/ECE rec 20",
			"unitCodeListAgencyName", "United Nations Economic Commission for Europe")
		w.abrir("cac:OrderLineReference")
		w.el("cbc:LineID", n)
		w.cerrar("cac:OrderLineReference")
		w.abrir("cac:Item")
		w.el("cbc:Description", item.Descripcion)
		if item.Codigo != "" {
			w.abrir("cac:SellersItemIdentification")
			w.el("cbc:ID", item.Codigo)
			w.cerrar("cac:SellersItemIdentification")
		}
		w.cerrar("cac:Item")
		w.cerrar("cac:DespatchLine")
	}

	w.WriteString("</DespatchAdvice>")

	return []byte(w.String())
}
