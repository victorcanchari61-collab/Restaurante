package dashboard

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/reportes"
	"app/handlers/sucursalactiva"
	"app/models"
)

// Los rangos que se eligen arriba de los tableros; el de por defecto es la última semana.
var rangos = map[string]int{"hoy": 1, "7d": 7, "30d": 30}

// Tablero es lo que muestran los dashboards: el reporte del periodo, cómo le fue al periodo
// anterior del mismo largo (para la variación y la curva de comparación), la meta del mes y cómo
// está el local ahora mismo.
type Tablero struct {
	Sucursal  string           `json:"sucursal"`
	Rango     string           `json:"rango"`
	Reporte   reportes.Reporte `json:"reporte"`
	Ventas    reportes.Ventas  `json:"ventas"`
	Antes     reportes.Ventas  `json:"antes"`
	AntesDias []reportes.Dia   `json:"antes_dias"`
	Meta      *Meta            `json:"meta"`
	Ahora     Ahora            `json:"ahora"`
}

// Meta es la meta de ventas del mes en curso y lo vendido en él hasta hoy.
type Meta struct {
	Mes     string          `json:"mes"`
	Monto   numeric.Decimal `json:"monto"`
	Vendido numeric.Decimal `json:"vendido"`
}

// Ahora es el pulso del local: mesas, pedidos abiertos, cocina, personal, stock y reservas de hoy.
type Ahora struct {
	Mesas     map[string]int `json:"mesas"`
	Pedidos   map[string]int `json:"pedidos"`
	Cocina    map[string]int `json:"cocina"`
	Plano     []MesaAhora    `json:"plano"`
	Abiertos  []Abierto      `json:"abiertos"`
	Personal  Personal       `json:"personal"`
	StockBajo []StockBajo    `json:"stock_bajo"`
	Reservas  []ReservaHoy   `json:"reservas"`
}

type MesaAhora struct {
	Numero    string `json:"numero"`
	Estado    string `json:"estado"`
	Area      string `json:"area"`
	Capacidad int    `json:"capacidad"`
}

// Abierto es un pedido sin cobrar; Desde dice cuánto lleva esperando.
type Abierto struct {
	ID     int64           `json:"id"`
	Tipo   string          `json:"tipo"`
	Mesa   *string         `json:"mesa"`
	Total  numeric.Decimal `json:"total"`
	Desde  time.Time       `json:"desde"`
	Platos int             `json:"platos"`
}

// Personal cuenta a los empleados activos de la sucursal y cómo va su asistencia de hoy.
type Personal struct {
	Activos   int `json:"activos"`
	Presentes int `json:"presentes"`
	Salieron  int `json:"salieron"`
}

type StockBajo struct {
	Nombre   string          `json:"nombre"`
	Unidad   string          `json:"unidad"`
	Cantidad numeric.Decimal `json:"cantidad"`
	Minimo   numeric.Decimal `json:"minimo"`
}

type ReservaHoy struct {
	Nombre   string `json:"nombre"`
	Hora     string `json:"hora"`
	Personas int    `json:"personas"`
	Estado   string `json:"estado"`
}

func periodoDe(rango string, hoy time.Time) (string, reportes.Periodo, reportes.Periodo) {
	dias, ok := rangos[rango]
	if !ok {
		rango, dias = "7d", 7
	}
	const dia = "2006-01-02"
	desde := hoy.AddDate(0, 0, 1-dias)
	actual := reportes.Periodo{Desde: desde.Format(dia), Hasta: hoy.Format(dia)}
	previo := reportes.Periodo{Desde: desde.AddDate(0, 0, -dias).Format(dia), Hasta: desde.AddDate(0, 0, -1).Format(dia)}

	return rango, actual, previo
}

// tablero arma los gráficos de la sucursal elegida; nil si no hay sucursal a la vista.
func tablero(r *web.Request) (*Tablero, error) {
	disponibles, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return nil, err
	}
	id := sucursalactiva.Elegida(r, disponibles)
	if id == 0 {
		return nil, nil
	}

	t := &Tablero{Ahora: Ahora{Mesas: map[string]int{}, Pedidos: map[string]int{}, Cocina: map[string]int{}}}
	for _, s := range disponibles {
		if s.ID == id {
			t.Sucursal = s.Nombre
		}
	}
	ahora := models.Ahora()
	rango, actual, previo := periodoDe(r.URL.Query().Get("rango"), ahora)
	t.Rango = rango
	hoy := ahora.Format("2006-01-02")
	mes := reportes.Periodo{Desde: ahora.Format("2006-01") + "-01", Hasta: hoy}

	type cuenta struct {
		Clave    string
		Cantidad int
	}
	var mesas, pedidos, cocina []cuenta
	err = task.Run(r,
		func(ctx context.Context) (err error) {
			t.Reporte, err = reportes.Generar(ctx, id, actual)
			return err
		},
		func(ctx context.Context) error {
			ventas, err := reportes.PorSucursal(ctx, []int64{id}, actual)
			t.Ventas = ventas[id]
			return err
		},
		func(ctx context.Context) error {
			antes, err := reportes.PorSucursal(ctx, []int64{id}, previo)
			t.Antes = antes[id]
			return err
		},
		func(ctx context.Context) error {
			antes, err := reportes.Generar(ctx, id, previo)
			t.AntesDias = antes.PorDia
			return err
		},
		func(ctx context.Context) error {
			meta, err := model.Query[models.MetaVenta]().
				WhereEq("sucursal_id", id).WhereEq("mes", ahora.Format("2006-01")).First(ctx)
			if db.IsNotFound(err) {
				return nil
			}
			if err != nil {
				return err
			}
			vendido, err := reportes.PorSucursal(ctx, []int64{id}, mes)
			t.Meta = &Meta{Mes: meta.Mes, Monto: meta.Monto, Vendido: vendido[id].Vendido}
			return err
		},
		func(ctx context.Context) (err error) {
			t.Ahora.Plano, err = db.Table("mesas as m").Join("areas as a", "a.id", "=", "m.area_id").
				Select("m.numero", "m.estado", "m.capacidad").SelectRaw("a.nombre as area").
				WhereEq("a.sucursal_id", id).WhereNull("m.unida_a").
				OrderBy("a.id").OrderBy("m.id").Limit(80).Get[MesaAhora](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			t.Ahora.Abiertos, err = db.Table("pedidos as p").LeftJoin("mesas as m", "m.id", "=", "p.mesa_id").
				Select("p.id", "p.tipo", "p.total").SelectRaw("m.numero as mesa, p.created_at as desde").
				SelectRaw("(select coalesce(sum(i.cantidad), 0) from pedido_items i where i.pedido_id = p.id) as platos").
				WhereEq("p.sucursal_id", id).WhereIn("p.estado", []string{models.PedidoAbierto, models.PedidoPorCobrar}).
				OrderBy("p.created_at").Limit(6).Get[Abierto](ctx)
			return err
		},
		func(ctx context.Context) error {
			activos, err := db.Table("empleados").WhereEq("sucursal_id", id).WhereEq("activo", true).Count(ctx)
			if err != nil {
				return err
			}
			marcas, err := model.Query[models.Asistencia]().WhereEq("sucursal_id", id).WhereEq("fecha", hoy).Get(ctx)
			t.Ahora.Personal.Activos = int(activos)
			for _, m := range marcas {
				if m.Salida == nil {
					t.Ahora.Personal.Presentes++
				} else {
					t.Ahora.Personal.Salieron++
				}
			}
			return err
		},
		func(ctx context.Context) (err error) {
			t.Ahora.StockBajo, err = db.Table("insumo_stocks as s").Join("insumos as i", "i.id", "=", "s.insumo_id").
				Select("i.nombre", "i.unidad").SelectRaw("s.cantidad as cantidad, i.stock_minimo as minimo").
				WhereEq("s.sucursal_id", id).WhereEq("i.activo", true).
				WhereRaw("i.stock_minimo > 0 and s.cantidad <= i.stock_minimo").
				OrderByRaw("s.cantidad / i.stock_minimo").Limit(6).Get[StockBajo](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			t.Ahora.Reservas, err = db.Table("reservas").Select("nombre", "hora", "personas", "estado").
				WhereEq("sucursal_id", id).WhereEq("fecha", hoy).
				WhereIn("estado", []string{models.ReservaPendiente, models.ReservaConfirmada, models.ReservaSentada}).
				OrderBy("hora").Limit(8).Get[ReservaHoy](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			mesas, err = db.Table("mesas as m").Join("areas as a", "a.id", "=", "m.area_id").
				Select("m.estado as clave").SelectRaw("count(*) as cantidad").
				WhereEq("a.sucursal_id", id).WhereNull("m.unida_a").GroupBy("m.estado").Get[cuenta](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			pedidos, err = db.Table("pedidos").Select("tipo as clave").SelectRaw("count(*) as cantidad").
				WhereEq("sucursal_id", id).WhereIn("estado", []string{models.PedidoAbierto, models.PedidoPorCobrar}).
				GroupBy("tipo").Get[cuenta](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			cocina, err = db.Table("pedido_items as i").Join("pedidos as p", "p.id", "=", "i.pedido_id").
				Select("i.estado as clave").SelectRaw("sum(i.cantidad) as cantidad").
				WhereEq("p.sucursal_id", id).WhereIn("p.estado", []string{models.PedidoAbierto, models.PedidoPorCobrar}).
				WhereIn("i.estado", []string{models.ItemEnviado, models.ItemPreparando, models.ItemListo}).
				GroupBy("i.estado").Get[cuenta](ctx)
			return err
		},
	)
	if err != nil {
		return nil, err
	}
	for _, c := range mesas {
		t.Ahora.Mesas[c.Clave] = c.Cantidad
	}
	for _, c := range pedidos {
		t.Ahora.Pedidos[c.Clave] = c.Cantidad
	}
	for _, c := range cocina {
		t.Ahora.Cocina[c.Clave] = c.Cantidad
	}

	return t, nil
}
