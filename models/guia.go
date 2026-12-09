package models

import (
	"encoding/json"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Estados de una guía de remisión. Un borrador aún no tiene número; pendiente ya lo tiene y espera
// ir a SUNAT (o volver a ir, si quedó en error); enviada tiene ticket y espera la constancia.
const (
	GuiaBorrador  = "borrador"
	GuiaPendiente = "pendiente"
	GuiaEnviando  = "enviando"
	GuiaEnviada   = "enviada"
	GuiaAceptada  = "aceptada"
	GuiaObservada = "observada"
	GuiaRechazada = "rechazada"
	GuiaError     = "error"
	GuiaAnulada   = "anulada"
)

// Catálogo 20: motivos de traslado que se emiten.
const (
	MotivoVenta          = "01"
	MotivoCompra         = "02"
	MotivoTrasladoPropio = "04"
	MotivoDevolucion     = "06"
	MotivoOtros          = "13"
)

var MotivosTraslado = map[string]string{
	MotivoVenta:          "Venta",
	MotivoCompra:         "Compra",
	MotivoTrasladoPropio: "Traslado entre establecimientos de la misma empresa",
	MotivoDevolucion:     "Devolución",
	MotivoOtros:          "Otros",
}

// Catálogo 18: modalidad de transporte.
const (
	TransportePublico = "01"
	TransportePrivado = "02"
)

// Catálogo 03 (UN/ECE rec 20): unidades de lo que se traslada; las del inventario se traducen.
var UnidadesGuia = []string{"KGM", "GRM", "LTR", "MLT", "NIU", "BX", "PK", "ZZ"}

var UnidadSunat = map[string]string{"kg": "KGM", "g": "GRM", "l": "LTR", "ml": "MLT", "und": "NIU"}

// Catálogo 61: documentos que pueden sustentar el traslado.
var DocsRelacionados = map[string]string{"01": "Factura", "03": "Boleta de venta", "09": "Guía de remisión remitente"}

type Guia struct {
	ID                  int64           `json:"id"`
	SucursalID          int64           `json:"sucursal_id"`
	UserID              int64           `json:"user_id"`
	Serie               *string         `json:"serie"`
	Numero              *int            `json:"numero"`
	Entorno             *string         `json:"entorno"`
	EmitidaEn           *time.Time      `json:"emitida_en"`
	TrasladoEn          date.Date       `json:"traslado_en"`
	Motivo              string          `json:"motivo"`
	MotivoDescripcion   *string         `json:"motivo_descripcion"`
	Modalidad           string          `json:"modalidad"`
	TransportistaRUC    *string         `json:"transportista_ruc" db:"transportista_ruc"`
	TransportistaNombre *string         `json:"transportista_nombre"`
	TransportistaMTC    *string         `json:"transportista_mtc" db:"transportista_mtc"`
	ConductorDoc        *string         `json:"conductor_doc"`
	ConductorNombres    *string         `json:"conductor_nombres"`
	ConductorApellidos  *string         `json:"conductor_apellidos"`
	ConductorLicencia   *string         `json:"conductor_licencia"`
	VehiculoPlaca       *string         `json:"vehiculo_placa"`
	PesoBruto           numeric.Decimal `json:"peso_bruto"`
	PesoUnidad          string          `json:"peso_unidad"`
	Bultos              *int            `json:"bultos"`
	PartidaUbigeo       string          `json:"partida_ubigeo"`
	PartidaDireccion    string          `json:"partida_direccion"`
	PartidaCodigo       *string         `json:"partida_codigo"`
	LlegadaUbigeo       string          `json:"llegada_ubigeo"`
	LlegadaDireccion    string          `json:"llegada_direccion"`
	LlegadaCodigo       *string         `json:"llegada_codigo"`
	DestinoSucursalID   *int64          `json:"destino_sucursal_id"`
	DestinatarioTipoDoc string          `json:"destinatario_tipo_doc"`
	DestinatarioNumDoc  string          `json:"destinatario_num_doc"`
	DestinatarioNombre  string          `json:"destinatario_nombre"`
	ProveedorID         *int64          `json:"proveedor_id"`
	CompraID            *int64          `json:"compra_id"`
	DocTipo             *string         `json:"doc_tipo"`
	DocNumero           *string         `json:"doc_numero"`
	DocRUC              *string         `json:"doc_ruc" db:"doc_ruc"`
	Observaciones       *string         `json:"observaciones"`
	MoverStock          bool            `json:"mover_stock"`
	Estado              string          `json:"estado"`
	Hash                *string         `json:"hash"`
	XML                 *string         `json:"-" db:"xml"`
	CDR                 *string         `json:"-" db:"cdr"`
	Ticket              *string         `json:"ticket"`
	SunatCodigo         *string         `json:"sunat_codigo"`
	SunatMensaje        *string         `json:"sunat_mensaje"`
	SunatNotas          *string         `json:"sunat_notas"`
	SunatQR             *string         `json:"sunat_qr" db:"sunat_qr"`
	EnviadaEn           *time.Time      `json:"enviada_en"`
	RecibidaEn          *time.Time      `json:"recibida_en"`
	RecibidaPorID       *int64          `json:"recibida_por_id"`
	AnuladaEn           *time.Time      `json:"anulada_en"`
	MotivoAnulacion     *string         `json:"motivo_anulacion"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`

	Items           []GuiaItem `json:"items,omitzero" model:"has_many"`
	Sucursal        *Sucursal  `json:"sucursal,omitzero" model:"belongs_to"`
	DestinoSucursal *Sucursal  `json:"destino_sucursal,omitzero" model:"belongs_to,foreign_key=destino_sucursal_id"`
	User            *User      `json:"user,omitzero" model:"belongs_to"`
	RecibidaPor     *User      `json:"recibida_por,omitzero" model:"belongs_to,foreign_key=recibida_por_id"`
}

func (Guia) TableName() string {
	return "guias"
}

// Documento es la serie y el número, como T001-25; vacío en un borrador.
func (g Guia) Documento() string {
	if g.Serie == nil || g.Numero == nil {
		return ""
	}

	return *g.Serie + "-" + strconv.Itoa(*g.Numero)
}

// MarshalJSON avisa si hay XML firmado y constancia de SUNAT para descargar, sin incluirlos.
func (g Guia) MarshalJSON() ([]byte, error) {
	type guia Guia
	return json.Marshal(struct {
		guia
		Documento string `json:"documento"`
		TieneXML  bool   `json:"tiene_xml"`
		TieneCDR  bool   `json:"tiene_cdr"`
	}{guia(g), g.Documento(), g.XML != nil, g.CDR != nil})
}

// Valida dice si SUNAT la tiene por buena (aceptada, aunque sea con observaciones).
func (g Guia) Valida() bool {
	return g.Estado == GuiaAceptada || g.Estado == GuiaObservada
}

// EntreLocales dice si traslada entre dos sucursales de la empresa, que pueden mover el stock.
func (g Guia) EntreLocales() bool {
	return g.Motivo == MotivoTrasladoPropio && g.DestinoSucursalID != nil
}

type GuiaItem struct {
	ID          int64           `json:"id"`
	GuiaID      int64           `json:"guia_id"`
	InsumoID    *int64          `json:"insumo_id"`
	Codigo      *string         `json:"codigo"`
	Descripcion string          `json:"descripcion"`
	Cantidad    numeric.Decimal `json:"cantidad"`
	Unidad      string          `json:"unidad"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (GuiaItem) TableName() string {
	return "guia_items"
}
