// Package cartaqr muestra al personal los códigos QR de las mesas de una sucursal (para verlos,
// imprimirlos, regenerarlos o apagarlos) y si la carta QR recibe pedidos.
package cartaqr

import (
	"cmp"
	"context"
	"encoding/base64"
	"slices"
	"strconv"

	qrcode "github.com/skip2/go-qrcode"
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/models"
)

// Codigo es la URL pública de una carta y su imagen QR (PNG en data URI).
type Codigo struct {
	URL string `json:"url"`
	QR  string `json:"qr"`
}

type MesaQR struct {
	ID     int64  `json:"id"`
	Numero string `json:"numero"`
	Activo bool   `json:"activo"`
	Codigo
}

type AreaQR struct {
	ID     int64    `json:"id"`
	Nombre string   `json:"nombre"`
	Activo bool     `json:"activo"`
	Mesas  []MesaQR `json:"mesas"`
}

// Codigos arma los QR de las mesas de la sucursal por área (solo de esa área si areaID no es 0)
// y el de su carta general.
func Codigos(r *web.Request, sucursal models.Sucursal, areaID int64) ([]AreaQR, Codigo, error) {
	plano, err := areas.Plano(r, sucursal.ID)
	if err != nil {
		return nil, Codigo{}, err
	}

	lista := []AreaQR{}
	for _, a := range plano {
		if areaID != 0 && a.ID != areaID {
			continue
		}
		slices.SortFunc(a.Mesas, porNumero)
		area := AreaQR{ID: a.ID, Nombre: a.Nombre, Activo: a.Activo, Mesas: make([]MesaQR, 0, len(a.Mesas))}
		for _, m := range a.Mesas {
			codigo, err := codigoDe(r, m.QrToken)
			if err != nil {
				return nil, Codigo{}, err
			}
			area.Mesas = append(area.Mesas, MesaQR{ID: m.ID, Numero: m.Numero, Activo: m.QrActivo, Codigo: codigo})
		}
		lista = append(lista, area)
	}

	general, err := codigoDe(r, sucursal.CartaToken)

	return lista, general, err
}

func codigoDe(r *web.Request, token *string) (Codigo, error) {
	if token == nil {
		return Codigo{}, nil
	}
	url, err := urls.Route(r, "carta.show", "token", *token)
	if err != nil {
		return Codigo{}, err
	}
	png, err := qrcode.Encode(url, qrcode.Medium, 256)
	if err != nil {
		return Codigo{}, err
	}

	return Codigo{URL: url, QR: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)}, nil
}

// porNumero ordena las mesas 1, 2, 10 (no 1, 10, 2); las que no son números van al final.
func porNumero(a, b models.Mesa) int {
	x, errX := strconv.Atoi(a.Numero)
	y, errY := strconv.Atoi(b.Numero)
	switch {
	case errX == nil && errY == nil:
		return cmp.Compare(x, y)
	case errX == nil:
		return -1
	case errY == nil:
		return 1
	}

	return cmp.Compare(a.Numero, b.Numero)
}

// DeLaSucursal autoriza ver los QR y carga la sucursal de la ruta.
func DeLaSucursal(r *web.Request) (models.Sucursal, *web.Response) {
	if err := auth.Authorize(r, models.Can("cartaqr.list")); err != nil {
		return models.Sucursal{}, web.Fail(err)
	}

	return areas.SucursalDelUsuario(r)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cartaqr.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "carta-qr.show")
}

func Show(r *web.Request) *web.Response {
	sucursal, fail := DeLaSucursal(r)
	if fail != nil {
		return fail
	}

	var (
		lista      []AreaQR
		general    Codigo
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			lista, general, err = Codigos(r, sucursal, 0)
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

	return inertia.Render("CartaQr/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"areas":      lista,
		"general":    general,
	})
}

// AjusteForm prende o apaga los pedidos desde la carta QR de la sucursal.
type AjusteForm struct {
	CartaPedidos bool `json:"carta_pedidos"`
}

// Guardar cambia si la carta QR de la sucursal recibe pedidos; lo comparten la web y la API.
func Guardar(r *web.Request) (models.Sucursal, *web.Response) {
	if err := auth.Authorize(r, models.Can("cartaqr.edit")); err != nil {
		return models.Sucursal{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, fail
	}
	form, err := r.Bind[AjusteForm]()
	if err != nil {
		return sucursal, web.Fail(err)
	}

	if err := model.Update(r, &sucursal, db.Values{"carta_pedidos": form.CartaPedidos}); err != nil {
		return sucursal, web.Fail(err)
	}

	return sucursal, nil
}

func Update(r *web.Request) *web.Response {
	sucursal, fail := Guardar(r)
	if fail != nil {
		return fail
	}

	if sucursal.CartaPedidos {
		inertia.Flash(r, "toast", "La carta QR recibe pedidos")
	} else {
		inertia.Flash(r, "toast", "La carta QR queda solo para ver")
	}

	return web.Back()
}
