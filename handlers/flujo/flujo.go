// Package flujo dice cuánta plata entró y salió de verdad en un periodo, en una sucursal o en
// todas: lo cobrado en ventas y a los clientes al crédito contra lo pagado a proveedores y los gastos.
package flujo

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/porpagar"
	"app/handlers/reportes"
	"app/handlers/sucursalactiva"
	"app/models"
)

const dia = "2006-01-02"

type Fila struct {
	Nombre string          `json:"nombre"`
	Monto  numeric.Decimal `json:"monto"`
}

type Dia struct {
	Fecha string          `json:"fecha"`
	Entro numeric.Decimal `json:"entro"`
	Salio numeric.Decimal `json:"salio"`
}

type PorSucursal struct {
	Nombre string          `json:"nombre"`
	Entro  numeric.Decimal `json:"entro"`
	Salio  numeric.Decimal `json:"salio"`
}

type Flujo struct {
	Desde      string          `json:"desde"`
	Hasta      string          `json:"hasta"`
	SucursalID int64           `json:"sucursal_id"`
	Entro      numeric.Decimal `json:"entro"`
	Salio      numeric.Decimal `json:"salio"`
	Neto       numeric.Decimal `json:"neto"`
	EnCuentas  numeric.Decimal `json:"en_cuentas"`
	PorDia     []Dia           `json:"por_dia"`
	Entradas   []Fila          `json:"entradas"`
	Salidas    []Fila          `json:"salidas"`
	Sucursales []PorSucursal   `json:"sucursales"`
}

type Filtro struct {
	Sucursal int64 `json:"sucursal"`
}

type suma map[string]numeric.Decimal

func (s suma) filas() []Fila {
	filas := make([]Fila, 0, len(s))
	for n, m := range s {
		filas = append(filas, Fila{Nombre: n, Monto: m.Round(2)})
	}
	sort.Slice(filas, func(i, j int) bool { return filas[i].Monto.Cmp(filas[j].Monto) > 0 })

	return filas
}

// Calcular arma el flujo de esas sucursales entre las dos fechas (inclusive).
func Calcular(ctx context.Context, sucursales []models.Sucursal, p reportes.Periodo) (Flujo, error) {
	f := Flujo{Desde: p.Desde, Hasta: p.Hasta}
	desde, _ := time.ParseInLocation(dia, p.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, p.Hasta, models.Lima)
	fin := hasta.AddDate(0, 0, 1)

	ids := make([]int64, len(sucursales))
	nombres := map[int64]string{}
	for i, s := range sucursales {
		ids[i], nombres[s.ID] = s.ID, s.Nombre
	}
	filtro, args := porpagar.EnSucursales("sucursal_id", ids)

	var (
		cajas   []models.Caja
		ventas  []models.Pago
		abonos  []models.Abono
		compras []models.Compra
		pagos   []models.CompraPago
		gastos  []models.Gasto
		cuentas []bancos.ConSaldo
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			cajas, err = model.Query[models.Caja]().WhereRaw(filtro, args...).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			ventas, err = model.Query[models.Pago]().
				WhereRaw("caja_id in (select id from cajas where "+filtro+")", args...).
				WhereNe("metodo", models.PagoCredito).
				WhereGe("created_at", desde).WhereLt("created_at", fin).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			abonos, err = model.Query[models.Abono]().
				WhereRaw("cuenta_por_cobrar_id in (select id from cuentas_por_cobrar where "+filtro+")", args...).
				WhereEq("estado", models.AbonoVigente).
				WhereGe("created_at", desde).WhereLt("created_at", fin).
				With("cuenta_por_cobrar").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			compras, err = model.Query[models.Compra]().WhereRaw(filtro, args...).WhereEq("estado", models.CompraRegistrada).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			pagos, err = model.Query[models.CompraPago]().
				WhereRaw("compra_id in (select id from compras where estado = ? and "+filtro+")",
					append([]any{models.CompraRegistrada}, args...)...).
				WhereGe("created_at", desde).WhereLt("created_at", fin).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			gastos, err = model.Query[models.Gasto]().WhereRaw(filtro, args...).
				WhereEq("estado", models.GastoRegistrado).
				WhereGe("fecha", p.Desde).WhereLe("fecha", p.Hasta).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			cuentas, err = bancos.Listado(ctx, nil)
			return err
		},
	)
	if err != nil {
		return f, err
	}

	dias := map[string]*Dia{}
	for d := desde; d.Before(fin); d = d.AddDate(0, 0, 1) {
		f.PorDia = append(f.PorDia, Dia{Fecha: d.Format(dia)})
	}
	for i := range f.PorDia {
		dias[f.PorDia[i].Fecha] = &f.PorDia[i]
	}
	porSucursal := map[int64]*PorSucursal{}
	for _, s := range sucursales {
		porSucursal[s.ID] = &PorSucursal{Nombre: s.Nombre}
	}
	sucursalDeCaja := map[int64]int64{}
	for _, c := range cajas {
		sucursalDeCaja[c.ID] = c.SucursalID
	}
	sucursalDeCompra := map[int64]int64{}
	for _, c := range compras {
		sucursalDeCompra[c.ID] = c.SucursalID
	}

	entradas, salidas := suma{}, suma{}
	entra := func(cuando time.Time, sucursalID int64, monto numeric.Decimal) {
		f.Entro = f.Entro.Add(monto)
		if d := dias[cuando.In(models.Lima).Format(dia)]; d != nil {
			d.Entro = d.Entro.Add(monto)
		}
		if s := porSucursal[sucursalID]; s != nil {
			s.Entro = s.Entro.Add(monto)
		}
	}
	sale := func(fecha string, sucursalID int64, monto numeric.Decimal) {
		f.Salio = f.Salio.Add(monto)
		if d := dias[fecha]; d != nil {
			d.Salio = d.Salio.Add(monto)
		}
		if s := porSucursal[sucursalID]; s != nil {
			s.Salio = s.Salio.Add(monto)
		}
	}

	for _, v := range ventas {
		entra(v.CreatedAt, sucursalDeCaja[v.CajaID], v.Monto)
		entradas[v.Metodo] = entradas[v.Metodo].Add(v.Monto)
	}
	for _, a := range abonos {
		entra(a.CreatedAt, a.CuentaPorCobrar.SucursalID, a.Monto)
		entradas["cobranzas"] = entradas["cobranzas"].Add(a.Monto)
	}
	for _, p := range pagos {
		sale(p.CreatedAt.In(models.Lima).Format(dia), sucursalDeCompra[p.CompraID], p.Monto)
		salidas["compras"] = salidas["compras"].Add(p.Monto)
	}
	for _, c := range compras {
		if c.DetraccionFecha == nil || c.DetraccionFecha.String() < p.Desde || c.DetraccionFecha.String() > p.Hasta {
			continue
		}
		sale(c.DetraccionFecha.String(), c.SucursalID, c.DetraccionMonto)
		salidas["detracciones"] = salidas["detracciones"].Add(c.DetraccionMonto)
	}
	for _, g := range gastos {
		sale(g.Fecha.String(), g.SucursalID, g.Monto)
		salidas[g.Categoria] = salidas[g.Categoria].Add(g.Monto)
	}
	for _, c := range cuentas {
		// La bóveda cuenta solo si su sucursal está en el flujo.
		if c.Activo && (c.SucursalID == nil || porSucursal[*c.SucursalID] != nil) {
			f.EnCuentas = f.EnCuentas.Add(c.Saldo)
		}
	}

	f.Entro, f.Salio = f.Entro.Round(2), f.Salio.Round(2)
	f.Neto = f.Entro.Sub(f.Salio).Round(2)
	for i := range f.PorDia {
		f.PorDia[i].Entro, f.PorDia[i].Salio = f.PorDia[i].Entro.Round(2), f.PorDia[i].Salio.Round(2)
	}
	f.Entradas, f.Salidas = entradas.filas(), salidas.filas()
	for _, s := range sucursales {
		ps := porSucursal[s.ID]
		ps.Entro, ps.Salio = ps.Entro.Round(2), ps.Salio.Round(2)
		f.Sucursales = append(f.Sucursales, *ps)
	}

	return f, nil
}

// DelUsuario autoriza, lee el periodo y la sucursal (?sucursal=, 0 = todas) y calcula; lo
// comparten la web y la API.
func DelUsuario(r *web.Request) (Flujo, []models.Sucursal, *web.Response) {
	if err := auth.Authorize(r, models.Can("flujo.list")); err != nil {
		return Flujo{}, nil, web.Fail(err)
	}

	periodo, fail := reportes.Leer(r)
	if fail != nil {
		return Flujo{}, nil, fail
	}
	var filtro Filtro
	if err := r.QueryInto(&filtro); err != nil {
		return Flujo{}, nil, web.Fail(err)
	}

	disponibles, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return Flujo{}, nil, web.Fail(err)
	}
	elegidas := disponibles
	if filtro.Sucursal > 0 {
		elegidas = nil
		for _, s := range disponibles {
			if s.ID == filtro.Sucursal {
				elegidas = []models.Sucursal{s}
			}
		}
		if elegidas == nil {
			return Flujo{}, nil, web.Invalid("sucursal", "Esa sucursal no es tuya.")
		}
	}

	f, err := Calcular(r, elegidas, periodo)
	if err != nil {
		return f, nil, web.Fail(err)
	}
	f.SucursalID = filtro.Sucursal

	return f, disponibles, nil
}

func Index(r *web.Request) *web.Response {
	f, sucursales, fail := DelUsuario(r)
	if fail != nil {
		return fail
	}

	return inertia.Render("Flujo/Index", inertia.Props{
		"flujo":      f,
		"sucursales": sucursales,
		"hoy":        models.Ahora().Format(dia),
	})
}
