// Package cierrescaja es el historial de turnos de caja de una sucursal: cuánto se vendió en cada
// uno, cuánto efectivo debía haber, cuánto se contó y a dónde fue.
package cierrescaja

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
)

const (
	dia = "2006-01-02"
	// Limite es cuántos turnos trae como máximo, los más recientes del periodo.
	Limite = 500
)

// Filtros: el periodo es el de apertura del turno; cajero es quien lo abrió y diferencia deja solo
// los cierres que no cuadraron.
type Filtros struct {
	Desde      string `json:"desde"`
	Hasta      string `json:"hasta"`
	Cajero     int64  `json:"cajero"`
	Diferencia bool   `json:"diferencia"`
}

func (f *Filtros) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Desde, rule.DateFormat(dia)),
		rule.Field(&f.Hasta, rule.DateFormat(dia)),
	)
}

// Cierre es un turno del historial con sus cifras; el que sigue abierto no tiene diferencia ni bóveda.
type Cierre struct {
	models.Caja
	Ventas     numeric.Decimal  `json:"ventas"`
	Diferencia *numeric.Decimal `json:"diferencia"`
	ABoveda    *numeric.Decimal `json:"a_boveda"`
}

// Totales suman varios turnos. Esperado, contado, faltantes, sobrantes y bóveda son solo de los cerrados.
type Totales struct {
	Turnos    int             `json:"turnos"`
	Ventas    numeric.Decimal `json:"ventas"`
	Esperado  numeric.Decimal `json:"esperado"`
	Contado   numeric.Decimal `json:"contado"`
	Faltantes numeric.Decimal `json:"faltantes"`
	Sobrantes numeric.Decimal `json:"sobrantes"`
	ABoveda   numeric.Decimal `json:"a_boveda"`
}

func (t *Totales) sumar(c Cierre) {
	t.Turnos++
	t.Ventas = t.Ventas.Add(c.Ventas)
	if c.Diferencia == nil {
		return
	}
	t.Esperado = t.Esperado.Add(*c.MontoEsperado)
	t.Contado = t.Contado.Add(*c.MontoContado)
	if c.Diferencia.Sign() < 0 {
		t.Faltantes = t.Faltantes.Add(c.Diferencia.Abs())
	} else {
		t.Sobrantes = t.Sobrantes.Add(*c.Diferencia)
	}
	if c.ABoveda != nil {
		t.ABoveda = t.ABoveda.Add(*c.ABoveda)
	}
}

// Dia son los totales de los turnos abiertos ese día (hora de Perú).
type Dia struct {
	Fecha string `json:"fecha"`
	Totales
}

type Historial struct {
	Filtros Filtros  `json:"filtros"`
	Cierres []Cierre `json:"cierres"`
	Resumen Totales  `json:"resumen"`
	PorDia  []Dia    `json:"por_dia"`
}

// Buscar lee los filtros (por defecto, los últimos 7 días en hora de Perú) y trae los turnos de la
// sucursal, del más reciente al más antiguo, con lo vendido en cada uno y los totales.
func Buscar(r *web.Request, sucursalID int64) (Historial, *web.Response) {
	hoy := models.Ahora()
	h := Historial{Filtros: Filtros{Desde: hoy.AddDate(0, 0, -6).Format(dia), Hasta: hoy.Format(dia)}, PorDia: []Dia{}}
	if err := r.QueryInto(&h.Filtros); err != nil {
		return h, web.Fail(err)
	}
	f := &h.Filtros
	if f.Desde == "" {
		f.Desde = hoy.Format(dia)
	}
	if f.Hasta == "" || f.Hasta < f.Desde {
		f.Hasta = f.Desde
	}
	desde, _ := time.ParseInLocation(dia, f.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, f.Hasta, models.Lima)

	consulta := model.Query[models.Caja]().
		WhereEq("sucursal_id", sucursalID).
		WhereGe("created_at", desde).
		WhereLt("created_at", hasta.AddDate(0, 0, 1)).
		With("user", "cerrador").
		OrderByDesc("created_at").
		OrderByDesc("id").
		Limit(Limite)
	if f.Cajero != 0 {
		consulta = consulta.WhereEq("user_id", f.Cajero)
	}
	if f.Diferencia {
		consulta = consulta.WhereEq("estado", models.CajaCerrada).WhereColumn("monto_contado", "<>", "monto_esperado")
	}
	cajas, err := consulta.Get(r)
	if err != nil {
		return h, web.Fail(err)
	}
	ventas, err := ventasPorCaja(r, cajas)
	if err != nil {
		return h, web.Fail(err)
	}

	h.Cierres = make([]Cierre, len(cajas))
	for i, c := range cajas {
		cierre := Cierre{Caja: c, Ventas: ventas[c.ID], Diferencia: c.Diferencia(), ABoveda: c.ABoveda()}
		h.Cierres[i] = cierre
		h.Resumen.sumar(cierre)

		fecha := c.CreatedAt.In(models.Lima).Format(dia)
		if n := len(h.PorDia); n == 0 || h.PorDia[n-1].Fecha != fecha {
			h.PorDia = append(h.PorDia, Dia{Fecha: fecha})
		}
		h.PorDia[len(h.PorDia)-1].sumar(cierre)
	}

	return h, nil
}

// PorSucursal suma los turnos abiertos entre esas fechas (inclusive, hora de Perú) de cada una de
// esas sucursales, sin el límite del historial.
func PorSucursal(ctx context.Context, ids []int64, desde, hasta string) (map[int64]Totales, error) {
	inicio, _ := time.ParseInLocation(dia, desde, models.Lima)
	fin, _ := time.ParseInLocation(dia, hasta, models.Lima)
	cajas, err := model.Query[models.Caja]().WhereIn("sucursal_id", ids).
		WhereGe("created_at", inicio).WhereLt("created_at", fin.AddDate(0, 0, 1)).Get(ctx)
	if err != nil {
		return nil, err
	}
	ventas, err := ventasPorCaja(ctx, cajas)
	if err != nil {
		return nil, err
	}

	totales := map[int64]Totales{}
	for _, c := range cajas {
		t := totales[c.SucursalID]
		t.sumar(Cierre{Caja: c, Ventas: ventas[c.ID], Diferencia: c.Diferencia(), ABoveda: c.ABoveda()})
		totales[c.SucursalID] = t
	}

	return totales, nil
}

// ventasPorCaja es lo cobrado en cada caja, sumando sus pagos (con la parte al crédito), como en su turno.
func ventasPorCaja(ctx context.Context, cajas []models.Caja) (map[int64]numeric.Decimal, error) {
	ventas := map[int64]numeric.Decimal{}
	if len(cajas) == 0 {
		return ventas, nil
	}
	ids := make([]int64, len(cajas))
	for i, c := range cajas {
		ids[i] = c.ID
	}

	type suma struct {
		CajaID int64
		Ventas numeric.Decimal
	}
	sumas, err := db.Table("pagos").Select("caja_id").SelectRaw("sum(monto) as ventas").
		WhereIn("caja_id", ids).GroupBy("caja_id").Get[suma](ctx)
	for _, s := range sumas {
		ventas[s.CajaID] = s.Ventas
	}

	return ventas, err
}

type Cajero struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

// Cajeros son quienes abrieron alguna caja en la sucursal, para filtrar por ellos.
func Cajeros(ctx context.Context, sucursalID int64) ([]Cajero, error) {
	users, err := model.Query[models.User]().
		WhereRaw("id in (select user_id from cajas where sucursal_id = ?)", sucursalID).OrderBy("name").Get(ctx)
	cajeros := make([]Cajero, len(users))
	for i, u := range users {
		cajeros[i] = Cajero{u.ID, u.Name}
	}

	return cajeros, err
}

// Index lleva a los cierres de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("caja.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "cierres-caja.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("caja.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	historial, fail := Buscar(r, sucursal.ID)
	if fail != nil {
		return fail
	}

	var (
		sucursales []models.Sucursal
		cajeros    []Cajero
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			cajeros, err = Cajeros(ctx, sucursal.ID)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("CierresCaja/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"cajeros":    cajeros,
		"filtros":    historial.Filtros,
		"cierres":    historial.Cierres,
		"resumen":    historial.Resumen,
		"por_dia":    historial.PorDia,
		"limite":     Limite,
	})
}
