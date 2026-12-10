// Package requerimientos es lo que una sucursal pide comprar: insumos del catálogo o bienes.
package requerimientos

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/areas"
	"app/handlers/stock"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type RequerimientoForm struct {
	Prioridad string     `json:"prioridad"`
	Nota      *string    `json:"nota"`
	Items     []ItemForm `json:"items"`
}

func (f *RequerimientoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Prioridad, reglas.Opcion(models.PrioridadNormal, models.PrioridadUrgente)).Label("prioridad"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&f.Items,
			rule.Required.Message("Agrega al menos una cosa que pedir."),
			rule.Max(50).Message("Pide como máximo :max cosas a la vez."),
		).Label("items"),
	)
}

// ItemForm es un insumo del catálogo (InsumoID) o, sin él, un bien descrito a mano.
type ItemForm struct {
	InsumoID    *int64           `json:"insumo_id"`
	Descripcion *string          `json:"descripcion"`
	Unidad      *string          `json:"unidad"`
	Cantidad    numeric.Decimal  `json:"cantidad"`
	Costo       *numeric.Decimal `json:"costo"`
}

func (i *ItemForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.InsumoID, model.Exists[models.Insumo]().Message("Este insumo no existe.")).
			Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Descripcion, rule.When(i.InsumoID == nil, reglas.Requerido), reglas.MaxTexto(150)).Label("descripción"),
		rule.Field(&i.Unidad, reglas.Opcion(models.Unidades...)).Label("unidad"),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
	)
}

// DelUsuario trae el requerimiento de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Requerimiento, *web.Response) {
	requerimiento, err := model.Query[models.Requerimiento]().
		WhereEq("id", r.PathValue("requerimiento")).
		With("items.insumo").
		First(r)
	if err != nil {
		return requerimiento, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(requerimiento.SucursalID) {
		return requerimiento, web.Abort(http.StatusNotFound)
	}

	return requerimiento, nil
}

// Total suma lo que se pide (o lo aprobado) por su costo estimado.
func Total(items []models.RequerimientoItem) numeric.Decimal {
	var total numeric.Decimal
	for _, i := range items {
		total = total.Add(i.Pedida().Mul(i.Costo))
	}

	return total.Round(2)
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Requerimiento, error) {
	return model.Query[models.Requerimiento]().
		WhereEq("sucursal_id", sucursalID).
		With("user", "revisor", "aprobador", "rechazador", "atendedor", "items.insumo").
		OrderByDesc("id").
		Limit(300).
		Get(ctx)
}

// Crear registra el requerimiento como pendiente; lo comparten la web y la API.
func Crear(r *web.Request) (models.Requerimiento, *web.Response) {
	var requerimiento models.Requerimiento
	if err := auth.Authorize(r, models.Can("requerimiento.create")); err != nil {
		return requerimiento, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return requerimiento, fail
	}

	form, err := r.Validate[RequerimientoForm]()
	if err != nil {
		return requerimiento, web.Fail(err)
	}

	ids := []int64{}
	for _, item := range form.Items {
		if item.InsumoID != nil {
			ids = append(ids, *item.InsumoID)
		}
	}
	asignados, err := catalogo.Insumos.Asignados(r, sucursal.ID, ids)
	if err != nil {
		return requerimiento, web.Fail(err)
	}
	insumos := map[int64]models.Insumo{}
	if len(ids) > 0 {
		lista, err := model.Query[models.Insumo]().WhereIn("id", ids).Get(r)
		if err != nil {
			return requerimiento, web.Fail(err)
		}
		for _, i := range lista {
			insumos[i.ID] = i
		}
	}

	var invalidos validation.Errors
	items := make([]models.RequerimientoItem, len(form.Items))
	vistos := map[int64]bool{}
	for n, f := range form.Items {
		if f.Cantidad.Sign() <= 0 {
			invalidos.Add(fmt.Sprintf("items.%d.cantidad", n), "La cantidad debe ser mayor que 0.")
		}
		item := models.RequerimientoItem{InsumoID: f.InsumoID, Cantidad: f.Cantidad.Round(3), Unidad: "und"}
		if f.InsumoID != nil {
			if !asignados[*f.InsumoID] {
				invalidos.Add(fmt.Sprintf("items.%d.insumo_id", n), catalogo.Insumos.NoAsignado())
			}
			if vistos[*f.InsumoID] {
				invalidos.Add(fmt.Sprintf("items.%d.insumo_id", n), "Este insumo ya está en la lista.")
			}
			vistos[*f.InsumoID] = true
			insumo := insumos[*f.InsumoID]
			item.Descripcion = insumo.Nombre
			item.Unidad = insumo.Unidad
			item.Costo = insumo.Costo
		} else {
			item.Descripcion = strings.TrimSpace(*f.Descripcion)
			if f.Unidad != nil {
				item.Unidad = *f.Unidad
			}
		}
		if f.Costo != nil {
			item.Costo = f.Costo.Round(4)
		}
		items[n] = item
	}
	if len(invalidos) > 0 {
		return requerimiento, web.InvalidErrors(invalidos)
	}

	requerimiento = models.Requerimiento{
		SucursalID: sucursal.ID,
		UserID:     models.CurrentUser(r).ID,
		Estado:     models.RequerimientoPendiente,
		Prioridad:  models.PrioridadNormal,
		Total:      Total(items),
	}
	if form.Prioridad != "" {
		requerimiento.Prioridad = form.Prioridad
	}
	if form.Nota != nil && strings.TrimSpace(*form.Nota) != "" {
		nota := strings.TrimSpace(*form.Nota)
		requerimiento.Nota = &nota
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &requerimiento); err != nil {
			return err
		}
		for n := range items {
			items[n].RequerimientoID = requerimiento.ID
		}

		return model.CreateMany(ctx, items)
	})
	if err != nil {
		return requerimiento, web.Fail(err)
	}
	requerimiento.Items = items

	return requerimiento, nil
}

// Index lleva a los requerimientos de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("requerimiento.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "requerimientos.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("requerimiento.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		requerimientos []models.Requerimiento
		insumos        []stock.Fila
		sucursales     []models.Sucursal
		proveedores    []models.Proveedor
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			requerimientos, err = Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = stock.DeSucursal(ctx, sucursal.ID)
			insumos = stock.Asignadas(insumos)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			proveedores, err = model.Query[models.Proveedor]().WhereIn("id", catalogo.Proveedores.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("razon_social").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Requerimientos/Index", inertia.Props{
		"sucursal":       sucursal,
		"sucursales":     sucursales,
		"requerimientos": requerimientos,
		"insumos":        insumos,
		"umbral":         models.UmbralGerencia,
		"unidades":       models.Unidades,
		"proveedores":    proveedores,
		"metodos":        models.MetodosPago,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Requerimiento enviado: lo revisará el administrador de la sucursal")

	return web.Back()
}
