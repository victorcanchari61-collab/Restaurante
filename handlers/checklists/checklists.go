// Package checklists son las plantillas de control de la empresa (apertura, cierre, limpieza,
// inocuidad/BPM) con sus ítems, asignadas a las sucursales que las llenan.
package checklists

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type Item struct {
	Texto     string           `json:"texto"`
	Tipo      string           `json:"tipo"`
	Minimo    *numeric.Decimal `json:"minimo"`
	Maximo    *numeric.Decimal `json:"maximo"`
	Unidad    *string          `json:"unidad"`
	Requerido bool             `json:"requerido"`
}

func (i *Item) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.Texto, reglas.Requerido, reglas.MaxTexto(200)).Label("pregunta"),
		rule.Field(&i.Tipo, reglas.Requerido, reglas.Opcion(models.TiposItemChecklist...)).Label("tipo"),
		rule.Field(&i.Minimo, reglas.MinNumero(-99999), reglas.MaxNumero(99999)).Label("mínimo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Maximo, reglas.MinNumero(-99999), reglas.MaxNumero(99999)).Label("máximo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Unidad, reglas.MaxTexto(10)).Label("unidad"),
	)
}

type ChecklistForm struct {
	Nombre     string  `json:"nombre"`
	Tipo       string  `json:"tipo"`
	Frecuencia string  `json:"frecuencia"`
	Activo     bool    `json:"activo"`
	Items      []Item  `json:"items"`
	Sucursales []int64 `json:"sucursales"`

	actual *models.Checklist
}

func (f *ChecklistForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100),
			model.Unique[models.Checklist]().Ignore(f.actual).Message("Ya hay un checklist con ese nombre."),
		).Label("nombre"),
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.TiposChecklist...)).Label("tipo"),
		rule.Field(&f.Frecuencia, reglas.Requerido, reglas.Opcion(models.FrecuenciasChecklist...)).Label("frecuencia"),
		rule.Field(&f.Items,
			rule.Required.Message("Agrega al menos un ítem."),
			rule.Max(100).Message("Pon como máximo :max ítems."),
		).Label("ítems"),
		catalogo.ReglaSucursales(&f.Sucursales),
	)
}

func (f *ChecklistForm) Fill(c *models.Checklist) {
	c.Nombre = strings.TrimSpace(f.Nombre)
	c.Tipo = f.Tipo
	c.Frecuencia = f.Frecuencia
	c.Activo = f.Activo
}

// items arma los ítems del checklist en el orden del formulario. Solo los números llevan rango y
// unidad; el mínimo no puede pasar al máximo.
func (f *ChecklistForm) items() ([]models.ChecklistItem, *web.Response) {
	lista := make([]models.ChecklistItem, len(f.Items))
	for i, it := range f.Items {
		item := models.ChecklistItem{Orden: i + 1, Texto: strings.TrimSpace(it.Texto), Tipo: it.Tipo, Requerido: it.Requerido}
		if it.Tipo == models.ItemNumero {
			item.Minimo, item.Maximo, item.Unidad = redondeo(it.Minimo), redondeo(it.Maximo), activos.Limpio(it.Unidad)
		}
		if item.Minimo != nil && item.Maximo != nil && item.Minimo.Cmp(*item.Maximo) > 0 {
			return nil, web.Invalid(fmt.Sprintf("items.%d.maximo", i), "El máximo debe ser mayor o igual que el mínimo.")
		}
		lista[i] = item
	}

	return lista, nil
}

func redondeo(n *numeric.Decimal) *numeric.Decimal {
	if n == nil {
		return nil
	}
	r := n.Round(2)

	return &r
}

// Listado trae los checklists con sus ítems y sucursales, de la sucursal pedida (?sucursal=) o de la
// del usuario si tiene una fija.
func Listado(r *web.Request) ([]models.Checklist, catalogo.Filtro, error) {
	consulta, filtro := catalogo.Filtrar(r, catalogo.Checklists,
		ConItems(model.Query[models.Checklist]()).With("sucursales").WithCount("registros").OrderBy("nombre"))
	lista, err := consulta.Get(r)

	return lista, filtro, err
}

// ConItems carga los ítems de cada checklist en su orden.
func ConItems(q *model.Builder[models.Checklist]) *model.Builder[models.Checklist] {
	return q.WithQuery("items", func(q *model.Builder[models.ChecklistItem]) *model.Builder[models.ChecklistItem] {
		return q.OrderBy("orden")
	})
}

// guardar crea o actualiza el checklist con sus ítems (que reemplaza) y sus sucursales.
func guardar(r *web.Request, checklist *models.Checklist, actuales []int64) *web.Response {
	form := ChecklistForm{}
	if checklist.ID != 0 {
		form.actual = checklist
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	items, fail := form.items()
	if fail != nil {
		return fail
	}
	sucursales, fail := catalogo.Elegir(r, form.Sucursales, actuales, checklist.ID == 0)
	if fail != nil {
		return fail
	}

	form.Fill(checklist)
	err := db.Transaction(r, func(ctx context.Context) error {
		if checklist.ID == 0 {
			if err := model.Create(ctx, checklist); err != nil {
				return err
			}
		} else if err := model.Save(ctx, checklist); err != nil {
			return err
		}

		if _, err := db.Table("checklist_items").WhereEq("checklist_id", checklist.ID).Delete(ctx); err != nil {
			return err
		}
		for i := range items {
			items[i].ChecklistID = checklist.ID
			if err := model.Create(ctx, &items[i]); err != nil {
				return err
			}
		}

		return catalogo.Checklists.Guardar(ctx, checklist.ID, sucursales)
	})
	if err == nil {
		err = model.Load(r, checklist, "sucursales")
	}
	if err != nil {
		return web.Fail(err)
	}
	checklist.Items = items

	return nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Checklist, *web.Response) {
	var checklist models.Checklist
	if err := auth.Authorize(r, models.Can("checklist.create")); err != nil {
		return checklist, web.Fail(err)
	}

	return checklist, guardar(r, &checklist, nil)
}

func Actualizar(r *web.Request) (models.Checklist, *web.Response) {
	if err := auth.Authorize(r, models.Can("checklist.edit")); err != nil {
		return models.Checklist{}, web.Fail(err)
	}

	checklist, err := model.FromRoute[models.Checklist](r, "checklist")
	if err != nil {
		return checklist, web.Fail(err)
	}
	actuales, fail := catalogo.Checklists.DelUsuario(r, checklist.ID)
	if fail != nil {
		return checklist, fail
	}

	return checklist, guardar(r, &checklist, actuales)
}

// Eliminar borra un checklist que nunca se llenó; uno con registros se desactiva.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("checklist.delete")); err != nil {
		return web.Fail(err)
	}

	checklist, err := model.FromRoute[models.Checklist](r, "checklist")
	if err != nil {
		return web.Fail(err)
	}
	sucursales, fail := catalogo.Checklists.DelUsuario(r, checklist.ID)
	if fail != nil {
		return fail
	}
	if fail := catalogo.PuedeBorrar(r, sucursales, "checklist"); fail != nil {
		return fail
	}

	usado, err := model.Query[models.ChecklistRegistro]().WhereEq("checklist_id", checklist.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usado {
		return web.Invalid("checklist", "Este checklist ya se llenó; desactívalo en vez de eliminarlo.")
	}

	if err := model.Delete(r, &checklist); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("checklist.list")); err != nil {
		return web.Fail(err)
	}

	lista, filtro, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Checklists/Index", inertia.Props{
		"checklists":      lista,
		"tipos":           models.TiposChecklist,
		"frecuencias":     models.FrecuenciasChecklist,
		"sucursales":      sucursales,
		"sucursal_activa": sucursalactiva.Elegida(r, sucursales),
		"filtros":         filtro,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Checklist creado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Checklist actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Checklist eliminado")

	return web.Back()
}
