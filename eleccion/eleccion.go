// Package eleccion arma un plato pedido con lo que se eligió: las opciones de sus modificadores y,
// si es un combo, el plato de cada grupo. Revisa que lo elegido sea del plato, que se cumplan el
// mínimo, el máximo y lo obligatorio, y pone el precio con los extras de la carta (nunca el del cliente).
package eleccion

import (
	"fmt"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"

	"app/models"
)

// Con carga en los productos lo que hace falta para armarlos, en el orden en que se muestran: primero
// los grupos obligatorios.
func Con(q *model.Builder[models.Producto]) *model.Builder[models.Producto] {
	return q.
		WithQuery("modificadores", func(q *model.Builder[models.ModificadorGrupo]) *model.Builder[models.ModificadorGrupo] {
			return q.OrderByDesc("obligatorio").OrderBy("nombre").
				WithQuery("opciones", func(q *model.Builder[models.ModificadorOpcion]) *model.Builder[models.ModificadorOpcion] {
					return q.WhereEq("activo", true).OrderBy("id")
				})
		}).
		WithQuery("componentes", func(q *model.Builder[models.ComboComponente]) *model.Builder[models.ComboComponente] {
			return q.OrderBy("orden").OrderBy("id").With("producto")
		})
}

// Pedida es lo que se eligió de un plato: ids de opciones y de componentes del combo.
type Pedida struct {
	Opciones    []int64 `json:"opciones"`
	Componentes []int64 `json:"componentes"`
}

// Armado es el plato listo para guardarse: su precio con los extras y la copia de lo elegido.
type Armado struct {
	Precio     numeric.Decimal
	Elecciones []models.Eleccion
}

// Copia es lo elegido como se guarda en el plato: nada si no se eligió nada.
func (a Armado) Copia() *db.JSON[[]models.Eleccion] {
	if len(a.Elecciones) == 0 {
		return nil
	}

	return new(db.NewJSON(a.Elecciones))
}

// Armar arma el plato y anota en errores, bajo campo ("items.0"), lo que no cumple. El producto
// debe venir cargado con Con.
func Armar(producto models.Producto, pedida Pedida, cuando time.Time, campo string, errores *validation.Errors) Armado {
	armado := Armado{Precio: producto.Precio}
	if !producto.Disponible(cuando) {
		errores.Add(campo+".producto_id", fmt.Sprintf("%s no está disponible a esta hora.", producto.Nombre))
		return armado
	}

	armado.Elecciones = append(componentes(producto, pedida.Componentes, campo+".componentes", errores),
		opciones(producto, pedida.Opciones, campo+".opciones", errores)...)
	for _, e := range armado.Elecciones {
		armado.Precio = armado.Precio.Add(e.Precio)
	}
	armado.Precio = armado.Precio.Round(2)

	return armado
}

// Ids saca de lo guardado de un plato lo que se eligió, para volver a armarlo.
func Ids(elecciones []models.Eleccion) Pedida {
	var pedida Pedida
	for _, e := range elecciones {
		if e.OpcionID != nil {
			pedida.Opciones = append(pedida.Opciones, *e.OpcionID)
		}
		if e.ComponenteID != nil {
			pedida.Componentes = append(pedida.Componentes, *e.ComponenteID)
		}
	}

	return pedida
}

func opciones(producto models.Producto, elegidas []int64, campo string, errores *validation.Errors) []models.Eleccion {
	if hayRepetidos(elegidas) {
		errores.Add(campo, "Elegiste una opción dos veces.")
		return nil
	}

	var elecciones []models.Eleccion
	usadas := 0
	for _, g := range producto.Modificadores {
		n := 0
		for _, o := range g.Opciones {
			if o.Activo && slices.Contains(elegidas, o.ID) {
				elecciones = append(elecciones, models.Eleccion{OpcionID: &o.ID, Grupo: g.Nombre, Nombre: o.Nombre, Precio: o.Precio})
				n++
			}
		}
		usadas += n

		minimo := g.MinimoAElegir()
		switch {
		case g.Obligatorio && n == 0 && minimo == 1:
			errores.Add(campo, fmt.Sprintf("Elige %s.", g.Nombre))
		case (g.Obligatorio || n > 0) && n < minimo:
			errores.Add(campo, fmt.Sprintf("Elige al menos %d en %s.", minimo, g.Nombre))
		case n > g.Maximo:
			errores.Add(campo, fmt.Sprintf("Elige como máximo %d en %s.", g.Maximo, g.Nombre))
		}
	}
	if usadas < len(elegidas) {
		errores.Add(campo, "Alguna opción elegida no es de este plato o ya no está disponible.")
	}

	return elecciones
}

// componentes elige el plato de cada grupo del combo: el pedido o, si el grupo tiene uno solo, ese.
// Los platos que ya no están a la venta no se pueden elegir.
func componentes(producto models.Producto, elegidos []int64, campo string, errores *validation.Errors) []models.Eleccion {
	if !producto.EsCombo() {
		if len(elegidos) > 0 {
			errores.Add(campo, "Este plato no es un combo.")
		}
		return nil
	}

	var elecciones []models.Eleccion
	usados := 0
	for _, grupo := range Grupos(producto.Componentes) {
		var vivos, tomados []models.ComboComponente
		for _, c := range grupo {
			if c.Producto != nil && c.Producto.Activo {
				vivos = append(vivos, c)
				if slices.Contains(elegidos, c.ID) {
					tomados = append(tomados, c)
				}
			}
		}
		usados += len(tomados)
		if len(tomados) == 0 && len(vivos) == 1 {
			tomados = vivos
		}

		nombre := grupo[0].Grupo
		switch {
		case len(vivos) == 0:
			errores.Add(campo, fmt.Sprintf("No queda %s disponible para este combo.", nombre))
		case len(tomados) != 1:
			errores.Add(campo, fmt.Sprintf("Elige 1 en %s.", nombre))
		default:
			c := tomados[0]
			elecciones = append(elecciones, models.Eleccion{
				ComponenteID: &c.ID, ProductoID: &c.ProductoID, Grupo: c.Grupo, Nombre: c.Producto.Nombre, Precio: c.Extra,
			})
		}
	}
	if usados < len(elegidos) || hayRepetidos(elegidos) {
		errores.Add(campo, "Algún plato elegido no es parte de este combo o ya no está disponible.")
	}

	return elecciones
}

// Grupos junta los componentes del combo por grupo, en su orden.
func Grupos(lista []models.ComboComponente) [][]models.ComboComponente {
	ordenados := slices.Clone(lista)
	slices.SortStableFunc(ordenados, func(a, b models.ComboComponente) int {
		if a.Orden != b.Orden {
			return a.Orden - b.Orden
		}
		return int(a.ID - b.ID)
	})

	var grupos [][]models.ComboComponente
	indice := map[string]int{}
	for _, c := range ordenados {
		i, ok := indice[c.Grupo]
		if !ok {
			i = len(grupos)
			indice[c.Grupo] = i
			grupos = append(grupos, nil)
		}
		grupos[i] = append(grupos[i], c)
	}

	return grupos
}

func hayRepetidos(ids []int64) bool {
	vistos := map[int64]bool{}
	for _, id := range ids {
		if vistos[id] {
			return true
		}
		vistos[id] = true
	}

	return false
}
