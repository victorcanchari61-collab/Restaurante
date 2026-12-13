// Package foodcost saca cuánto cuesta preparar cada plato de la carta según su receta y qué parte
// de su precio se va en insumos (el food cost), comparado con el objetivo de la sucursal.
//
// Los precios de la carta incluyen el IGV de la sucursal, que no es del restaurante: el food cost y
// el margen se miden sobre el precio sin IGV. El costo de cada insumo es el último pagado (o el que
// se puso a mano), en la misma unidad en que la receta lleva su cantidad.
//
// Un combo cuesta su propia receta (si tiene) más la de cada grupo de platos que lleva: la del plato
// fijo o, en un grupo a elegir, la del plato más caro de preparar. Así el food cost del combo es el
// del peor caso y no se esconde un plato caro detrás de un promedio.
package foodcost

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/eleccion"
	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
)

// Cómo está un plato frente al objetivo: dentro, hasta 10 puntos encima, más arriba, o sin receta.
const (
	NivelObjetivo  = "objetivo"
	NivelCerca     = "cerca"
	NivelSobre     = "sobre"
	NivelSinReceta = "sin_receta"
)

// Holgura son los puntos sobre el objetivo que aún se toleran antes de dar la alarma.
var Holgura = numeric.FromInt(10)

var cien = numeric.FromInt(100)

// Linea es un insumo de la receta con lo que cuesta la cantidad que lleva.
type Linea struct {
	InsumoID      int64           `json:"insumo_id"`
	Insumo        string          `json:"insumo"`
	Unidad        string          `json:"unidad"`
	Cantidad      numeric.Decimal `json:"cantidad"`
	CostoUnitario numeric.Decimal `json:"costo_unitario"`
	Subtotal      numeric.Decimal `json:"subtotal"`
	Parte         numeric.Decimal `json:"parte"`
	SinCosto      bool            `json:"sin_costo"`
}

// Plato es un producto con el costo de su receta, su margen y su food cost.
type Plato struct {
	ID             int64            `json:"id"`
	Nombre         string           `json:"nombre"`
	CategoriaID    int64            `json:"categoria_id"`
	Categoria      string           `json:"categoria"`
	Activo         bool             `json:"activo"`
	Precio         numeric.Decimal  `json:"precio"`
	PrecioSinIGV   numeric.Decimal  `json:"precio_sin_igv"`
	Costo          numeric.Decimal  `json:"costo"`
	Margen         *numeric.Decimal `json:"margen"`
	FoodCost       *numeric.Decimal `json:"food_cost"`
	Nivel          string           `json:"nivel"`
	SinReceta      bool             `json:"sin_receta"`
	InsumoSinCosto bool             `json:"insumo_sin_costo"`
	Receta         []Linea          `json:"receta"`
	// Solo combos: lo que cuesta cada grupo de platos que lleva.
	Componentes []ParteCombo `json:"componentes,omitempty"`

	costo numeric.Decimal
}

// ParteCombo es un grupo de platos del combo con el plato que se costea: el fijo o, si se elige
// entre varios, el más caro de preparar.
type ParteCombo struct {
	Grupo     string          `json:"grupo"`
	Plato     string          `json:"plato"`
	Opciones  int             `json:"opciones"`
	Costo     numeric.Decimal `json:"costo"`
	SinReceta bool            `json:"sin_receta"`
}

// Resumen junta las cifras de los platos activos de la carta. El food cost es el ponderado: lo que
// cuestan todas las recetas sobre lo que suman sus precios sin IGV.
type Resumen struct {
	Objetivo       numeric.Decimal  `json:"objetivo"`
	Impuesto       numeric.Decimal  `json:"impuesto"`
	FoodCost       *numeric.Decimal `json:"food_cost"`
	SobreObjetivo  int              `json:"sobre_objetivo"`
	SinReceta      int              `json:"sin_receta"`
	MargenPromedio *numeric.Decimal `json:"margen_promedio"`
}

// Costear calcula el plato con el IGV y el objetivo de la sucursal; el producto llega con
// su categoría y sus recetas con insumo.
func Costear(p models.Producto, sucursal models.Sucursal) Plato {
	plato := Plato{
		ID: p.ID, Nombre: p.Nombre, CategoriaID: p.CategoriaID, Activo: p.Activo, Precio: p.Precio,
		PrecioSinIGV: sinIGV(p.Precio, sucursal.Impuesto).Round(2), SinReceta: len(p.Recetas) == 0,
		Receta: make([]Linea, 0, len(p.Recetas)),
	}
	if p.Categoria != nil {
		plato.Categoria = p.Categoria.Nombre
	}

	for _, r := range p.Recetas {
		linea := Linea{InsumoID: r.InsumoID, Cantidad: r.Cantidad}
		if r.Insumo != nil {
			linea.Insumo, linea.Unidad, linea.CostoUnitario = r.Insumo.Nombre, r.Insumo.Unidad, r.Insumo.Costo
		}
		linea.SinCosto = linea.CostoUnitario.Sign() <= 0
		linea.Subtotal = r.Cantidad.Mul(linea.CostoUnitario)
		plato.costo = plato.costo.Add(linea.Subtotal)
		plato.InsumoSinCosto = plato.InsumoSinCosto || linea.SinCosto
		plato.Receta = append(plato.Receta, linea)
	}
	for _, grupo := range eleccion.Grupos(p.Componentes) {
		parte, costo, sinCosto := costearGrupo(grupo)
		plato.costo = plato.costo.Add(costo)
		plato.InsumoSinCosto = plato.InsumoSinCosto || sinCosto
		plato.SinReceta = plato.SinReceta && parte.SinReceta
		plato.Componentes = append(plato.Componentes, parte)
	}
	plato.Costo = plato.costo.Round(2)

	for i := range plato.Receta {
		l := &plato.Receta[i]
		if plato.costo.Sign() > 0 {
			l.Parte = l.Subtotal.Mul(cien).Div(plato.costo, 2)
		}
		l.Subtotal = l.Subtotal.Round(4)
	}
	slices.SortStableFunc(plato.Receta, func(a, b Linea) int { return b.Subtotal.Cmp(a.Subtotal) })

	if !plato.SinReceta {
		margen := sinIGV(p.Precio, sucursal.Impuesto).Sub(plato.costo).Round(2)
		plato.Margen = &margen
		if p.Precio.Sign() > 0 {
			foodCost := plato.costo.Mul(cien.Add(sucursal.Impuesto)).Div(p.Precio, 2)
			plato.FoodCost = &foodCost
		}
	}
	plato.Nivel = nivel(plato, sucursal.FoodCostObjetivo)

	return plato
}

// costearGrupo costea un grupo de platos del combo con su plato más caro de preparar (entre los que
// siguen a la venta). Sus platos llegan con sus recetas con insumo.
func costearGrupo(grupo []models.ComboComponente) (ParteCombo, numeric.Decimal, bool) {
	parte := ParteCombo{Grupo: grupo[0].Grupo, SinReceta: true}
	var costo numeric.Decimal
	sinCosto := false
	for _, c := range grupo {
		if c.Producto == nil || !c.Producto.Activo {
			continue
		}
		parte.Opciones++
		if len(c.Producto.Recetas) == 0 {
			continue
		}
		suyo, falta := costoReceta(c.Producto.Recetas)
		if parte.SinReceta || suyo.Cmp(costo) > 0 {
			parte.Plato, costo, sinCosto = c.Producto.Nombre, suyo, falta
		}
		parte.SinReceta = false
	}
	if parte.SinReceta && len(grupo) > 0 && grupo[0].Producto != nil {
		parte.Plato = grupo[0].Producto.Nombre
	}
	parte.Costo = costo.Round(2)

	return parte, costo, sinCosto
}

// costoReceta suma lo que cuesta la receta y dice si algún insumo no tiene costo.
func costoReceta(recetas []models.Receta) (numeric.Decimal, bool) {
	var costo numeric.Decimal
	sinCosto := false
	for _, r := range recetas {
		if r.Insumo == nil || r.Insumo.Costo.Sign() <= 0 {
			sinCosto = true
			continue
		}
		costo = costo.Add(r.Cantidad.Mul(r.Insumo.Costo))
	}

	return costo, sinCosto
}

// sinIGV quita del precio de carta el impuesto que ya incluye.
func sinIGV(precio, impuesto numeric.Decimal) numeric.Decimal {
	return precio.Mul(cien).Div(cien.Add(impuesto), 6)
}

// nivel ubica el plato frente al objetivo; uno con receta y sin precio se regala: queda sobre el objetivo.
func nivel(p Plato, objetivo numeric.Decimal) string {
	switch {
	case p.SinReceta:
		return NivelSinReceta
	case p.FoodCost == nil:
		return NivelSobre
	case p.FoodCost.Cmp(objetivo) <= 0:
		return NivelObjetivo
	case p.FoodCost.Cmp(objetivo.Add(Holgura)) <= 0:
		return NivelCerca
	default:
		return NivelSobre
	}
}

// Resumir saca las cifras de los platos activos.
func Resumir(platos []Plato, sucursal models.Sucursal) Resumen {
	resumen := Resumen{Objetivo: sucursal.FoodCostObjetivo, Impuesto: sucursal.Impuesto}
	var costos, precios, margenes numeric.Decimal
	conReceta := 0
	for _, p := range platos {
		if !p.Activo {
			continue
		}
		if p.SinReceta {
			resumen.SinReceta++
			continue
		}
		if p.FoodCost == nil || p.FoodCost.Cmp(sucursal.FoodCostObjetivo) > 0 {
			resumen.SobreObjetivo++
		}
		conReceta++
		margenes = margenes.Add(*p.Margen)
		if p.Precio.Sign() > 0 {
			costos = costos.Add(p.costo)
			precios = precios.Add(p.Precio)
		}
	}

	if precios.Sign() > 0 {
		foodCost := costos.Mul(cien.Add(sucursal.Impuesto)).Div(precios, 2)
		resumen.FoodCost = &foodCost
	}
	if conReceta > 0 {
		promedio := margenes.Div(numeric.FromInt(int64(conReceta)), 2)
		resumen.MargenPromedio = &promedio
	}

	return resumen
}

func consulta() *model.Builder[models.Producto] {
	return model.Query[models.Producto]().With("categoria", "recetas.insumo", "componentes.producto.recetas.insumo")
}

// Platos costea la carta de la sucursal, por nombre, con sus precios y su objetivo.
func Platos(ctx context.Context, sucursal models.Sucursal) ([]Plato, error) {
	productos, err := consulta().WhereEq("sucursal_id", sucursal.ID).OrderBy("nombre").Get(ctx)
	if err != nil {
		return nil, err
	}

	platos := make([]Plato, len(productos))
	for i, p := range productos {
		platos[i] = Costear(p, sucursal)
	}

	return platos, nil
}

// Resumenes resume la carta de cada sucursal frente a su objetivo, leyendo los productos de todas
// de una vez.
func Resumenes(ctx context.Context, sucursales []models.Sucursal) (map[int64]Resumen, error) {
	ids := make([]int64, len(sucursales))
	for i, s := range sucursales {
		ids[i] = s.ID
	}
	productos, err := consulta().WhereIn("sucursal_id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}

	resumenes := make(map[int64]Resumen, len(sucursales))
	for _, s := range sucursales {
		var platos []Plato
		for _, p := range productos {
			if p.SucursalID == s.ID {
				platos = append(platos, Costear(p, s))
			}
		}
		resumenes[s.ID] = Resumir(platos, s)
	}

	return resumenes, nil
}

// Costos costea los productos de la sucursal por id; lo usa la carta de productos. Los productos
// llegan con sus recetas con insumo: los platos de cada combo se toman de la misma lista.
func Costos(productos []models.Producto, sucursal models.Sucursal) map[int64]Plato {
	porID := make(map[int64]*models.Producto, len(productos))
	for i := range productos {
		porID[productos[i].ID] = &productos[i]
	}

	platos := make(map[int64]Plato, len(productos))
	for _, p := range productos {
		if p.EsCombo() {
			p.Componentes = slices.Clone(p.Componentes)
			for i, c := range p.Componentes {
				if suyo, ok := porID[c.ProductoID]; ok {
					p.Componentes[i].Producto = suyo
				}
			}
		}
		platos[p.ID] = Costear(p, sucursal)
	}

	return platos
}

// Listado autoriza y costea la carta en la sucursal de la ruta; lo comparten la web y la API.
func Listado(r *web.Request) (models.Sucursal, []Plato, *web.Response) {
	if err := auth.Authorize(r, models.Can("foodcost.list")); err != nil {
		return models.Sucursal{}, nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, nil, fail
	}
	platos, err := Platos(r, sucursal)
	if err != nil {
		return sucursal, nil, web.Fail(err)
	}

	return sucursal, platos, nil
}

// Detalle costea el producto de la ruta en la sucursal de la ruta; lo usa la API.
func Detalle(r *web.Request) (Plato, *web.Response) {
	if err := auth.Authorize(r, models.Can("foodcost.list")); err != nil {
		return Plato{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return Plato{}, fail
	}
	producto, err := model.FromRoute[models.Producto](r, "producto")
	if err != nil {
		return Plato{}, web.Fail(err)
	}
	if producto.SucursalID != sucursal.ID {
		return Plato{}, web.Abort(http.StatusNotFound)
	}
	producto, err = consulta().WhereEq("id", producto.ID).First(r)
	if err != nil {
		return Plato{}, web.Fail(err)
	}

	return Costear(producto, sucursal), nil
}

// Index lleva al costo por plato de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("foodcost.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "foodcost.show")
}

func Show(r *web.Request) *web.Response {
	sucursal, platos, fail := Listado(r)
	if fail != nil {
		return fail
	}

	var (
		sucursales []models.Sucursal
		categorias []models.Categoria
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			categorias, err = model.Query[models.Categoria]().WhereEq("sucursal_id", sucursal.ID).
				OrderBy("orden").OrderBy("nombre").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("FoodCost/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"categorias": categorias,
		"platos":     platos,
		"resumen":    Resumir(platos, sucursal),
	})
}
