package mermas

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
)

const dia = "2006-01-02"

// Filtros del listado y del reporte: por defecto, los últimos 30 días.
type Filtros struct {
	Desde  string `json:"desde"`
	Hasta  string `json:"hasta"`
	Motivo string `json:"motivo"`
	Insumo int64  `json:"insumo"`
}

func (f Filtros) rango() (time.Time, time.Time) {
	desde, _ := time.ParseInLocation(dia, f.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, f.Hasta, models.Lima)

	return desde, hasta.AddDate(0, 0, 1)
}

// LeerFiltros toma los filtros de la URL, con fechas válidas y desde no después de hasta.
func LeerFiltros(r *web.Request) Filtros {
	hoy := date.Of(models.Ahora())
	filtros := Filtros{Desde: hoy.AddDays(-29).String(), Hasta: hoy.String()}
	_ = r.QueryInto(&filtros)
	if _, err := time.Parse(dia, filtros.Desde); err != nil {
		filtros.Desde = hoy.AddDays(-29).String()
	}
	if _, err := time.Parse(dia, filtros.Hasta); err != nil || filtros.Hasta < filtros.Desde {
		filtros.Hasta = max(filtros.Desde, hoy.String())
	}
	if !slices.Contains(models.MotivosMerma, filtros.Motivo) {
		filtros.Motivo = ""
	}

	return filtros
}

// filtrar deja las mermas de esas sucursales que cumplen los filtros; col antepone la tabla.
func filtrar(q *db.Query, sucursales []int64, f Filtros, col string) *db.Query {
	desde, hasta := f.rango()
	q = q.WhereIn(col+"sucursal_id", sucursales).WhereGe(col+"created_at", desde).WhereLt(col+"created_at", hasta)
	if f.Motivo != "" {
		q = q.WhereEq(col+"motivo", f.Motivo)
	}
	if f.Insumo > 0 {
		q = q.WhereIn(col+"id", db.Table("merma_items").Select("merma_id").WhereEq("insumo_id", f.Insumo))
	}

	return q
}

// Listado trae las mermas de la sucursal según los filtros (las 1000 últimas).
func Listado(ctx context.Context, sucursalID int64, f Filtros) ([]models.Merma, error) {
	desde, hasta := f.rango()
	consulta := model.Query[models.Merma]().
		WhereEq("sucursal_id", sucursalID).WhereGe("created_at", desde).WhereLt("created_at", hasta).
		With("user", "lote", "items.insumo").
		OrderByDesc("id").Limit(1000)
	if f.Motivo != "" {
		consulta = consulta.WhereEq("motivo", f.Motivo)
	}
	if f.Insumo > 0 {
		consulta = consulta.WhereIn("id", db.Table("merma_items").Select("merma_id").WhereEq("insumo_id", f.Insumo))
	}

	return consulta.Get(ctx)
}

type PorMotivo struct {
	Motivo string          `json:"motivo"`
	Veces  int64           `json:"veces"`
	Costo  numeric.Decimal `json:"costo"`
}

type PorInsumo struct {
	InsumoID int64           `json:"insumo_id"`
	Nombre   string          `json:"nombre"`
	Unidad   string          `json:"unidad"`
	Cantidad numeric.Decimal `json:"cantidad"`
	Costo    numeric.Decimal `json:"costo"`
}

type PorSucursal struct {
	SucursalID int64           `json:"sucursal_id"`
	Nombre     string          `json:"nombre"`
	Veces      int64           `json:"veces"`
	Costo      numeric.Decimal `json:"costo"`
}

// Reporte es lo perdido en el periodo agrupado por motivo, por insumo y por sucursal, del más caro al
// más barato. Un plato cuenta en cada insumo de su receta.
type Reporte struct {
	Total       numeric.Decimal `json:"total"`
	Veces       int64           `json:"veces"`
	PorMotivo   []PorMotivo     `json:"por_motivo"`
	PorInsumo   []PorInsumo     `json:"por_insumo"`
	PorSucursal []PorSucursal   `json:"por_sucursal"`
}

func Reportar(ctx context.Context, sucursales []int64, f Filtros) (Reporte, error) {
	reporte := Reporte{PorMotivo: []PorMotivo{}, PorInsumo: []PorInsumo{}, PorSucursal: []PorSucursal{}}
	if len(sucursales) == 0 {
		return reporte, nil
	}
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			reporte.PorMotivo, err = filtrar(db.Table("mermas"), sucursales, f, "").
				Select("motivo").SelectRaw("count(*) as veces, sum(costo) as costo").
				GroupBy("motivo").OrderByRaw("sum(costo) desc").Get[PorMotivo](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			q := filtrar(db.Table("merma_items as mi").Join("mermas as m", "m.id", "=", "mi.merma_id"), sucursales, f, "m.").
				Join("insumos as i", "i.id", "=", "mi.insumo_id").
				Select("mi.insumo_id", "i.nombre", "i.unidad").SelectRaw("sum(mi.cantidad) as cantidad, sum(mi.costo) as costo").
				GroupBy("mi.insumo_id", "i.nombre", "i.unidad").OrderByRaw("sum(mi.costo) desc")
			if f.Insumo > 0 {
				q = q.WhereEq("mi.insumo_id", f.Insumo)
			}
			reporte.PorInsumo, err = q.Get[PorInsumo](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			reporte.PorSucursal, err = filtrar(db.Table("mermas as m"), sucursales, f, "m.").
				Join("sucursales as s", "s.id", "=", "m.sucursal_id").
				Select("m.sucursal_id", "s.nombre").SelectRaw("count(*) as veces, sum(m.costo) as costo").
				GroupBy("m.sucursal_id", "s.nombre").OrderByRaw("sum(m.costo) desc").Get[PorSucursal](ctx)
			return err
		},
	)
	for _, m := range reporte.PorMotivo {
		reporte.Total = reporte.Total.Add(m.Costo)
		reporte.Veces += m.Veces
	}
	reporte.Total = reporte.Total.Round(2)

	return reporte, err
}

// Visibles son las sucursales cuyas mermas ve el usuario: la suya si tiene una fija, si no todas o
// la pedida.
func Visibles(ctx context.Context, user *models.User, pedida int64) ([]int64, error) {
	if user.SucursalID != nil {
		return []int64{*user.SucursalID}, nil
	}
	if pedida > 0 {
		return []int64{pedida}, nil
	}

	return db.Table("sucursales").OrderBy("id").Pluck[int64](ctx, "id")
}

// Index lleva a las mermas de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("merma.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "mermas.show")
}

// Listar autoriza y trae las mermas de la sucursal de la ruta con sus filtros; lo comparten la web y
// la API.
func Listar(r *web.Request) (models.Sucursal, Filtros, []models.Merma, *web.Response) {
	if err := auth.Authorize(r, models.Can("merma.list")); err != nil {
		return models.Sucursal{}, Filtros{}, nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, Filtros{}, nil, fail
	}
	filtros := LeerFiltros(r)
	mermas, err := Listado(r, sucursal.ID, filtros)
	if err != nil {
		return sucursal, filtros, nil, web.Fail(err)
	}

	return sucursal, filtros, mermas, nil
}

func Show(r *web.Request) *web.Response {
	sucursal, filtros, lista, fail := Listar(r)
	if fail != nil {
		return fail
	}

	var (
		sucursales []models.Sucursal
		reporte    Reporte
		todas      Reporte
		insumos    []models.Insumo
		productos  []models.Producto
		lotes      []models.InsumoLote
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			if err != nil {
				return err
			}
			ids := make([]int64, len(sucursales))
			for i, s := range sucursales {
				ids[i] = s.ID
			}
			todas, err = Reportar(ctx, ids, filtros)
			return err
		},
		func(ctx context.Context) (err error) {
			reporte, err = Reportar(ctx, []int64{sucursal.ID}, filtros)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().
				WhereIn("id", db.Table("insumo_stocks").Select("insumo_id").WhereEq("sucursal_id", sucursal.ID).WhereGt("cantidad", 0)).
				OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			productos, err = model.Query[models.Producto]().WhereEq("sucursal_id", sucursal.ID).
				WhereIn("id", db.Table("recetas").Select("producto_id")).
				OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			lotes, err = model.Query[models.InsumoLote]().WhereEq("sucursal_id", sucursal.ID).WhereGt("cantidad", 0).
				OrderByRaw("vence_en is null, vence_en, id").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}
	reporte.PorSucursal = todas.PorSucursal

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Mermas/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"filtros":    filtros,
		"mermas":     lista,
		"reporte":    reporte,
		"insumos":    insumos,
		"productos":  productos,
		"lotes":      lotes,
		"motivos":    models.MotivosMerma,
	})
}
