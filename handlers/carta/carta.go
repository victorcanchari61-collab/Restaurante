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
}

// Secciones es la carta en curso de la sucursal, solo con lo que el cliente necesita ver.
func Secciones(ctx context.Context, sucursalID int64) ([]Seccion, error) {
	categorias, err := pedidos.Carta(ctx, sucursalID)
	if err != nil {
		return nil, err
	}

	secciones := make([]Seccion, len(categorias))
	for i, c := range categorias {
		platos := make([]Plato, len(c.Productos))
		for j, p := range c.Productos {
			platos[j] = Plato{ID: p.ID, Nombre: p.Nombre, Descripcion: p.Descripcion, Precio: p.Precio}
		}
		secciones[i] = Seccion{ID: c.ID, Nombre: c.Nombre, Productos: platos}
	}

	return secciones, nil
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
