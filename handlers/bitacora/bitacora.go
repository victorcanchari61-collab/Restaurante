// Package bitacora muestra quién cambió qué y cuándo, con filtros por fecha, usuario, sucursal,
// módulo y acción.
package bitacora

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/bitacora"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

const (
	dia = "2006-01-02"
	// Limite es cuántas filas trae como máximo, las más recientes del periodo.
	Limite = 1000
)

type Filtros struct {
	Desde      string `json:"desde"`
	Hasta      string `json:"hasta"`
	UsuarioID  int64  `json:"usuario_id"`
	SucursalID int64  `json:"sucursal_id"`
	Modulo     string `json:"modulo"`
	Accion     string `json:"accion"`
}

func (f *Filtros) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Desde, rule.DateFormat(dia)),
		rule.Field(&f.Hasta, rule.DateFormat(dia)),
		rule.Field(&f.Accion, reglas.Opcion(bitacora.Acciones()...)),
	)
}

// Buscar autoriza, lee los filtros (por defecto, los últimos 7 días en hora de Perú) y trae lo
// anotado, lo último primero. Quien tiene sucursal fija solo ve lo de su sucursal. Lo comparten
// la web y la API.
func Buscar(r *web.Request) (Filtros, []models.Bitacora, *web.Response) {
	if err := auth.Authorize(r, models.Can("bitacora.list")); err != nil {
		return Filtros{}, nil, web.Fail(err)
	}

	hoy := models.Ahora()
	filtros := Filtros{Desde: hoy.AddDate(0, 0, -6).Format(dia), Hasta: hoy.Format(dia)}
	if err := r.QueryInto(&filtros); err != nil {
		return filtros, nil, web.Fail(err)
	}
	if filtros.Desde == "" {
		filtros.Desde = hoy.Format(dia)
	}
	if filtros.Hasta == "" || filtros.Hasta < filtros.Desde {
		filtros.Hasta = filtros.Desde
	}
	if user := models.CurrentUser(r); user.SucursalID != nil {
		filtros.SucursalID = *user.SucursalID
	}
	desde, _ := time.ParseInLocation(dia, filtros.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, filtros.Hasta, models.Lima)

	consulta := model.Query[models.Bitacora]().
		WhereGe("created_at", desde).
		WhereLt("created_at", hasta.AddDate(0, 0, 1)).
		With("user", "sucursal").
		OrderByDesc("id").
		Limit(Limite)
	if filtros.UsuarioID != 0 {
		consulta = consulta.WhereEq("user_id", filtros.UsuarioID)
	}
	if filtros.SucursalID != 0 {
		consulta = consulta.WhereEq("sucursal_id", filtros.SucursalID)
	}
	if filtros.Modulo != "" {
		consulta = consulta.WhereEq("modulo", filtros.Modulo)
	}
	if filtros.Accion != "" {
		consulta = consulta.WhereEq("accion", filtros.Accion)
	}

	registros, err := consulta.Get(r)
	if err != nil {
		return filtros, nil, web.Fail(err)
	}

	return filtros, registros, nil
}

type opcion struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
}

func Index(r *web.Request) *web.Response {
	filtros, registros, fail := Buscar(r)
	if fail != nil {
		return fail
	}

	var (
		usuarios   []models.User
		sucursales []models.Sucursal
		modulos    []string
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			usuarios, err = model.Query[models.User]().OrderBy("name").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			modulos, err = db.Table("bitacora").Distinct().OrderBy("modulo").Pluck[string](ctx, "modulo")
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	personas := make([]opcion, len(usuarios))
	for i, u := range usuarios {
		personas[i] = opcion{u.ID, u.Name}
	}

	return inertia.Render("Bitacora/Index", inertia.Props{
		"registros":  registros,
		"filtros":    filtros,
		"usuarios":   personas,
		"sucursales": sucursales,
		"modulos":    modulos,
		"acciones":   bitacora.Acciones(),
		"limite":     Limite,
	})
}
