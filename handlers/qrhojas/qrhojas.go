// Package qrhojas arma la hoja para imprimir los códigos QR de las mesas: número de mesa, código
// y nombre de la sucursal, de un área o de todas.
package qrhojas

import (
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/cartaqr"
	"app/reglas"
)

type Filtro struct {
	Area int64 `json:"area"`
}

func (f *Filtro) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Area, reglas.MinNumero(0)).Label("área").Invalid(reglas.NoEsNumero),
	)
}

func Show(r *web.Request) *web.Response {
	sucursal, fail := cartaqr.DeLaSucursal(r)
	if fail != nil {
		return fail
	}
	var filtro Filtro
	if err := r.QueryInto(&filtro); err != nil {
		return web.Fail(err)
	}

	lista, general, err := cartaqr.Codigos(r, sucursal, filtro.Area)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("CartaQr/Hoja", inertia.Props{
		"sucursal": map[string]any{"id": sucursal.ID, "nombre": sucursal.Nombre},
		"areas":    lista,
		"general":  general,
		"todas":    filtro.Area == 0,
	})
}
