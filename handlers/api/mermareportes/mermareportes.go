// Package mermareportes es el reporte de mermas por motivo, insumo y sucursal de las sucursales que
// ve el usuario.
package mermareportes

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/mermas"
	"app/models"
)

type Filtro struct {
	Sucursal int64 `json:"sucursal"`
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("merma.list")); err != nil {
		return web.Fail(err)
	}

	var filtro Filtro
	_ = r.QueryInto(&filtro)
	sucursales, err := mermas.Visibles(r, models.CurrentUser(r), filtro.Sucursal)
	if err != nil {
		return web.Fail(err)
	}
	filtros := mermas.LeerFiltros(r)
	reporte, err := mermas.Reportar(r, sucursales, filtros)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"data": reporte, "filtros": filtros})
}
