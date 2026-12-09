// Package tomaconteos es la pantalla de conteo de una toma de inventario: muestra sus líneas y
// guarda lo contado, de a pocos si hace falta.
package tomaconteos

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/tomas"
	"app/models"
	"app/reglas"
)

type ConteoForm struct {
	Lineas []Conteo `json:"lineas"`
}

func (f *ConteoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Lineas, reglas.Requerido, rule.Max(5000).Message("Guarda como máximo :max líneas a la vez.")).Label("líneas"),
	)
}

// Conteo es lo contado de una línea; nil la deja sin contar.
type Conteo struct {
	ID              int64            `json:"id"`
	CantidadContada *numeric.Decimal `json:"cantidad_contada"`
}

func (c *Conteo) Rules() validation.Rules {
	return validation.For(c,
		rule.Field(&c.ID, reglas.Requerido).Label("línea").Invalid(reglas.NoEsNumero),
		rule.Field(&c.CantidadContada, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("cantidad contada").Invalid(reglas.NoEsNumero),
	)
}

// Detalle autoriza y trae la toma con sus líneas; lo comparten la web y la API.
func Detalle(r *web.Request) (models.TomaInventario, *web.Response) {
	if err := auth.Authorize(r, models.Can("toma.list")); err != nil {
		return models.TomaInventario{}, web.Fail(err)
	}

	toma, fail := tomas.DelUsuario(r)
	if fail != nil {
		return toma, fail
	}
	toma, err := tomas.Detalle(r, toma.ID)
	if err != nil {
		return toma, web.Fail(err)
	}

	return toma, nil
}

// Contar guarda lo contado en las líneas enviadas; las demás quedan como estaban. Lo comparten la
// web y la API.
func Contar(r *web.Request) (models.TomaInventario, *web.Response) {
	if err := auth.Authorize(r, models.Can("toma.contar")); err != nil {
		return models.TomaInventario{}, web.Fail(err)
	}

	toma, fail := tomas.DelUsuario(r)
	if fail != nil {
		return toma, fail
	}

	form, err := r.Validate[ConteoForm]()
	if err != nil {
		return toma, web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if toma, err = tomas.Bloqueada(ctx, toma.ID); err != nil {
			return err
		}
		if toma.Estado != models.TomaEnCurso {
			fail = web.Invalid("toma", "Esta toma ya no está en curso.")
			return nil
		}
		if fail, err = guardar(ctx, toma.ID, form.Lineas); err != nil || fail != nil {
			return err
		}

		return tomas.Resumir(ctx, &toma)
	})
	if err != nil {
		return toma, web.Fail(err)
	}
	if fail != nil {
		return toma, fail
	}

	toma, err = tomas.Detalle(r, toma.ID)
	if err != nil {
		return toma, web.Fail(err)
	}

	return toma, nil
}

func guardar(ctx context.Context, tomaID int64, conteos []Conteo) (*web.Response, error) {
	lineas, err := model.Query[models.TomaLinea]().WhereEq("toma_inventario_id", tomaID).Get(ctx)
	if err != nil {
		return nil, err
	}
	porID := make(map[int64]models.TomaLinea, len(lineas))
	for _, l := range lineas {
		porID[l.ID] = l
	}

	var invalidos validation.Errors
	for i, c := range conteos {
		if _, ok := porID[c.ID]; !ok {
			invalidos.Add(fmt.Sprintf("lineas.%d.id", i), "Esta línea no es de la toma.")
		}
	}
	if len(invalidos) > 0 {
		return web.InvalidErrors(invalidos), nil
	}

	for _, c := range conteos {
		linea := porID[c.ID]
		contada := redondear(c.CantidadContada)
		if iguales(linea.CantidadContada, contada) {
			continue
		}
		if err := model.Update(ctx, &linea, db.Values{"cantidad_contada": contada}); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

func redondear(d *numeric.Decimal) *numeric.Decimal {
	if d == nil {
		return nil
	}
	r := d.Round(3)

	return &r
}

func iguales(a, b *numeric.Decimal) bool {
	if a == nil || b == nil {
		return a == b
	}

	return a.Cmp(*b) == 0
}

func Show(r *web.Request) *web.Response {
	toma, fail := Detalle(r)
	if fail != nil {
		return fail
	}

	var (
		sucursal models.Sucursal
		actual   map[int64]numeric.Decimal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursal, err = model.Find[models.Sucursal](ctx, toma.SucursalID)
			return err
		},
		func(ctx context.Context) (err error) {
			actual, err = stockActual(ctx, toma)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("TomasInventario/Show", inertia.Props{
		"toma":         toma,
		"sucursal":     sucursal,
		"stock_actual": actual,
	})
}

// stockActual es lo que hay ahora de cada insumo de una toma en curso: si se vendió o movió algo
// desde que empezó, el cierre ajusta contra esto y no contra la foto.
func stockActual(ctx context.Context, toma models.TomaInventario) (map[int64]numeric.Decimal, error) {
	actual := map[int64]numeric.Decimal{}
	if toma.Estado != models.TomaEnCurso {
		return actual, nil
	}

	ids := make([]any, len(toma.Lineas))
	for i, l := range toma.Lineas {
		ids[i] = l.InsumoID
		actual[l.InsumoID] = numeric.Decimal{}
	}
	stocks, err := model.Query[models.InsumoStock]().
		WhereEq("sucursal_id", toma.SucursalID).WhereIn("insumo_id", ids).Get(ctx)
	for _, s := range stocks {
		actual[s.InsumoID] = s.Cantidad
	}

	return actual, err
}

func Update(r *web.Request) *web.Response {
	if _, fail := Contar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Conteo guardado")

	return web.Back()
}
