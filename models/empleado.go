package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

var CargosEmpleado = []string{
	"mozo", "cocinero", "ayudante", "bartender", "cajero", "delivery", "limpieza", "administrador", "otro",
}

var PeriodosPago = []string{"mensual", "quincenal", "semanal", "diario"}

const (
	PagoAdelanto = "adelanto"
	PagoSueldo   = "sueldo"

	PagoRegistrado = "registrado"
	PagoAnulado    = "anulado"
)

type Empleado struct {
	ID          int64           `json:"id"`
	SucursalID  int64           `json:"sucursal_id"`
	UserID      *int64          `json:"user_id"`
	TipoDoc     string          `json:"tipo_doc"`
	NumDoc      *string         `json:"num_doc"`
	Nombre      string          `json:"nombre"`
	Cargo       string          `json:"cargo"`
	Telefono    *string         `json:"telefono"`
	Ingreso     date.Date       `json:"ingreso"`
	Sueldo      numeric.Decimal `json:"sueldo"`
	PeriodoPago string          `json:"periodo_pago"`
	Nota        *string         `json:"nota"`
	Activo      bool            `json:"activo"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Sucursal *Sucursal `json:"sucursal,omitzero" model:"belongs_to"`
}

func (Empleado) TableName() string {
	return "empleados"
}

type Asistencia struct {
	ID         int64     `json:"id"`
	EmpleadoID int64     `json:"empleado_id"`
	SucursalID int64     `json:"sucursal_id"`
	UserID     *int64    `json:"user_id"`
	Fecha      date.Date `json:"fecha"`
	Entrada    string    `json:"entrada"`
	Salida     *string   `json:"salida"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (Asistencia) TableName() string {
	return "asistencias"
}

type EmpleadoPago struct {
	ID           int64           `json:"id"`
	EmpleadoID   int64           `json:"empleado_id"`
	SucursalID   int64           `json:"sucursal_id"`
	UserID       *int64          `json:"user_id"`
	Tipo         string          `json:"tipo"`
	Fecha        date.Date       `json:"fecha"`
	Desde        *date.Date      `json:"desde"`
	Hasta        *date.Date      `json:"hasta"`
	Monto        numeric.Decimal `json:"monto"`
	Bonos        numeric.Decimal `json:"bonos"`
	Descuentos   numeric.Decimal `json:"descuentos"`
	Adelantos    numeric.Decimal `json:"adelantos"`
	Total        numeric.Decimal `json:"total"`
	Metodo       string          `json:"metodo"`
	GastoID      *int64          `json:"gasto_id"`
	DescontadoEn *int64          `json:"descontado_en"`
	Estado       string          `json:"estado"`
	Nota         *string         `json:"nota"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Empleado *Empleado `json:"empleado,omitzero" model:"belongs_to"`
}

func (EmpleadoPago) TableName() string {
	return "empleado_pagos"
}
