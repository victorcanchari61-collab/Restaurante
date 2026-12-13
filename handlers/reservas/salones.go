package reservas

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// SalonDelDia es un salón privado con lo que lo ocupa ese día: sus reservas y las de sus mesas.
type SalonDelDia struct {
	models.Area
	Reservas []models.Reserva `json:"reservas"`
}

// Salones lista los salones privados activos de la sucursal (con el área que los agrupa y sus
// mesas) y las reservas que los ocupan en la fecha, para ver qué horas quedan libres.
func Salones(ctx context.Context, sucursalID int64, fecha date.Date) ([]SalonDelDia, error) {
	salones, err := model.Query[models.Area]().
		WhereEq("sucursal_id", sucursalID).WhereEq("privado", true).WhereEq("activo", true).
		With("padre", "mesas").OrderBy("orden").OrderBy("nombre").Get(ctx)
	if err != nil || len(salones) == 0 {
		return []SalonDelDia{}, err
	}

	reservas, err := model.Query[models.Reserva]().
		WhereEq("sucursal_id", sucursalID).WhereEq("fecha", fecha.String()).
		WhereIn("estado", models.ReservasQueOcupan).
		WhereRaw("(area_id is not null or mesa_id is not null)").
		With("mesa", "categoria").OrderBy("hora").Get(ctx)
	if err != nil {
		return nil, err
	}

	dia := make([]SalonDelDia, len(salones))
	porArea := map[int64]int{}
	for i, s := range salones {
		dia[i] = SalonDelDia{Area: s, Reservas: []models.Reserva{}}
		porArea[s.ID] = i
	}
	for _, r := range reservas {
		areaID := r.AreaID
		if areaID == nil && r.Mesa != nil {
			areaID = &r.Mesa.AreaID
		}
		if i, ok := porArea[deref(areaID)]; ok {
			dia[i].Reservas = append(dia[i].Reservas, r)
		}
	}

	return dia, nil
}

func deref(id *int64) int64 {
	if id == nil {
		return 0
	}

	return *id
}

// Cifras cuenta reservas (sin las canceladas) y sus personas.
type Cifras struct {
	Reservas int `json:"reservas"`
	Personas int `json:"personas"`
}

type CategoriaConCifras struct {
	models.ReservaCategoria
	Cifras
}

// Resumen son las categorías de reserva con lo que juntó cada una en el periodo.
type Resumen struct {
	Desde        date.Date            `json:"desde"`
	Hasta        date.Date            `json:"hasta"`
	Categorias   []CategoriaConCifras `json:"categorias"`
	SinCategoria Cifras               `json:"sin_categoria"`
}

// PorCategoria cuenta las reservas de la sucursal en el periodo por categoría.
func PorCategoria(ctx context.Context, sucursalID int64, desde, hasta date.Date) (Resumen, error) {
	resumen := Resumen{Desde: desde, Hasta: hasta, Categorias: []CategoriaConCifras{}}
	categorias, err := model.Query[models.ReservaCategoria]().OrderBy("nombre").Get(ctx)
	if err != nil {
		return resumen, err
	}

	type fila struct {
		CategoriaID *int64
		Reservas    int
		Personas    int
	}
	filas, err := db.Table("reservas").Select("categoria_id").
		SelectRaw("count(*) as reservas, coalesce(sum(personas), 0) as personas").
		WhereEq("sucursal_id", sucursalID).
		WhereGe("fecha", desde.String()).WhereLe("fecha", hasta.String()).
		WhereNe("estado", models.ReservaCancelada).
		GroupBy("categoria_id").Get[fila](ctx)
	if err != nil {
		return resumen, err
	}

	porCategoria := map[int64]Cifras{}
	for _, f := range filas {
		if f.CategoriaID == nil {
			resumen.SinCategoria = Cifras{f.Reservas, f.Personas}
			continue
		}
		porCategoria[*f.CategoriaID] = Cifras{f.Reservas, f.Personas}
	}
	for _, c := range categorias {
		resumen.Categorias = append(resumen.Categorias, CategoriaConCifras{c, porCategoria[c.ID]})
	}

	return resumen, nil
}
