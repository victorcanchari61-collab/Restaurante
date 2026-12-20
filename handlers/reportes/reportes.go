// Package reportes resume cómo le fue a una sucursal en un periodo: lo vendido, lo comprado, lo
// gastado y qué, quién y cómo se vendió.
package reportes

import (
	"context"
	"sort"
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

const dia = "2006-01-02"

// Un reporte cubre como mucho un año; más que eso ya no se lee día por día.
const maxDias = 366

type Periodo struct {
	Desde string `json:"desde"`
	Hasta string `json:"hasta"`
}

func (p *Periodo) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Desde, rule.DateFormat(dia)).Label("desde"),
		rule.Field(&p.Hasta, rule.DateFormat(dia)).Label("hasta"),
	)
}

type Fila struct {
	Nombre   string          `json:"nombre"`
	Cantidad int             `json:"cantidad"`
	Monto    numeric.Decimal `json:"monto"`
}

type Dia struct {
	Fecha   string          `json:"fecha"`
	Vendido numeric.Decimal `json:"vendido"`
	Pedidos int             `json:"pedidos"`
}

type Reporte struct {
	Desde      string          `json:"desde"`
	Hasta      string          `json:"hasta"`
	Vendido    numeric.Decimal `json:"vendido"`
	Pedidos    int             `json:"pedidos"`
	Promedio   numeric.Decimal `json:"promedio"`
	Descuentos numeric.Decimal `json:"descuentos"`
	Propinas   numeric.Decimal `json:"propinas"`
	Comprado   numeric.Decimal `json:"comprado"`
	Gastado    numeric.Decimal `json:"gastado"`
	// Resultado es lo vendido menos lo comprado y gastado en el periodo: una caja, no un balance.
	Resultado  numeric.Decimal `json:"resultado"`
	PorDia     []Dia           `json:"por_dia"`
	Productos  []Fila          `json:"productos"`
	Meseros    []Fila          `json:"meseros"`
	Tipos      []Fila          `json:"tipos"`
	Metodos    []Fila          `json:"metodos"`
	Categorias []Fila          `json:"categorias"`
	// Horas cuenta los pedidos cobrados por día de la semana (0 = lunes) y hora del día, en hora de Perú.
	Horas [7][24]int `json:"horas"`
}

// Leer toma el periodo de la consulta: por defecto, del primero del mes a hoy (hora de Perú).
func Leer(r *web.Request) (Periodo, *web.Response) {
	hoy := models.Ahora()
	p := Periodo{}
	if err := r.QueryInto(&p); err != nil {
		return p, web.Fail(err)
	}
	if p.Hasta == "" {
		p.Hasta = hoy.Format(dia)
	}
	if p.Desde == "" {
		p.Desde = hoy.Format("2006-01") + "-01"
	}
	desde, _ := time.ParseInLocation(dia, p.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, p.Hasta, models.Lima)
	if hasta.Before(desde) {
		return p, web.Invalid("hasta", "El fin no puede ser antes del inicio.")
	}
	if hasta.Sub(desde) > maxDias*24*time.Hour {
		return p, web.Invalid("hasta", "Elige un periodo de hasta un año.")
	}

	return p, nil
}

// agrupar suma por nombre y ordena de mayor a menor monto.
type agrupador map[string]*Fila

func (a agrupador) sumar(nombre string, cantidad int, monto numeric.Decimal) {
	f, ok := a[nombre]
	if !ok {
		f = &Fila{Nombre: nombre}
		a[nombre] = f
	}
	f.Cantidad += cantidad
	f.Monto = f.Monto.Add(monto)
}

func (a agrupador) filas(limite int) []Fila {
	filas := make([]Fila, 0, len(a))
	for _, f := range a {
		f.Monto = f.Monto.Round(2)
		filas = append(filas, *f)
	}
	sort.Slice(filas, func(i, j int) bool {
		if c := filas[i].Monto.Cmp(filas[j].Monto); c != 0 {
			return c > 0
		}
		return filas[i].Nombre < filas[j].Nombre
	})
	if limite > 0 && len(filas) > limite {
		filas = filas[:limite]
	}

	return filas
}

// Generar arma el reporte de la sucursal entre esas dos fechas (inclusive).
func Generar(ctx context.Context, sucursalID int64, p Periodo) (Reporte, error) {
	rep := Reporte{Desde: p.Desde, Hasta: p.Hasta}
	desde, _ := time.ParseInLocation(dia, p.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, p.Hasta, models.Lima)
	fin := hasta.AddDate(0, 0, 1)
	cobrados := "id in (select id from pedidos where sucursal_id = ? and estado = ? and cobrado_en >= ? and cobrado_en < ?)"

	var (
		pedidos []models.Pedido
		items   []models.PedidoItem
		compras []models.Compra
		gastos  []models.Gasto
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			pedidos, err = model.Query[models.Pedido]().
				WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.PedidoPagado).
				WhereGe("cobrado_en", desde).WhereLt("cobrado_en", fin).
				With("user", "pagos").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			items, err = model.Query[models.PedidoItem]().
				WhereRaw("pedido_"+cobrados, sucursalID, models.PedidoPagado, desde, fin).
				WhereNe("estado", models.ItemAnulado).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			compras, err = model.Query[models.Compra]().
				WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.CompraRegistrada).
				WhereGe("fecha", p.Desde).WhereLe("fecha", p.Hasta).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			gastos, err = model.Query[models.Gasto]().
				WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.GastoRegistrado).
				WhereGe("fecha", p.Desde).WhereLe("fecha", p.Hasta).Get(ctx)
			return err
		},
	)
	if err != nil {
		return rep, err
	}

	dias := map[string]*Dia{}
	for d := desde; d.Before(fin); d = d.AddDate(0, 0, 1) {
		rep.PorDia = append(rep.PorDia, Dia{Fecha: d.Format(dia)})
	}
	for i := range rep.PorDia {
		dias[rep.PorDia[i].Fecha] = &rep.PorDia[i]
	}

	meseros, tipos, metodos := agrupador{}, agrupador{}, agrupador{}
	for _, pedido := range pedidos {
		cobrado := pedido.PorPagar()
		rep.Pedidos++
		rep.Vendido = rep.Vendido.Add(cobrado)
		rep.Descuentos = rep.Descuentos.Add(pedido.Descuento)
		rep.Propinas = rep.Propinas.Add(pedido.Propina)
		cobro := pedido.CobradoEn.In(models.Lima)
		rep.Horas[(int(cobro.Weekday())+6)%7][cobro.Hour()]++
		if d := dias[cobro.Format(dia)]; d != nil {
			d.Vendido = d.Vendido.Add(cobrado)
			d.Pedidos++
		}
		mesero := "—"
		if pedido.User != nil {
			mesero = pedido.User.Name
		}
		meseros.sumar(mesero, 1, cobrado)
		tipos.sumar(pedido.Tipo, 1, cobrado)
		for _, pago := range pedido.Pagos {
			metodos.sumar(pago.Metodo, 1, pago.Monto)
		}
	}

	productos := agrupador{}
	for _, item := range items {
		productos.sumar(item.Nombre, item.Cantidad, item.Precio.Mul(numeric.FromInt(int64(item.Cantidad))))
	}

	categorias := agrupador{}
	for _, c := range compras {
		rep.Comprado = rep.Comprado.Add(c.Total)
	}
	for _, g := range gastos {
		rep.Gastado = rep.Gastado.Add(g.Monto)
		categorias.sumar(g.Categoria, 1, g.Monto)
	}

	if rep.Pedidos > 0 {
		rep.Promedio = rep.Vendido.Div(numeric.FromInt(int64(rep.Pedidos)), 2)
	}
	rep.Vendido = rep.Vendido.Round(2)
	rep.Comprado = rep.Comprado.Round(2)
	rep.Gastado = rep.Gastado.Round(2)
	rep.Resultado = rep.Vendido.Sub(rep.Comprado).Sub(rep.Gastado).Round(2)
	for i := range rep.PorDia {
		rep.PorDia[i].Vendido = rep.PorDia[i].Vendido.Round(2)
	}
	rep.Productos = productos.filas(15)
	rep.Meseros = meseros.filas(0)
	rep.Tipos = tipos.filas(0)
	rep.Metodos = metodos.filas(0)
	rep.Categorias = categorias.filas(0)

	return rep, nil
}

// Ventas son las cifras de lo cobrado en una sucursal, para ponerla al lado de las otras. Los
// comensales y lo vendido por persona son solo de los pedidos en mesa (EnMesa); Canales reparte los
// platos vendidos (precio por cantidad) según por dónde entró cada uno.
type Ventas struct {
	Vendido     numeric.Decimal            `json:"vendido"`
	Pedidos     int                        `json:"pedidos"`
	Promedio    numeric.Decimal            `json:"promedio"`
	EnMesa      numeric.Decimal            `json:"en_mesa"`
	Comensales  int                        `json:"comensales"`
	PorPersona  *numeric.Decimal           `json:"por_persona"`
	Descuentos  numeric.Decimal            `json:"descuentos"`
	Promociones numeric.Decimal            `json:"promociones"`
	Cupones     numeric.Decimal            `json:"cupones"`
	Canales     map[string]numeric.Decimal `json:"canales"`
}

// PorSucursal suma lo cobrado en el periodo en cada una de esas sucursales, con una consulta para
// todas; la que no vendió no aparece.
func PorSucursal(ctx context.Context, ids []int64, p Periodo) (map[int64]Ventas, error) {
	desde, _ := time.ParseInLocation(dia, p.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, p.Hasta, models.Lima)
	fin := hasta.AddDate(0, 0, 1)

	type suma struct {
		SucursalID  int64
		Tipo        string
		Pedidos     int
		Comensales  int
		Vendido     numeric.Decimal
		Descuentos  numeric.Decimal
		Promociones numeric.Decimal
		Cupones     numeric.Decimal
	}
	type canal struct {
		SucursalID int64
		Canal      *string
		Tipo       string
		Monto      numeric.Decimal
	}
	var (
		sumas   []suma
		canales []canal
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			sumas, err = db.Table("pedidos").Select("sucursal_id", "tipo").
				SelectRaw("count(*) as pedidos, sum(personas) as comensales, sum(total - descuento + envio + propina) as vendido").
				SelectRaw("sum(descuento) as descuentos, sum(promocion_descuento) as promociones, sum(cupon_descuento) as cupones").
				WhereIn("sucursal_id", ids).WhereEq("estado", models.PedidoPagado).
				WhereGe("cobrado_en", desde).WhereLt("cobrado_en", fin).
				GroupBy("sucursal_id", "tipo").Get[suma](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			canales, err = db.Table("pedido_items as i").Join("pedidos as p", "p.id", "=", "i.pedido_id").
				Select("p.sucursal_id", "i.canal", "p.tipo").SelectRaw("sum(i.precio * i.cantidad) as monto").
				WhereIn("p.sucursal_id", ids).WhereEq("p.estado", models.PedidoPagado).
				WhereGe("p.cobrado_en", desde).WhereLt("p.cobrado_en", fin).WhereNe("i.estado", models.ItemAnulado).
				GroupBy("p.sucursal_id", "i.canal", "p.tipo").Get[canal](ctx)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	ventas := map[int64]Ventas{}
	for _, s := range sumas {
		v := ventas[s.SucursalID]
		v.Pedidos += s.Pedidos
		v.Vendido = v.Vendido.Add(s.Vendido)
		v.Descuentos = v.Descuentos.Add(s.Descuentos)
		v.Promociones = v.Promociones.Add(s.Promociones)
		v.Cupones = v.Cupones.Add(s.Cupones)
		if s.Tipo == models.PedidoEnMesa {
			v.Comensales += s.Comensales
			v.EnMesa = v.EnMesa.Add(s.Vendido)
		}
		ventas[s.SucursalID] = v
	}
	for _, c := range canales {
		v := ventas[c.SucursalID]
		if v.Canales == nil {
			v.Canales = map[string]numeric.Decimal{}
		}
		nombre := c.Tipo
		if c.Canal != nil {
			nombre = *c.Canal
		}
		v.Canales[nombre] = v.Canales[nombre].Add(c.Monto).Round(2)
		ventas[c.SucursalID] = v
	}
	for id, v := range ventas {
		if v.Pedidos > 0 {
			v.Promedio = v.Vendido.Div(numeric.FromInt(int64(v.Pedidos)), 2)
		}
		if v.Comensales > 0 {
			v.PorPersona = new(v.EnMesa.Div(numeric.FromInt(int64(v.Comensales)), 2))
		}
		v.Vendido, v.EnMesa, v.Descuentos = v.Vendido.Round(2), v.EnMesa.Round(2), v.Descuentos.Round(2)
		v.Promociones, v.Cupones = v.Promociones.Round(2), v.Cupones.Round(2)
		ventas[id] = v
	}

	return ventas, nil
}

// DeLaSucursal autoriza, toma la sucursal de la ruta y el periodo, y genera el reporte.
func DeLaSucursal(r *web.Request) (models.Sucursal, Reporte, *web.Response) {
	if err := auth.Authorize(r, models.Can("reporte.list")); err != nil {
		return models.Sucursal{}, Reporte{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, Reporte{}, fail
	}
	periodo, fail := Leer(r)
	if fail != nil {
		return sucursal, Reporte{}, fail
	}

	rep, err := Generar(r, sucursal.ID, periodo)
	if err != nil {
		return sucursal, rep, web.Fail(err)
	}

	return sucursal, rep, nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reporte.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "reportes.show")
}

func Show(r *web.Request) *web.Response {
	sucursal, rep, fail := DeLaSucursal(r)
	if fail != nil {
		return fail
	}

	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}
	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Reportes/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"reporte":    rep,
		"hoy":        models.Ahora().Format(dia),
	})
}
