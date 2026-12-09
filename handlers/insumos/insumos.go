// Package insumos es el catálogo de lo que se compra y se gasta al cocinar, común a todas las sucursales.
package insumos

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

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

func Listado(r *web.Request) ([]models.Insumo, error) {
	return model.Query[models.Insumo]().WithCount("recetas").OrderBy("nombre").Get(r)
}

// Crear y Actualizar los comparten la web y la API.
func Crear(r *web.Request) (models.Insumo, *web.Response) {
	var insumo models.Insumo
	if err := auth.Authorize(r, models.Can("insumo.create")); err != nil {
		return insumo, web.Fail(err)
	}

	form, err := Validar(r, nil)
	if err != nil {
		return insumo, web.Fail(err)
	}

	form.Fill(&insumo)
	if err := model.Create(r, &insumo); err != nil {
		return insumo, web.Fail(err)
	}

	return insumo, nil
}

func Actualizar(r *web.Request) (models.Insumo, *web.Response) {
	if err := auth.Authorize(r, models.Can("insumo.edit")); err != nil {
		return models.Insumo{}, web.Fail(err)
	}

	insumo, err := model.FromRoute[models.Insumo](r, "insumo")
	if err != nil {
		return insumo, web.Fail(err)
	}

	form, err := Validar(r, &insumo)
	if err != nil {
		return insumo, web.Fail(err)
	}

	form.Fill(&insumo)
	if err := model.Save(r, &insumo); err != nil {
		return insumo, web.Fail(err)
	}

	return insumo, nil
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

	insumos, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Insumos/Index", inertia.Props{
		"insumos":    insumos,
		"unidades":   models.Unidades,
		"categorias": models.CategoriasInsumo,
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
