package dashboard

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/reportes"
	"app/handlers/sucursalactiva"
	"app/models"
)

// Los rangos que se eligen arriba de los tableros; el de por defecto es la última semana.
var rangos = map[string]int{"hoy": 1, "7d": 7, "30d": 30}

// Tablero es lo que muestran los gráficos de Inicio: el reporte del periodo, cómo le fue al periodo
// anterior del mismo largo (para la variación) y cómo está el local ahora mismo.
type Tablero struct {
	Sucursal string           `json:"sucursal"`
	Rango    string           `json:"rango"`
	Reporte  reportes.Reporte `json:"reporte"`
	Antes    reportes.Ventas  `json:"antes"`
	Ahora    Ahora            `json:"ahora"`
}

// Ahora es el pulso del local: mesas, pedidos abiertos y lo que hay en cocina.
type Ahora struct {
	Mesas   map[string]int `json:"mesas"`
	Pedidos map[string]int `json:"pedidos"`
	Cocina  map[string]int `json:"cocina"`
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
	rango, actual, previo := periodoDe(r.URL.Query().Get("rango"), models.Ahora())
	t.Rango = rango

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
			antes, err := reportes.PorSucursal(ctx, []int64{id}, previo)
			t.Antes = antes[id]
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
