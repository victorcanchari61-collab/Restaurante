// Package cartacopias copia la carta de una sucursal a otra: categorías, estaciones, grupos de
// modificadores, productos con sus precios (y los de cada canal), horario y recetas, y los combos con
// sus platos. Lo que ya existe en la sucursal destino (mismo nombre) se respeta, y los insumos de las
// recetas y modificadores copiados quedan asignados al destino.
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
	Categorias    int `json:"categorias"`
	Estaciones    int `json:"estaciones"`
	Productos     int `json:"productos"`
	Recetas       int `json:"recetas"`
	Modificadores int `json:"modificadores"`
	Combos        int `json:"combos"`
	Omitidos      int `json:"omitidos"`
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

// CopiarCarta copia la carta de una sucursal a otra; debe correr en una transacción. Cada producto
// nuevo lleva sus precios (también por canal), horario, recetas, grupos de modificadores y, si es
// combo, sus platos.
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

	grupos, nuevas, err := copiarModificadores(ctx, origenID, destinoID)
	if err != nil {
		return copia, err
	}
	copia.Modificadores = nuevas

	productos, err := model.Query[models.Producto]().WhereEq("sucursal_id", origenID).
		With("recetas", "modificadores", "componentes").OrderBy("id").Get(ctx)
	if err != nil {
		return copia, err
	}
	existentes, err := productosDe(ctx, destinoID)
	if err != nil {
		return copia, err
	}

	// equivale lleva cada producto del origen al del destino (copiado o que ya tenía); los combos
	// se arman al final, cuando ya están todos sus platos.
	equivale := map[int64]int64{}
	var combos []models.Producto
	for _, p := range productos {
		if id, ok := existentes[clave(p.Nombre)]; ok {
			equivale[p.ID] = id
			copia.Omitidos++
			continue
		}

		nuevo := models.Producto{
			SucursalID:     destinoID,
			CategoriaID:    categorias[p.CategoriaID],
			Tipo:           p.Tipo,
			Nombre:         p.Nombre,
			Descripcion:    p.Descripcion,
			Precio:         p.Precio,
			PrecioLlevar:   p.PrecioLlevar,
			PrecioDelivery: p.PrecioDelivery,
			PrecioQr:       p.PrecioQr,
			Activo:         p.Activo,
			Dias:           p.Dias,
			HoraDesde:      p.HoraDesde,
			HoraHasta:      p.HoraHasta,
		}
		if p.EstacionID != nil {
			nuevo.EstacionID = new(estaciones[*p.EstacionID])
		}
		if err := model.Create(ctx, &nuevo); err != nil {
			return copia, err
		}
		existentes[clave(p.Nombre)] = nuevo.ID
		equivale[p.ID] = nuevo.ID
		copia.Productos++

		if len(p.Modificadores) > 0 {
			ids := make([]int64, len(p.Modificadores))
			for i, g := range p.Modificadores {
				ids[i] = grupos[g.ID]
			}
			if _, err := model.Sync(ctx, &nuevo, "modificadores", ids); err != nil {
				return copia, err
			}
		}
		if p.EsCombo() && len(p.Componentes) > 0 {
			p.ID = nuevo.ID
			combos = append(combos, p)
		}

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

	for _, combo := range combos {
		componentes := make([]models.ComboComponente, len(combo.Componentes))
		for i, c := range combo.Componentes {
			componentes[i] = models.ComboComponente{
				ComboID: combo.ID, Grupo: c.Grupo, Orden: c.Orden, ProductoID: equivale[c.ProductoID], Extra: c.Extra,
			}
		}
		if err := model.CreateMany(ctx, componentes); err != nil {
			return copia, err
		}
		copia.Combos++
	}

	return copia, nil
}

// copiarModificadores crea en el destino los grupos de modificadores que le faltan, con sus
// opciones (y asigna al destino los insumos que gastan), y devuelve, por cada grupo del origen, el
// del destino que le corresponde. Un grupo que ya existe con ese nombre se respeta tal cual.
func copiarModificadores(ctx context.Context, origenID, destinoID int64) (map[int64]int64, int, error) {
	origen, err := model.Query[models.ModificadorGrupo]().WhereEq("sucursal_id", origenID).With("opciones").Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	destino, err := model.Query[models.ModificadorGrupo]().WhereEq("sucursal_id", destinoID).Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	porNombre := map[string]int64{}
	for _, g := range destino {
		porNombre[clave(g.Nombre)] = g.ID
	}

	equivale := map[int64]int64{}
	nuevos := 0
	for _, g := range origen {
		id, ok := porNombre[clave(g.Nombre)]
		if !ok {
			nuevo := models.ModificadorGrupo{
				SucursalID: destinoID, Nombre: g.Nombre, Minimo: g.Minimo, Maximo: g.Maximo, Obligatorio: g.Obligatorio,
			}
			if err := model.Create(ctx, &nuevo); err != nil {
				return nil, 0, err
			}
			if err := copiarOpciones(ctx, g.Opciones, nuevo.ID, destinoID); err != nil {
				return nil, 0, err
			}
			id = nuevo.ID
			porNombre[clave(g.Nombre)] = id
			nuevos++
		}
		equivale[g.ID] = id
	}

	return equivale, nuevos, nil
}

func copiarOpciones(ctx context.Context, opciones []models.ModificadorOpcion, grupoID, destinoID int64) error {
	if len(opciones) == 0 {
		return nil
	}

	copias := make([]models.ModificadorOpcion, len(opciones))
	var insumos []int64
	for i, o := range opciones {
		copias[i] = models.ModificadorOpcion{
			ModificadorGrupoID: grupoID, Nombre: o.Nombre, Precio: o.Precio,
			InsumoID: o.InsumoID, Cantidad: o.Cantidad, Activo: o.Activo,
		}
		if o.InsumoID != nil {
			insumos = append(insumos, *o.InsumoID)
		}
	}
	if err := model.CreateMany(ctx, copias); err != nil {
		return err
	}
	if len(insumos) == 0 {
		return nil
	}

	return catalogo.Insumos.Asignar(ctx, destinoID, insumos...)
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

// productosDe son los productos que ya tiene la sucursal, por nombre.
func productosDe(ctx context.Context, sucursalID int64) (map[string]int64, error) {
	lista, err := model.Query[models.Producto]().WhereEq("sucursal_id", sucursalID).Get(ctx)
	if err != nil {
		return nil, err
	}
	porNombre := make(map[string]int64, len(lista))
	for _, p := range lista {
		porNombre[clave(p.Nombre)] = p.ID
	}

	return porNombre, nil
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

	mensaje := fmt.Sprintf("Carta copiada: %d productos, %d categorías, %d estaciones, %d recetas, %d modificadores y %d combos",
		copia.Productos, copia.Categorias, copia.Estaciones, copia.Recetas, copia.Modificadores, copia.Combos)
	if copia.Omitidos > 0 {
		mensaje += fmt.Sprintf(" (%d productos ya existían)", copia.Omitidos)
	}
	inertia.Flash(r, "toast", mensaje)

	return web.RedirectRoute("productos.show", "sucursal", destino.ID)
}
