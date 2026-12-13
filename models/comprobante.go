package models

import (
	"encoding/json"
	"strconv"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/numeric"
)

// Tipos de comprobante: los de SUNAT (catálogo 01) y la nota de venta, que es interna.
const (
	TipoFactura     = "01"
	TipoBoleta      = "03"
	TipoNotaCredito = "07"
	TipoNotaDebito  = "08"
	TipoNotaVenta   = "NV"
	TipoGuia        = "09"

	ComprobantePendiente = "pendiente"
	ComprobanteEnviando  = "enviando"
	ComprobanteAceptado  = "aceptado"
	ComprobanteObservado = "observado"
	ComprobanteRechazado = "rechazado"
	ComprobanteError     = "error"
	ComprobanteEmitido   = "emitido"

	EntornoInterno = "interno"
)

// Emisor es la empresa que emite boletas y facturas electrónicas.
type Emisor struct {
	ID                 int64                    `json:"id"`
	RUC                string                   `json:"ruc" db:"ruc"`
	RazonSocial        string                   `json:"razon_social"`
	NombreComercial    *string                  `json:"nombre_comercial"`
	Direccion          string                   `json:"direccion"`
	Ubigeo             string                   `json:"ubigeo"`
	Departamento       string                   `json:"departamento"`
	Provincia          string                   `json:"provincia"`
	Distrito           string                   `json:"distrito"`
	TasaIGV            numeric.Decimal          `json:"tasa_igv" db:"tasa_igv"`
	CuentaDetracciones *string                  `json:"cuenta_detracciones"`
	AgenteRetencion    bool                     `json:"agente_retencion"`
	RetencionTasa      numeric.Decimal          `json:"retencion_tasa" db:",default"`
	RetencionMinimo    numeric.Decimal          `json:"retencion_minimo" db:",default"`
	Entorno            string                   `json:"entorno"`
	UsuarioSOL         *string                  `json:"usuario_sol" db:"usuario_sol"`
	ClaveSOL           *crypt.Encrypted[string] `json:"-" db:"clave_sol"`
	// Las guías de remisión van por la API REST de SUNAT, con las credenciales de una aplicación de SOL.
	GreClientID        *string                  `json:"gre_client_id" db:"gre_client_id"`
	GreClientSecret    *crypt.Encrypted[string] `json:"-" db:"gre_client_secret"`
	Certificado        *crypt.Encrypted[string] `json:"-"`
	CertificadoTitular *string                  `json:"certificado_titular"`
	CertificadoVence   *time.Time               `json:"certificado_vence"`
	// Logo es una data URL (PNG o JPG) para la representación impresa; la pantalla la pide aparte.
	Logo      *string   `json:"-"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (Emisor) TableName() string {
	return "emisores"
}

// Listo dice si ya puede emitir boletas y facturas: tiene clave SOL y certificado.
func (e Emisor) Listo() bool {
	return e.UsuarioSOL != nil && *e.UsuarioSOL != "" && e.ClaveSOL != nil && e.Certificado != nil
}

// ListoGRE dice si además puede emitir guías de remisión: tiene las credenciales de la API de SUNAT.
func (e Emisor) ListoGRE() bool {
	return e.Listo() && e.GreClientID != nil && *e.GreClientID != "" && e.GreClientSecret != nil
}

type Serie struct {
	ID         int64     `json:"id"`
	SucursalID int64     `json:"sucursal_id"`
	Tipo       string    `json:"tipo"`
	Serie      string    `json:"serie"`
	Ultimo     int       `json:"ultimo"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Serie) TableName() string {
	return "series"
}

type Comprobante struct {
	ID               int64           `json:"id"`
	PedidoID         *int64          `json:"pedido_id"`
	SucursalID       int64           `json:"sucursal_id"`
	UserID           int64           `json:"user_id"`
	Tipo             string          `json:"tipo"`
	Serie            string          `json:"serie"`
	Numero           int             `json:"numero"`
	Entorno          string          `json:"entorno"`
	EmitidoEn        time.Time       `json:"emitido_en"`
	Moneda           string          `json:"moneda"`
	ClienteTipoDoc   string          `json:"cliente_tipo_doc"`
	ClienteNumDoc    string          `json:"cliente_num_doc"`
	ClienteNombre    string          `json:"cliente_nombre"`
	ClienteDireccion *string         `json:"cliente_direccion"`
	OpGravadas       numeric.Decimal `json:"op_gravadas"`
	OpExoneradas     numeric.Decimal `json:"op_exoneradas"`
	OpInafectas      numeric.Decimal `json:"op_inafectas"`
	IGV              numeric.Decimal `json:"igv" db:"igv"`
	Total            numeric.Decimal `json:"total"`
	// Factura sujeta a detracción: el cliente deposita este monto en nuestra cuenta del Banco de la Nación.
	DetraccionCodigo     *string          `json:"detraccion_codigo"`
	DetraccionPorcentaje *numeric.Decimal `json:"detraccion_porcentaje"`
	DetraccionMonto      numeric.Decimal  `json:"detraccion_monto"`
	DetraccionCuenta     *string          `json:"detraccion_cuenta"`
	Estado               string           `json:"estado"`
	Hash                 *string          `json:"hash"`
	XML                  *string          `json:"-" db:"xml"`
	CDR                  *string          `json:"-" db:"cdr"`
	SunatCodigo          *string          `json:"sunat_codigo"`
	SunatMensaje         *string          `json:"sunat_mensaje"`
	SunatNotas           *string          `json:"sunat_notas"`
	EnviadoEn            *time.Time       `json:"enviado_en"`
	// En las notas: el comprobante que corrigen y por qué.
	AfectadoID        *int64    `json:"afectado_id"`
	MotivoCodigo      *string   `json:"motivo_codigo"`
	MotivoDescripcion *string   `json:"motivo_descripcion"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`

	Lineas   []ComprobanteLinea `json:"lineas,omitzero" model:"has_many"`
	Pedido   *Pedido            `json:"pedido,omitzero" model:"belongs_to"`
	Afectado *Comprobante       `json:"afectado,omitzero" model:"belongs_to"`
	Notas    []Comprobante      `json:"notas,omitzero" model:"has_many,foreign_key=afectado_id"`
}

func (Comprobante) TableName() string {
	return "comprobantes"
}

// Documento es la serie y el número, como B001-25.
func (c Comprobante) Documento() string {
	return c.Serie + "-" + strconv.Itoa(c.Numero)
}

// MarshalJSON avisa si hay XML firmado y constancia de SUNAT para descargar, sin incluirlos.
func (c Comprobante) MarshalJSON() ([]byte, error) {
	type comprobante Comprobante
	return json.Marshal(struct {
		comprobante
		TieneXML bool `json:"tiene_xml"`
		TieneCDR bool `json:"tiene_cdr"`
	}{comprobante(c), c.XML != nil, c.CDR != nil})
}

// Electronico dice si el comprobante va a SUNAT.
func (c Comprobante) Electronico() bool {
	return c.Tipo == TipoFactura || c.Tipo == TipoBoleta || c.EsNota()
}

// EsNota dice si es una nota de crédito o de débito.
func (c Comprobante) EsNota() bool {
	return c.Tipo == TipoNotaCredito || c.Tipo == TipoNotaDebito
}

// Valido dice si SUNAT lo tiene por bueno (aceptado, aunque sea con observaciones).
func (c Comprobante) Valido() bool {
	return c.Estado == ComprobanteAceptado || c.Estado == ComprobanteObservado
}

type ComprobanteLinea struct {
	ID             int64           `json:"id"`
	ComprobanteID  int64           `json:"comprobante_id"`
	Codigo         *string         `json:"codigo"`
	Descripcion    string          `json:"descripcion"`
	Unidad         string          `json:"unidad"`
	Cantidad       numeric.Decimal `json:"cantidad"`
	Afectacion     string          `json:"afectacion"`
	PrecioUnitario numeric.Decimal `json:"precio_unitario"`
	ValorUnitario  numeric.Decimal `json:"valor_unitario"`
	ValorVenta     numeric.Decimal `json:"valor_venta"`
	IGV            numeric.Decimal `json:"igv" db:"igv"`
	Total          numeric.Decimal `json:"total"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

func (ComprobanteLinea) TableName() string {
	return "comprobante_lineas"
}
