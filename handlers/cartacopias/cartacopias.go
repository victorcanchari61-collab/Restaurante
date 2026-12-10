// Package cartacopias copia la carta de una sucursal a otra: categorías, estaciones, productos con
// sus precios y sus recetas. Lo que ya existe en la sucursal destino (mismo nombre) se respeta, y los
// insumos de las recetas copiadas quedan asignados al destino.
package cartacopias

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/areas"
	"app/models"
	"app/reglas"
)

type CopiaForm struct {
	OrigenID int64 `json:"origen_id"`
}

func (f *CopiaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrigenID, reglas.Requerido,
			model.Exists[models.Sucursal]().Message("Esa sucursal no existe."),
		).Label("sucursal de origen").Invalid(reglas.NoEsNumero),
	)
}

// Copia cuenta lo que se agregó a la carta destino y los productos que ya tenía.
type Copia struct {
	Categorias int `json:"categorias"`
	Estaciones int `json:"estaciones"`
	Productos  int `json:"productos"`
	Recetas    int `json:"recetas"`
	Omitidos   int `json:"omitidos"`
}

// Copiar trae a la sucursal de la ruta la carta de otra que el usuario también puede ver; lo
// comparten la web y la API.
func Copiar(r *web.Request) (models.Sucursal, Copia, *web.Response) {
	var copia Copia
	if err := auth.Authorize(r, models.Can("producto.copiar")); err != nil {
		return models.Sucursal{}, copia, web.Fail(err)
	}

	destino, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return destino, copia, fail
	}

	form, err := r.Validate[CopiaForm]()
	if err != nil {
		return destino, copia, web.Fail(err)
	}
	if form.OrigenID == destino.ID {
		return destino, copia, web.Invalid("origen_id", "Elige otra sucursal: esta es la que recibe la carta.")
	}
	if !models.CurrentUser(r).EnSucursal(form.OrigenID) {
		return destino, copia, web.Invalid("origen_id", "No puedes copiar la carta de esa sucursal.")
	}

	err = db.Transaction(r, func(ctx context.Context) (err error) {
		copia, err = CopiarCarta(ctx, form.OrigenID, destino.ID)
		return err
	})
	if err != nil {
		return destino, copia, web.Fail(err)
	}

	return destino, copia, nil
}

// CopiarCarta copia la carta de una sucursal a otra; debe correr en una transacción.
func CopiarCarta(ctx context.Context, origenID, destinoID int64) (Copia, error) {
	var copia Copia

	estaciones, nuevas, err := copiarEstaciones(ctx, origenID, destinoID)
	if err != nil {
		return copia, err
	}
	copia.Estaciones = nuevas

	categorias, nuevas, err := copiarCategorias(ctx, origenID, destinoID)
	if err != nil {
		return copia, err
	}
	copia.Categorias = nuevas

	productos, err := model.Query[models.Producto]().WhereEq("sucursal_id", origenID).With("recetas").OrderBy("id").Get(ctx)
	if err != nil {
		return copia, err
	}
	existentes, err := productosDe(ctx, destinoID)
	if err != nil {
		return copia, err
	}

	for _, p := range productos {
		if existentes[clave(p.Nombre)] {
			copia.Omitidos++
			continue
		}

		nuevo := models.Producto{
			SucursalID:  destinoID,
			CategoriaID: categorias[p.CategoriaID],
			Nombre:      p.Nombre,
			Descripcion: p.Descripcion,
			Precio:      p.Precio,
			Activo:      p.Activo,
		}
		if p.EstacionID != nil {
			nuevo.EstacionID = new(estaciones[*p.EstacionID])
		}
		if err := model.Create(ctx, &nuevo); err != nil {
			return copia, err
		}
		existentes[clave(p.Nombre)] = true
		copia.Productos++

		if len(p.Recetas) == 0 {
			continue
		}
		recetas := make([]models.Receta, len(p.Recetas))
		insumos := make([]int64, len(p.Recetas))
		for i, r := range p.Recetas {
			recetas[i] = models.Receta{ProductoID: nuevo.ID, InsumoID: r.InsumoID, Cantidad: r.Cantidad}
			insumos[i] = r.InsumoID
		}
		if err := model.CreateMany(ctx, recetas); err != nil {
			return copia, err
		}
		if err := catalogo.Insumos.Asignar(ctx, destinoID, insumos...); err != nil {
			return copia, err
		}
		copia.Recetas++
	}

	return copia, nil
}

// copiarEstaciones crea en el destino las estaciones que le faltan y devuelve, por cada estación
// del origen, la del destino que le corresponde.
func copiarEstaciones(ctx context.Context, origenID, destinoID int64) (map[int64]int64, int, error) {
	origen, err := model.Query[models.Estacion]().WhereEq("sucursal_id", origenID).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	destino, err := model.Query[models.Estacion]().WhereEq("sucursal_id", destinoID).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	porNombre := map[string]int64{}
	for _, e := range destino {
		porNombre[clave(e.Nombre)] = e.ID
	}

	equivale := map[int64]int64{}
	nuevas := 0
	for _, e := range origen {
		id, ok := porNombre[clave(e.Nombre)]
		if !ok {
			nueva := models.Estacion{SucursalID: destinoID, Nombre: e.Nombre, Activo: e.Activo}
			if err := model.Create(ctx, &nueva); err != nil {
				return nil, 0, err
			}
			id = nueva.ID
			porNombre[clave(e.Nombre)] = id
			nuevas++
		}
		equivale[e.ID] = id
	}

	return equivale, nuevas, nil
}

// copiarCategorias hace lo mismo con las categorías, con su orden en la carta.
func copiarCategorias(ctx context.Context, origenID, destinoID int64) (map[int64]int64, int, error) {
	origen, err := model.Query[models.Categoria]().WhereEq("sucursal_id", origenID).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	destino, err := model.Query[models.Categoria]().WhereEq("sucursal_id", destinoID).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	porNombre := map[string]int64{}
	for _, c := range destino {
		porNombre[clave(c.Nombre)] = c.ID
	}

	equivale := map[int64]int64{}
	nuevas := 0
	for _, c := range origen {
		id, ok := porNombre[clave(c.Nombre)]
		if !ok {
			nueva := models.Categoria{SucursalID: destinoID, Nombre: c.Nombre, Orden: c.Orden, Activo: c.Activo}
			if err := model.Create(ctx, &nueva); err != nil {
				return nil, 0, err
			}
			id = nueva.ID
			porNombre[clave(c.Nombre)] = id
			nuevas++
		}
		equivale[c.ID] = id
	}

	return equivale, nuevas, nil
}

// productosDe son los nombres de los productos que ya tiene la sucursal.
func productosDe(ctx context.Context, sucursalID int64) (map[string]bool, error) {
	lista, err := db.Table("productos").WhereEq("sucursal_id", sucursalID).Pluck[string](ctx, "nombre")
	if err != nil {
		return nil, err
	}
	vistos := make(map[string]bool, len(lista))
	for _, n := range lista {
		vistos[clave(n)] = true
	}

	return vistos, nil
}

// clave compara nombres como lo hace el índice único de la base: sin mayúsculas ni espacios de más.
func clave(nombre string) string {
	return strings.ToLower(strings.TrimSpace(nombre))
}

func Store(r *web.Request) *web.Response {
	destino, copia, fail := Copiar(r)
	if fail != nil {
		return fail
	}

	mensaje := fmt.Sprintf("Carta copiada: %d productos, %d categorías, %d estaciones y %d recetas",
		copia.Productos, copia.Categorias, copia.Estaciones, copia.Recetas)
	if copia.Omitidos > 0 {
		mensaje += fmt.Sprintf(" (%d productos ya existían)", copia.Omitidos)
	}
	inertia.Flash(r, "toast", mensaje)

	return web.RedirectRoute("productos.show", "sucursal", destino.ID)
}
