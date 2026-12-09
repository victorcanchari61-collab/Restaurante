// Package puntos muestra el programa de puntos: cómo se ganan y canjean, quién tiene más y los
// últimos movimientos.
package puntos

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/descuentos"
	"app/models"
)

type Resumen struct {
	Programa    models.ProgramaPuntos    `json:"programa"`
	Clientes    []models.Cliente         `json:"clientes"`
	Movimientos []models.PuntoMovimiento `json:"movimientos"`
}

// Leer trae el programa, los clientes con puntos (de más a menos) y los últimos 300 movimientos.
func Leer(r *web.Request) (Resumen, error) {
	var res Resumen
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			res.Programa, err = descuentos.Programa(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			res.Clientes, err = model.Query[models.Cliente]().
				WhereNe("puntos", 0).OrderByDesc("puntos").OrderBy("nombre").Limit(500).Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			res.Movimientos, err = model.Query[models.PuntoMovimiento]().
				With("cliente", "user").OrderByDesc("id").Limit(300).Get(ctx)
			return err
		},
	)

	return res, err
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("puntos.list")); err != nil {
		return web.Fail(err)
	}

	var (
		res   Resumen
		todos []models.Cliente
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			res, err = Leer(r)
			return err
		},
		func(ctx context.Context) (err error) {
			todos, err = model.Query[models.Cliente]().WhereEq("activo", true).OrderBy("nombre").Limit(3000).Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Puntos/Index", inertia.Props{
		"programa":    res.Programa,
		"clientes":    res.Clientes,
		"movimientos": res.Movimientos,
		"todos":       todos,
	})
}
