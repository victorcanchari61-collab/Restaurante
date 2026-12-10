// Package productos guarda la carta de cada sucursal: cada una vende sus propios platos, en sus
// categorías y preparados en sus estaciones.
package productos

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/areas"
	"app/handlers/foodcost"
	"app/handlers/sucursalactiva"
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

	sucursalID int64
	actual     *models.Producto
}

func (f *ProductoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoriaID, reglas.Requerido,
			model.Exists[models.Categoria]().Where("sucursal_id", f.sucursalID).
				Message("Elige una categoría de esta sucursal."),
		).Label("categoría").Invalid(reglas.NoEsNumero),
		rule.Field(&f.EstacionID,
			model.Exists[models.Estacion]().Where("sucursal_id", f.sucursalID).
				Message("Elige una estación de esta sucursal."),
		).Label("estación").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150),
			model.Unique[models.Producto]().Where("sucursal_id", f.sucursalID).Ignore(f.actual).
				Message("Ya existe un producto con ese nombre en esta sucursal."),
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

// Validar valida el formulario de un producto nuevo (actual nil) o existente de la sucursal: su
// categoría y su estación deben ser de la misma sucursal.
func Validar(r *web.Request, sucursalID int64, actual *models.Producto) (ProductoForm, error) {
	form := ProductoForm{sucursalID: sucursalID, actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

// DelUsuario trae el producto de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Producto, *web.Response) {
	producto, err := model.FromRoute[models.Producto](r, "producto")
	if err != nil {
		return producto, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(producto.SucursalID) {
		return producto, web.Abort(http.StatusNotFound)
	}

	return producto, nil
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Producto, error) {
	return model.Query[models.Producto]().WhereEq("sucursal_id", sucursalID).
		With("categoria", "estacion").OrderBy("nombre").Get(ctx)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Producto, *web.Response) {
	var producto models.Producto
	if err := auth.Authorize(r, models.Can("producto.create")); err != nil {
		return producto, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return producto, fail
	}

	form, err := Validar(r, sucursal.ID, nil)
	if err != nil {
		return producto, web.Fail(err)
	}

	producto.SucursalID = sucursal.ID
	form.Fill(&producto)
	if err := model.Create(r, &producto); err != nil {
		return producto, web.Fail(err)
	}

	return producto, nil
}

func Actualizar(r *web.Request) (models.Producto, *web.Response) {
	if err := auth.Authorize(r, models.Can("producto.edit")); err != nil {
		return models.Producto{}, web.Fail(err)
	}

	producto, fail := DelUsuario(r)
	if fail != nil {
		return producto, fail
	}

	form, err := Validar(r, producto.SucursalID, &producto)
	if err != nil {
		return producto, web.Fail(err)
	}

	form.Fill(&producto)
	if err := model.Save(r, &producto); err != nil {
		return producto, web.Fail(err)
	}

	return producto, nil
}

// Eliminar borra el producto si nunca se pidió.
func Eliminar(r *web.Request) (models.Producto, *web.Response) {
	if err := auth.Authorize(r, models.Can("producto.delete")); err != nil {
		return models.Producto{}, web.Fail(err)
	}

	producto, fail := DelUsuario(r)
	if fail != nil {
		return producto, fail
	}

	vendido, err := model.Query[models.PedidoItem]().WhereEq("producto_id", producto.ID).Exists(r)
	if err != nil {
		return producto, web.Fail(err)
	}
	if vendido {
		return producto, web.Invalid("producto", "Este producto ya se pidió; desactívalo en lugar de eliminarlo.")
	}

	if err := model.Delete(r, &producto); err != nil {
		return producto, web.Fail(err)
	}

	return producto, nil
}

// Index lleva a la carta de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "productos.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		productos  []models.Producto
		categorias []models.Categoria
		estaciones []models.Estacion
		insumos    []models.Insumo
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			productos, err = model.Query[models.Producto]().WhereEq("sucursal_id", sucursal.ID).
				With("recetas.insumo").OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().WhereIn("id", catalogo.Insumos.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			categorias, err = model.Query[models.Categoria]().WhereEq("sucursal_id", sucursal.ID).
				WithCount("productos").OrderBy("orden").OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			estaciones, err = model.Query[models.Estacion]().WhereEq("sucursal_id", sucursal.ID).OrderBy("nombre").Get(ctx)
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

	return inertia.Render("Productos/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"productos":  productos,
		"categorias": categorias,
		"estaciones": estaciones,
		"insumos":    insumos,
		"costos":     foodcost.Costos(productos, sucursal),
	})
}

func Store(r *web.Request) *web.Response {
	producto, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Producto creado")

	return web.RedirectRoute("productos.show", "sucursal", producto.SucursalID)
}

func Update(r *web.Request) *web.Response {
	producto, fail := Actualizar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Producto actualizado")

	return web.RedirectRoute("productos.show", "sucursal", producto.SucursalID)
}

func Destroy(r *web.Request) *web.Response {
	producto, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Producto eliminado")

	return web.RedirectRoute("productos.show", "sucursal", producto.SucursalID)
}
