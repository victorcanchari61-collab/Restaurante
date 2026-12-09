// Package stock muestra cuánto hay de cada insumo en una sucursal y su kardex.
package stock

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
)

// Fila es un insumo con lo que hay de él en la sucursal y cuánto vale eso al costo.
type Fila struct {
	models.Insumo
	Cantidad numeric.Decimal `json:"cantidad"`
	Valor    numeric.Decimal `json:"valor"`
}

type Filtro struct {
	Insumo int64 `json:"insumo"`
}

// DeSucursal lista los insumos activos (y los inactivos que aún tienen stock) con su saldo en la sucursal.
func DeSucursal(ctx context.Context, sucursalID int64) ([]Fila, error) {
	var (
		insumos []models.Insumo
		stocks  []models.InsumoStock
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			stocks, err = model.Query[models.InsumoStock]().WhereEq("sucursal_id", sucursalID).Get(ctx)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	saldo := map[int64]numeric.Decimal{}
	for _, s := range stocks {
		saldo[s.InsumoID] = s.Cantidad
	}
	filas := make([]Fila, 0, len(insumos))
	for _, i := range insumos {
		cantidad := saldo[i.ID]
		if !i.Activo && cantidad.IsZero() {
			continue
		}
		filas = append(filas, Fila{Insumo: i, Cantidad: cantidad, Valor: cantidad.Mul(i.Costo).Round(2)})
	}

	return filas, nil
}

// Kardex trae los últimos movimientos de la sucursal, de un insumo si se pide.
func Kardex(ctx context.Context, sucursalID, insumoID int64) ([]models.InventarioMovimiento, error) {
	consulta := model.Query[models.InventarioMovimiento]().
		WhereEq("sucursal_id", sucursalID).
		With("insumo", "user").
		OrderByDesc("id").
		Limit(300)
	if insumoID > 0 {
		consulta = consulta.WhereEq("insumo_id", insumoID)
	}

	return consulta.Get(ctx)
}

// Lotes trae los lotes de la sucursal que aún tienen algo, del que vence antes al que no vence.
func Lotes(ctx context.Context, sucursalID int64) ([]models.InsumoLote, error) {
	return model.Query[models.InsumoLote]().
		WhereEq("sucursal_id", sucursalID).
		WhereGt("cantidad", 0).
		With("insumo").
		OrderByRaw("vence_en is null, vence_en, id").
		Get(ctx)
}

// Index lleva al stock de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("stock.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "stock.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("stock.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var filtro Filtro
	if err := r.QueryInto(&filtro); err != nil {
		return web.Fail(err)
	}

	var (
		filas       []Fila
		movimientos []models.InventarioMovimiento
		lotes       []models.InsumoLote
		sucursales  []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			filas, err = DeSucursal(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			movimientos, err = Kardex(ctx, sucursal.ID, filtro.Insumo)
			return err
		},
		func(ctx context.Context) (err error) {
			lotes, err = Lotes(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Stock/Index", inertia.Props{
		"sucursal":    sucursal,
		"sucursales":  sucursales,
		"insumos":     filas,
		"movimientos": movimientos,
		"lotes":       lotes,
		"hoy":         models.Ahora().Format("2006-01-02"),
		"por_vencer":  models.DiasPorVencer,
		"filtro":      filtro,
	})
}
