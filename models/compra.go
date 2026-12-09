package models

import (
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

const (
	CompraRegistrada = "registrada"
	CompraAnulada    = "anulada"

	CompraContado = "contado"
	CompraCredito = "credito"
)

var (
	RubrosProveedor   = []string{"abarrotes", "carnes", "verduras", "bebidas", "limpieza", "equipos", "servicios", "otro"}
	DocsProveedor     = []string{"ruc", "dni", "otro"}
	DocsCompra        = []string{"factura", "boleta", "ticket", "guia", "ninguno"}
	CondicionesCompra = []string{CompraContado, CompraCredito}
)

type Proveedor struct {
	ID              int64     `json:"id"`
	TipoDoc         string    `json:"tipo_doc"`
	NumDoc          *string   `json:"num_doc"`
	RazonSocial     string    `json:"razon_social"`
	NombreComercial *string   `json:"nombre_comercial"`
	Rubro           string    `json:"rubro"`
	Telefono        *string   `json:"telefono"`
	Email           *string   `json:"email"`
	Direccion       *string   `json:"direccion"`
	Contacto        *string   `json:"contacto"`
	DiasCredito     int       `json:"dias_credito"`
	Activo          bool      `json:"activo"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	ComprasCount *int     `json:"compras_count,omitzero" model:"count"`
	Compras      []Compra `json:"compras,omitzero" model:"has_many"`
}

func (Proveedor) TableName() string {
	return "proveedores"
}

type Compra struct {
	ID              int64           `json:"id"`
	SucursalID      int64           `json:"sucursal_id"`
	ProveedorID     *int64          `json:"proveedor_id"`
	RequerimientoID *int64          `json:"requerimiento_id"`
	UserID          *int64          `json:"user_id"`
	TipoDoc         string          `json:"tipo_doc"`
	Numero          *string         `json:"numero"`
	Fecha           date.Date       `json:"fecha"`
	Condicion       string          `json:"condicion"`
	VenceEn         *date.Date      `json:"vence_en"`
	Total           numeric.Decimal `json:"total"`
	Pagado          numeric.Decimal `json:"pagado"`
	Estado          string          `json:"estado"`
	Nota            *string         `json:"nota"`
	AnuladaEn       *time.Time      `json:"anulada_en"`
	MotivoAnulacion *string         `json:"motivo_anulacion"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Proveedor *Proveedor   `json:"proveedor,omitzero" model:"belongs_to"`
	User      *User        `json:"user,omitzero" model:"belongs_to"`
	Items     []CompraItem `json:"items,omitzero" model:"has_many"`
	Pagos     []CompraPago `json:"pagos,omitzero" model:"has_many"`
}

func (Compra) TableName() string {
	return "compras"
}

// Debe es lo que falta pagarle al proveedor.
func (c Compra) Debe() numeric.Decimal {
	if c.Estado == CompraAnulada {
		return numeric.Decimal{}
	}

	return c.Total.Sub(c.Pagado)
}

type CompraItem struct {
	ID                  int64           `json:"id"`
	CompraID            int64           `json:"compra_id"`
	InsumoID            *int64          `json:"insumo_id"`
	RequerimientoItemID *int64          `json:"requerimiento_item_id"`
	Descripcion         string          `json:"descripcion"`
	Unidad              string          `json:"unidad"`
	Cantidad            numeric.Decimal `json:"cantidad"`
	Costo               numeric.Decimal `json:"costo"`
	Subtotal            numeric.Decimal `json:"subtotal"`
	LoteID              *int64          `json:"lote_id"`
	ActivoID            *int64          `json:"activo_id"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`

	Insumo *Insumo `json:"insumo,omitzero" model:"belongs_to"`
}

func (CompraItem) TableName() string {
	return "compra_items"
}

type CompraPago struct {
	ID                 int64           `json:"id"`
	CompraID           int64           `json:"compra_id"`
	UserID             *int64          `json:"user_id"`
	Metodo             string          `json:"metodo"`
	Monto              numeric.Decimal `json:"monto"`
	CajaMovimientoID   *int64          `json:"caja_movimiento_id"`
	CuentaMovimientoID *int64          `json:"cuenta_movimiento_id"`
	Nota               *string         `json:"nota"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (CompraPago) TableName() string {
	return "compra_pagos"
}

func CompraDe(sucursalID int64, proveedorID *int64, tipoDoc string, numero *string, fecha date.Date, condicion string, nota *string) Compra {
	compra := Compra{
		SucursalID:  sucursalID,
		ProveedorID: proveedorID,
		TipoDoc:     tipoDoc,
		Fecha:       fecha,
		Condicion:   condicion,
		Nota:        nota,
	}
	if numero != nil {
		n := strings.ToUpper(*numero)
		compra.Numero = &n
	}

	return compra
}
