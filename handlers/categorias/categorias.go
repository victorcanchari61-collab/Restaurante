package categorias

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/eleccion"
	"app/handlers/areas"
	"app/models"
	"app/reglas"
)

type CategoriaForm struct {
	Nombre string `json:"nombre"`
	Orden  int    `json:"orden"`
	Activo bool   `json:"activo"`

	sucursalID int64
	actual     *models.Categoria
}

func (f *CategoriaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100),
			model.Unique[models.Categoria]().Where("sucursal_id", f.sucursalID).Ignore(f.actual).
				Message("Ya existe una categoría con ese nombre en esta sucursal."),
		).Label("nombre"),
		rule.Field(&f.Orden, reglas.MinNumero(0)).Label("orden").Invalid(reglas.NoEsNumero),
	)
}

func (f *CategoriaForm) Fill(c *models.Categoria) {
	c.Nombre = f.Nombre
	c.Orden = f.Orden
	c.Activo = f.Activo
}

// Validar valida el formulario de una categoría nueva (actual nil) o existente de la sucursal.
func Validar(r *web.Request, sucursalID int64, actual *models.Categoria) (CategoriaForm, error) {
	form := CategoriaForm{sucursalID: sucursalID, actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

// DelUsuario trae la categoría de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Categoria, *web.Response) {
	categoria, err := model.FromRoute[models.Categoria](r, "categoria")
	if err != nil {
		return categoria, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(categoria.SucursalID) {
		return categoria, web.Abort(http.StatusNotFound)
	}

	return categoria, nil
}

// Carta lista las categorías de la sucursal en orden, cada una con sus productos, sus modificadores
// y, en los combos, sus platos.
func Carta(ctx context.Context, sucursalID int64) ([]models.Categoria, error) {
	return model.Query[models.Categoria]().WhereEq("sucursal_id", sucursalID).
		OrderBy("orden").OrderBy("nombre").WithQuery("productos", eleccion.Con).Get(ctx)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Categoria, *web.Response) {
	var categoria models.Categoria
	if err := auth.Authorize(r, models.Can("categoria.create")); err != nil {
		return categoria, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return categoria, fail
	}

	form, err := Validar(r, sucursal.ID, nil)
	if err != nil {
		return categoria, web.Fail(err)
	}

	categoria.SucursalID = sucursal.ID
	form.Fill(&categoria)
	if err := model.Create(r, &categoria); err != nil {
		return categoria, web.Fail(err)
	}

	return categoria, nil
}

func Actualizar(r *web.Request) (models.Categoria, *web.Response) {
	if err := auth.Authorize(r, models.Can("categoria.edit")); err != nil {
		return models.Categoria{}, web.Fail(err)
	}

	categoria, fail := DelUsuario(r)
	if fail != nil {
		return categoria, fail
	}

	form, err := Validar(r, categoria.SucursalID, &categoria)
	if err != nil {
		return categoria, web.Fail(err)
	}

	form.Fill(&categoria)
	if err := model.Save(r, &categoria); err != nil {
		return categoria, web.Fail(err)
	}

	return categoria, nil
}

// Eliminar borra la categoría si ya no tiene productos.
func Eliminar(r *web.Request) (models.Categoria, *web.Response) {
	if err := auth.Authorize(r, models.Can("categoria.delete")); err != nil {
		return models.Categoria{}, web.Fail(err)
	}

	categoria, fail := DelUsuario(r)
	if fail != nil {
		return categoria, fail
	}

	usada, err := model.Query[models.Producto]().WhereEq("categoria_id", categoria.ID).Exists(r)
	if err != nil {
		return categoria, web.Fail(err)
	}
	if usada {
		return categoria, web.Invalid("categoria", "No puedes eliminar una categoría que tiene productos.")
	}

	if err := model.Delete(r, &categoria); err != nil {
		return categoria, web.Fail(err)
	}

	return categoria, nil
}

func Store(r *web.Request) *web.Response {
	categoria, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Categoría creada")

	return web.RedirectRoute("productos.show", "sucursal", categoria.SucursalID)
}

func Update(r *web.Request) *web.Response {
	categoria, fail := Actualizar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Categoría actualizada")

	return web.RedirectRoute("productos.show", "sucursal", categoria.SucursalID)
}

func Destroy(r *web.Request) *web.Response {
	categoria, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Categoría eliminada")

	return web.RedirectRoute("productos.show", "sucursal", categoria.SucursalID)
}
