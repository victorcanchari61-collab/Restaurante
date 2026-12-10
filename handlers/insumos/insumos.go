// Package insumos es el catálogo de lo que se compra y se gasta al cocinar: uno solo para la empresa,
// con cada insumo asignado a las sucursales que lo usan.
package insumos

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type InsumoForm struct {
	Nombre      string          `json:"nombre"`
	Categoria   string          `json:"categoria"`
	Unidad      string          `json:"unidad"`
	Perecible   bool            `json:"perecible"`
	Costo       numeric.Decimal `json:"costo"`
	StockMinimo numeric.Decimal `json:"stock_minimo"`
	Activo      bool            `json:"activo"`
	Sucursales  []int64         `json:"sucursales"`

	actual *models.Insumo
}

func (f *InsumoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150),
			model.Unique[models.Insumo]().Ignore(f.actual).Message("Ya existe un insumo con ese nombre."),
		).Label("nombre"),
		rule.Field(&f.Categoria, reglas.Requerido, reglas.Opcion(models.CategoriasInsumo...)).Label("categoría"),
		rule.Field(&f.Unidad, reglas.Requerido, reglas.Opcion(models.Unidades...)).Label("unidad"),
		rule.Field(&f.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.StockMinimo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("stock mínimo").Invalid(reglas.NoEsNumero),
		catalogo.ReglaSucursales(&f.Sucursales),
	)
}

func (f *InsumoForm) Fill(i *models.Insumo) {
	i.Nombre = f.Nombre
	i.Categoria = f.Categoria
	i.Unidad = f.Unidad
	i.Perecible = f.Perecible
	i.Costo = f.Costo.Round(4)
	i.StockMinimo = f.StockMinimo.Round(3)
	i.Activo = f.Activo
}

// Validar valida el formulario de un insumo nuevo (actual nil) o existente.
func Validar(r *web.Request, actual *models.Insumo) (InsumoForm, error) {
	form := InsumoForm{actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

// Listado trae los insumos con sus sucursales, de la sucursal pedida (?sucursal=) o de la del usuario
// si tiene una fija.
func Listado(r *web.Request) ([]models.Insumo, catalogo.Filtro, error) {
	consulta, filtro := catalogo.Filtrar(r, catalogo.Insumos,
		model.Query[models.Insumo]().WithCount("recetas").With("sucursales").OrderBy("nombre"))
	insumos, err := consulta.Get(r)

	return insumos, filtro, err
}

// guardar crea o actualiza el insumo y lo deja asignado a sus sucursales.
func guardar(r *web.Request, insumo *models.Insumo, actuales []int64) *web.Response {
	actual := insumo
	if insumo.ID == 0 {
		actual = nil
	}
	form, err := Validar(r, actual)
	if err != nil {
		return web.Fail(err)
	}
	sucursales, fail := catalogo.Elegir(r, form.Sucursales, actuales, insumo.ID == 0)
	if fail != nil {
		return fail
	}

	form.Fill(insumo)
	err = db.Transaction(r, func(ctx context.Context) error {
		if insumo.ID == 0 {
			if err := model.Create(ctx, insumo); err != nil {
				return err
			}
		} else if err := model.Save(ctx, insumo); err != nil {
			return err
		}

		return catalogo.Insumos.Guardar(ctx, insumo.ID, sucursales)
	})
	if err == nil {
		err = model.Load(r, insumo, "sucursales")
	}
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// Crear y Actualizar los comparten la web y la API.
func Crear(r *web.Request) (models.Insumo, *web.Response) {
	var insumo models.Insumo
	if err := auth.Authorize(r, models.Can("insumo.create")); err != nil {
		return insumo, web.Fail(err)
	}

	return insumo, guardar(r, &insumo, nil)
}

func Actualizar(r *web.Request) (models.Insumo, *web.Response) {
	if err := auth.Authorize(r, models.Can("insumo.edit")); err != nil {
		return models.Insumo{}, web.Fail(err)
	}

	insumo, err := model.FromRoute[models.Insumo](r, "insumo")
	if err != nil {
		return insumo, web.Fail(err)
	}
	actuales, fail := catalogo.Insumos.DelUsuario(r, insumo.ID)
	if fail != nil {
		return insumo, fail
	}

	return insumo, guardar(r, &insumo, actuales)
}

// Eliminar borra el insumo si nunca se movió ni está en una receta; si no, hay que desactivarlo.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("insumo.delete")); err != nil {
		return web.Fail(err)
	}

	insumo, err := model.FromRoute[models.Insumo](r, "insumo")
	if err != nil {
		return web.Fail(err)
	}
	sucursales, fail := catalogo.Insumos.DelUsuario(r, insumo.ID)
	if fail != nil {
		return fail
	}
	if fail := catalogo.PuedeBorrar(r, sucursales, "insumo"); fail != nil {
		return fail
	}

	enReceta, err := model.Query[models.Receta]().WhereEq("insumo_id", insumo.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if enReceta {
		return web.Invalid("insumo", "Este insumo está en la receta de algún producto; quítalo de ahí o desactívalo.")
	}
	movido, err := model.Query[models.InventarioMovimiento]().WhereEq("insumo_id", insumo.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if movido {
		return web.Invalid("insumo", "Este insumo ya tiene movimientos en el kardex; desactívalo en vez de borrarlo.")
	}

	if err := model.Delete(r, &insumo); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("insumo.list")); err != nil {
		return web.Fail(err)
	}

	insumos, filtro, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Insumos/Index", inertia.Props{
		"insumos":         insumos,
		"unidades":        models.Unidades,
		"categorias":      models.CategoriasInsumo,
		"sucursales":      sucursales,
		"sucursal_activa": sucursalactiva.Elegida(r, sucursales),
		"filtros":         filtro,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Insumo creado")

	return web.RedirectRoute("insumos.index")
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Insumo actualizado")

	return web.RedirectRoute("insumos.index")
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Insumo eliminado")

	return web.RedirectRoute("insumos.index")
}
