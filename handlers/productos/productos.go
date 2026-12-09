package productos

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/foodcost"
	"app/models"
	"app/reglas"
)

type ProductoForm struct {
	CategoriaID int64           `json:"categoria_id"`
	EstacionID  *int64          `json:"estacion_id"`
	Nombre      string          `json:"nombre"`
	Descripcion *string         `json:"descripcion"`
	Precio      numeric.Decimal `json:"precio"`
	Activo      bool            `json:"activo"`

	actual *models.Producto
}

func (f *ProductoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoriaID, reglas.Requerido,
			model.Exists[models.Categoria]().Message("La categoría elegida no existe."),
		).Label("categoría").Invalid(reglas.NoEsNumero),
		rule.Field(&f.EstacionID,
			model.Exists[models.Estacion]().Message("La estación elegida no existe."),
		).Label("estación").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150),
			model.Unique[models.Producto]().Ignore(f.actual).Message("Ya existe un producto con ese nombre."),
		).Label("nombre"),
		rule.Field(&f.Descripcion, reglas.MaxTexto(500)).Label("descripción"),
		rule.Field(&f.Precio, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("precio").Invalid(reglas.NoEsNumero),
	)
}

func (f *ProductoForm) Fill(p *models.Producto) {
	p.CategoriaID = f.CategoriaID
	p.EstacionID = f.EstacionID
	p.Nombre = f.Nombre
	p.Descripcion = f.Descripcion
	p.Precio = f.Precio
	p.Activo = f.Activo
}

// Validar valida el formulario de un producto nuevo (actual nil) o existente.
func Validar(r *web.Request, actual *models.Producto) (ProductoForm, error) {
	form := ProductoForm{actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	var (
		productos  []models.Producto
		categorias []models.Categoria
		estaciones []models.Estacion
		insumos    []models.Insumo
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			productos, err = model.Query[models.Producto]().With("recetas.insumo").OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			categorias, err = model.Query[models.Categoria]().WithCount("productos").OrderBy("orden").OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			estaciones, err = model.Query[models.Estacion]().OrderBy("nombre").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}
	costos, err := foodcost.DeLaSucursalActiva(r, productos)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Productos/Index", inertia.Props{
		"productos":  productos,
		"categorias": categorias,
		"estaciones": estaciones,
		"insumos":    insumos,
		"costos":     costos,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.create")); err != nil {
		return web.Fail(err)
	}

	form, err := Validar(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	var producto models.Producto
	form.Fill(&producto)
	if err := model.Create(r, &producto); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Producto creado")

	return web.RedirectRoute("productos.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.edit")); err != nil {
		return web.Fail(err)
	}

	producto, err := model.FromRoute[models.Producto](r, "producto")
	if err != nil {
		return web.Fail(err)
	}

	form, err := Validar(r, &producto)
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&producto)
	if err := model.Save(r, &producto); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Producto actualizado")

	return web.RedirectRoute("productos.index")
}

// Eliminar borra el producto si nunca se pidió; lo comparten la web y la API.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.delete")); err != nil {
		return web.Fail(err)
	}

	producto, err := model.FromRoute[models.Producto](r, "producto")
	if err != nil {
		return web.Fail(err)
	}

	vendido, err := model.Query[models.PedidoItem]().WhereEq("producto_id", producto.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if vendido {
		return web.Invalid("producto", "Este producto ya se pidió; desactívalo en lugar de eliminarlo.")
	}

	if err := model.Delete(r, &producto); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Producto eliminado")

	return web.RedirectRoute("productos.index")
}
