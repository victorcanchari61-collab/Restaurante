package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type mesaDemo struct {
	numero    string
	capacidad int
	forma     string
	x, y      int
}

// Tres pisos con sus mesas ya ubicadas en el plano, para probar el salón.
var pisosDemo = []struct {
	nombre string
	mesas  []mesaDemo
}{
	{"Primer piso", []mesaDemo{
		{"1", 4, models.FormaCuadrada, 60, 40}, {"2", 4, models.FormaCuadrada, 200, 40},
		{"3", 4, models.FormaCuadrada, 340, 40}, {"4", 6, models.FormaRectangular, 500, 40},
		{"5", 8, models.FormaRectangular, 740, 40},
		{"6", 2, models.FormaRedonda, 60, 240}, {"7", 2, models.FormaRedonda, 200, 240},
		{"8", 4, models.FormaRedonda, 340, 240}, {"9", 4, models.FormaCuadrada, 500, 240},
		{"10", 4, models.FormaCuadrada, 640, 240},
		{"11", 6, models.FormaRectangular, 60, 450}, {"12", 6, models.FormaRectangular, 300, 450},
		{"13", 2, models.FormaCuadrada, 560, 450}, {"14", 2, models.FormaCuadrada, 700, 450},
		{"15", 6, models.FormaRedonda, 850, 450},
	}},
	{"Segundo piso", []mesaDemo{
		{"21", 8, models.FormaRectangular, 60, 40}, {"22", 8, models.FormaRectangular, 300, 40},
		{"23", 6, models.FormaRedonda, 560, 40}, {"24", 6, models.FormaRedonda, 720, 40},
		{"25", 4, models.FormaCuadrada, 60, 260}, {"26", 4, models.FormaCuadrada, 200, 260},
		{"27", 4, models.FormaCuadrada, 340, 260}, {"28", 10, models.FormaRectangular, 540, 260},
		{"29", 4, models.FormaRedonda, 60, 470}, {"30", 4, models.FormaRedonda, 200, 470},
		{"31", 2, models.FormaCuadrada, 400, 470}, {"32", 2, models.FormaCuadrada, 540, 470},
	}},
	{"Terraza", []mesaDemo{
		{"T1", 2, models.FormaRedonda, 60, 60}, {"T2", 2, models.FormaRedonda, 200, 60},
		{"T3", 2, models.FormaRedonda, 340, 60}, {"T4", 4, models.FormaRedonda, 480, 60},
		{"T5", 4, models.FormaCuadrada, 60, 320}, {"T6", 4, models.FormaCuadrada, 200, 320},
		{"T7", 6, models.FormaRectangular, 380, 320}, {"T8", 8, models.FormaRectangular, 640, 320},
	}},
}

type platoDemo struct {
	nombre string
	precio string
}

// Una carta corta de ejemplo: cada sucursal tiene la suya, con sus categorías y estaciones.
var cartaDemo = []struct {
	categoria string
	estacion  string
	platos    []platoDemo
}{
	{"Entradas", "Cocina fría", []platoDemo{{"Ceviche clásico", "32.00"}, {"Causa limeña", "18.00"}}},
	{"Fondos", "Cocina caliente", []platoDemo{{"Lomo saltado", "38.00"}, {"Ají de gallina", "28.00"}}},
	{"Bebidas", "Bar", []platoDemo{{"Chicha morada", "8.00"}, {"Pisco sour", "22.00"}}},
}

// Mesas de ejemplo que empiezan reservadas, y un grupo de mesas juntas (la principal primero).
var (
	reservadasDemo = []string{"9", "24", "T4"}
	juntasDemo     = []string{"25", "26"}
)

// salon llena la primera sucursal con tres pisos de mesas y una carta corta. Se puede correr varias
// veces: actualiza la ubicación de las mesas que ya existen sin tocar su estado, y no cambia los
// platos que ya están en la carta.
func salon(ctx context.Context) error {
	sucursal, err := model.Query[models.Sucursal]().OrderBy("id").First(ctx)
	if err != nil {
		return err
	}

	numeros := map[string]models.Mesa{}
	for orden, piso := range pisosDemo {
		area, _, err := model.UpdateOrCreate[models.Area](ctx,
			db.Values{"sucursal_id": sucursal.ID, "nombre": piso.nombre},
			db.Values{"orden": orden + 1, "activo": true},
		)
		if err != nil {
			return err
		}

		for _, m := range piso.mesas {
			mesa, _, err := model.UpdateOrCreate[models.Mesa](ctx,
				db.Values{"area_id": area.ID, "numero": m.numero},
				db.Values{"capacidad": m.capacidad, "forma": m.forma, "posicion_x": m.x, "posicion_y": m.y},
			)
			if err != nil {
				return err
			}
			numeros[m.numero] = mesa
		}
	}

	for _, numero := range reservadasDemo {
		if mesa := numeros[numero]; mesa.Estado == models.MesaLibre {
			if err := model.Update(ctx, &mesa, db.Values{"estado": models.MesaReservada}); err != nil {
				return err
			}
		}
	}

	principal := numeros[juntasDemo[0]]
	for _, numero := range juntasDemo[1:] {
		if mesa := numeros[numero]; mesa.Estado == models.MesaLibre && principal.Estado == models.MesaLibre {
			if err := model.Update(ctx, &mesa, db.Values{"unida_a": principal.ID}); err != nil {
				return err
			}
		}
	}

	return carta(ctx, sucursal.ID)
}

func carta(ctx context.Context, sucursalID int64) error {
	for orden, seccion := range cartaDemo {
		categoria, _, err := model.FirstOrCreate[models.Categoria](ctx,
			db.Values{"sucursal_id": sucursalID, "nombre": seccion.categoria},
			db.Values{"orden": orden + 1, "activo": true},
		)
		if err != nil {
			return err
		}
		estacion, _, err := model.FirstOrCreate[models.Estacion](ctx,
			db.Values{"sucursal_id": sucursalID, "nombre": seccion.estacion},
			db.Values{"activo": true},
		)
		if err != nil {
			return err
		}

		for _, plato := range seccion.platos {
			_, _, err := model.FirstOrCreate[models.Producto](ctx,
				db.Values{"sucursal_id": sucursalID, "nombre": plato.nombre},
				db.Values{"categoria_id": categoria.ID, "estacion_id": estacion.ID, "precio": plato.precio, "activo": true},
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}
