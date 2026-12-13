// Package carta muestra la carta pública que el cliente abre al escanear el código QR de su mesa
// (o el general de la sucursal, solo para verla). No pide sesión: el token de la URL es la llave.
package carta

import (
	"context"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/eleccion"
	"app/handlers/pedidos"
	"app/models"
)

// Lugar es adonde lleva un token: una mesa, desde la que se puede pedir, o la sucursal entera.
type Lugar struct {
	Sucursal models.Sucursal
	Mesa     *models.Mesa
}

// AceptaPedidos dice si desde aquí se puede mandar un pedido: solo desde una mesa y si la
// sucursal tiene la carta QR recibiendo pedidos.
func (l Lugar) AceptaPedidos() bool {
	return l.Mesa != nil && l.Sucursal.CartaPedidos
}

// Buscar encuentra la mesa (con su QR activo) o la sucursal del token; un token que no existe,
// está apagado o es de una sucursal inactiva responde 404.
func Buscar(ctx context.Context, token string) (Lugar, *web.Response) {
	var lugar Lugar
	if token == "" {
		return lugar, web.Abort(http.StatusNotFound)
	}

	mesas, err := model.Query[models.Mesa]().WhereEq("qr_token", token).WhereEq("qr_activo", true).With("area").Get(ctx)
	if err != nil {
		return lugar, web.Fail(err)
	}

	consulta := model.Query[models.Sucursal]().WhereEq("activo", true)
	if len(mesas) > 0 {
		lugar.Mesa = &mesas[0]
		consulta = consulta.WhereEq("id", mesas[0].Area.SucursalID)
	} else {
		consulta = consulta.WhereEq("carta_token", token)
	}
	sucursales, err := consulta.Get(ctx)
	if err != nil {
		return lugar, web.Fail(err)
	}
	if len(sucursales) == 0 {
		return lugar, web.Abort(http.StatusNotFound)
	}
	lugar.Sucursal = sucursales[0]

	return lugar, nil
}

// Seccion es una categoría de la carta pública con sus platos a la venta.
type Seccion struct {
	ID        int64   `json:"id"`
	Nombre    string  `json:"nombre"`
	Productos []Plato `json:"productos"`
}

type Plato struct {
	ID          int64           `json:"id"`
	Nombre      string          `json:"nombre"`
	Descripcion *string         `json:"descripcion"`
	Precio      numeric.Decimal `json:"precio"`
	// Lo que se elige al pedirlo: sus modificadores y, si es combo, un plato de cada grupo.
	Modificadores []Modificador `json:"modificadores"`
	Combo         []GrupoCombo  `json:"combo"`
}

type Modificador struct {
	ID          int64    `json:"id"`
	Nombre      string   `json:"nombre"`
	Minimo      int      `json:"minimo"`
	Maximo      int      `json:"maximo"`
	Obligatorio bool     `json:"obligatorio"`
	Opciones    []Opcion `json:"opciones"`
}

// Opcion es una opción de un modificador o un plato de un grupo del combo (su id es el del componente).
type Opcion struct {
	ID     int64           `json:"id"`
	Nombre string          `json:"nombre"`
	Precio numeric.Decimal `json:"precio"`
}

type GrupoCombo struct {
	Nombre string   `json:"nombre"`
	Platos []Opcion `json:"platos"`
}

// Secciones es la carta en curso de la sucursal, con los precios de la carta QR, solo con lo que
// el cliente necesita ver.
func Secciones(ctx context.Context, sucursalID int64) ([]Seccion, error) {
	categorias, err := pedidos.Carta(ctx, sucursalID, models.CanalQR)
	if err != nil {
		return nil, err
	}

	secciones := make([]Seccion, len(categorias))
	for i, c := range categorias {
		platos := make([]Plato, len(c.Productos))
		for j, p := range c.Productos {
			platos[j] = Plato{
				ID: p.ID, Nombre: p.Nombre, Descripcion: p.Descripcion, Precio: p.Precio,
				Modificadores: modificadores(p), Combo: combo(p),
			}
		}
		secciones[i] = Seccion{ID: c.ID, Nombre: c.Nombre, Productos: platos}
	}

	return secciones, nil
}

func modificadores(p models.Producto) []Modificador {
	lista := []Modificador{}
	for _, g := range p.Modificadores {
		opciones := make([]Opcion, len(g.Opciones))
		for i, o := range g.Opciones {
			opciones[i] = Opcion{ID: o.ID, Nombre: o.Nombre, Precio: o.Precio}
		}
		if len(opciones) > 0 {
			lista = append(lista, Modificador{
				ID: g.ID, Nombre: g.Nombre, Minimo: g.Minimo, Maximo: g.Maximo, Obligatorio: g.Obligatorio, Opciones: opciones,
			})
		}
	}

	return lista
}

func combo(p models.Producto) []GrupoCombo {
	grupos := []GrupoCombo{}
	if !p.EsCombo() {
		return grupos
	}
	for _, grupo := range eleccion.Grupos(p.Componentes) {
		platos := []Opcion{}
		for _, c := range grupo {
			if c.Producto != nil && c.Producto.Activo {
				platos = append(platos, Opcion{ID: c.ID, Nombre: c.Producto.Nombre, Precio: c.Extra})
			}
		}
		grupos = append(grupos, GrupoCombo{Nombre: grupo[0].Grupo, Platos: platos})
	}

	return grupos
}

func Show(r *web.Request) *web.Response {
	token := r.PathValue("token")
	lugar, fail := Buscar(r, token)
	if fail != nil {
		return fail
	}

	secciones, err := Secciones(r, lugar.Sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}

	var mesa any
	if lugar.Mesa != nil {
		mesa = map[string]any{"numero": lugar.Mesa.Numero, "area": lugar.Mesa.Area.Nombre}
	}

	return inertia.Render("Carta/Show", inertia.Props{
		"token": token,
		"sucursal": map[string]any{
			"nombre": lugar.Sucursal.Nombre, "direccion": lugar.Sucursal.Direccion, "telefono": lugar.Sucursal.Telefono,
		},
		"mesa":           mesa,
		"acepta_pedidos": lugar.AceptaPedidos(),
		"carta":          secciones,
		"limites": map[string]int{
			"lineas": models.MaxLineasQR, "cantidad": models.MaxCantidadQR, "platos": models.MaxPlatosQR,
		},
	})
}
