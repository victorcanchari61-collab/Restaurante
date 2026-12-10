// Package tomas lleva las tomas de inventario físicas de una sucursal: cada una nace con una foto
// del stock del sistema, se cuenta insumo por insumo y, al cerrarse, ajusta el stock a lo contado.
package tomas

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/stock"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type TomaForm struct {
	// Sin categoría se cuentan todos los insumos.
	Categoria   *string    `json:"categoria"`
	Fecha       *date.Date `json:"fecha"`
	Responsable *string    `json:"responsable"`
	Nota        *string    `json:"nota"`
}

func (f *TomaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Categoria, reglas.Opcion(models.CategoriasInsumo...)).Label("categoría"),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Responsable, reglas.MaxTexto(100)).Label("responsable"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

// Crear abre la toma con el stock y el costo de cada insumo en ese momento; lo comparten la web y
// la API. Una sucursal tiene a lo más una toma en curso.
func Crear(r *web.Request) (models.TomaInventario, *web.Response) {
	var toma models.TomaInventario
	if err := auth.Authorize(r, models.Can("toma.create")); err != nil {
		return toma, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return toma, fail
	}

	form, err := r.Validate[TomaForm]()
	if err != nil {
		return toma, web.Fail(err)
	}
	hoy := date.Of(models.Ahora())
	fecha := hoy
	if form.Fecha != nil {
		fecha = *form.Fecha
	}
	if hoy.Before(fecha) {
		return toma, web.Invalid("fecha", "La fecha no puede ser futura.")
	}

	lineas, err := foto(r, sucursal.ID, form.Categoria)
	if err != nil {
		return toma, web.Fail(err)
	}
	if len(lineas) == 0 {
		return toma, web.Invalid("categoria", "No hay insumos que contar en esa categoría.")
	}

	user := models.CurrentUser(r)
	responsable := user.Name
	if limpio := activos.Limpio(form.Responsable); limpio != nil {
		responsable = *limpio
	}
	toma = models.TomaInventario{
		SucursalID:  sucursal.ID,
		UserID:      &user.ID,
		Categoria:   form.Categoria,
		Fecha:       fecha,
		Responsable: responsable,
		Nota:        activos.Limpio(form.Nota),
		Estado:      models.TomaEnCurso,
		TotalLineas: len(lineas),
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		// Bloquea la sucursal para que dos tomas no se abran a la vez.
		if _, err := model.Query[models.Sucursal]().WhereEq("id", sucursal.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		abierta, err := enCurso(ctx, sucursal.ID)
		if err != nil {
			return err
		}
		if abierta != nil {
			fail = web.Invalid("toma", fmt.Sprintf("Ya hay una toma en curso (#%d): ciérrala o anúlala primero.", abierta.ID))
			return nil
		}
		if err := model.Create(ctx, &toma); err != nil {
			return err
		}
		for i := range lineas {
			lineas[i].TomaInventarioID = toma.ID
		}

		return model.CreateMany(ctx, lineas)
	})
	if err != nil {
		return toma, web.Fail(err)
	}

	return toma, fail
}

// enCurso trae la toma en curso de la sucursal; nil si no hay.
func enCurso(ctx context.Context, sucursalID int64) (*models.TomaInventario, error) {
	tomas, err := model.Query[models.TomaInventario]().
		WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.TomaEnCurso).Limit(1).Get(ctx)
	if err != nil || len(tomas) == 0 {
		return nil, err
	}

	return &tomas[0], nil
}

// foto son las líneas de la toma: los insumos asignados a la sucursal de la categoría (o todos) que el
// stock muestra, con lo que hay de ellos y su costo de ahora.
func foto(ctx context.Context, sucursalID int64, categoria *string) ([]models.TomaLinea, error) {
	filas, err := stock.DeSucursal(ctx, sucursalID)
	if err != nil {
		return nil, err
	}

	lineas := make([]models.TomaLinea, 0, len(filas))
	for _, f := range stock.Asignadas(filas) {
		if categoria != nil && f.Categoria != *categoria {
			continue
		}
		lineas = append(lineas, models.TomaLinea{InsumoID: f.ID, StockSistema: f.Cantidad, Costo: f.Costo})
	}

	return lineas, nil
}

// DelUsuario trae la toma de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.TomaInventario, *web.Response) {
	toma, err := model.FromRoute[models.TomaInventario](r, "toma")
	if err != nil {
		return toma, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(toma.SucursalID) {
		return toma, web.Abort(http.StatusNotFound)
	}

	return toma, nil
}

// Bloqueada vuelve a leer la toma bloqueándola, para que no se cuente, cierre y anule a la vez.
func Bloqueada(ctx context.Context, id int64) (models.TomaInventario, error) {
	return model.Query[models.TomaInventario]().WhereEq("id", id).LockForUpdate().First(ctx)
}

// Detalle trae la toma con sus líneas e insumos, por nombre de insumo.
func Detalle(ctx context.Context, id int64) (models.TomaInventario, error) {
	toma, err := model.Query[models.TomaInventario]().WhereEq("id", id).With("user", "lineas.insumo").First(ctx)
	if err != nil {
		return toma, err
	}
	slices.SortFunc(toma.Lineas, func(a, b models.TomaLinea) int {
		return cmp.Or(strings.Compare(strings.ToLower(a.Insumo.Nombre), strings.ToLower(b.Insumo.Nombre)), cmp.Compare(a.ID, b.ID))
	})

	return toma, nil
}

// Resumir vuelve a calcular cuántas líneas se contaron y cuánto valen el faltante y el sobrante.
func Resumir(ctx context.Context, toma *models.TomaInventario) error {
	lineas, err := model.Query[models.TomaLinea]().WhereEq("toma_inventario_id", toma.ID).Get(ctx)
	if err != nil {
		return err
	}

	var (
		contadas           int
		faltante, sobrante numeric.Decimal
	)
	for _, l := range lineas {
		if l.CantidadContada != nil {
			contadas++
		}
		diferencia := l.Diferencia()
		if diferencia == nil {
			continue
		}
		valor := diferencia.Mul(l.Costo)
		if valor.Sign() < 0 {
			faltante = faltante.Sub(valor)
		} else {
			sobrante = sobrante.Add(valor)
		}
	}

	return model.Update(ctx, toma, db.Values{
		"total_lineas": len(lineas),
		"contadas":     contadas,
		"faltante":     faltante.Round(2),
		"sobrante":     sobrante.Round(2),
	})
}

func Listado(ctx context.Context, sucursalID int64) ([]models.TomaInventario, error) {
	return model.Query[models.TomaInventario]().
		WhereEq("sucursal_id", sucursalID).
		With("user").
		OrderByDesc("id").
		Limit(300).
		Get(ctx)
}

// Index lleva a las tomas de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("toma.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "tomas.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("toma.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		tomas      []models.TomaInventario
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			tomas, err = Listado(ctx, sucursal.ID)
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

	return inertia.Render("TomasInventario/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"tomas":      tomas,
		"categorias": models.CategoriasInsumo,
		"hoy":        date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	toma, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Toma #%d abierta: %d insumos por contar", toma.ID, toma.TotalLineas))

	return web.RedirectRoute("toma-conteos.show", "toma", toma.ID)
}
