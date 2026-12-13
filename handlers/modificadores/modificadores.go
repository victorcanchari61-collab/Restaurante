// Package modificadores guarda los grupos de opciones de la carta de una sucursal (término de la
// carne, adicionales, sin cebolla…) que se eligen al pedir los productos a los que se asignan.
package modificadores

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
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/areas"
	"app/models"
	"app/reglas"
)

type GrupoForm struct {
	Nombre      string       `json:"nombre"`
	Minimo      int          `json:"minimo"`
	Maximo      int          `json:"maximo"`
	Obligatorio bool         `json:"obligatorio"`
	Opciones    []OpcionForm `json:"opciones"`

	sucursalID int64
	actual     *models.ModificadorGrupo
}

func (f *GrupoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100),
			model.Unique[models.ModificadorGrupo]().Where("sucursal_id", f.sucursalID).Ignore(f.actual).
				Message("Ya existe un grupo con ese nombre en esta sucursal."),
		).Label("nombre"),
		rule.Field(&f.Minimo, reglas.MinNumero(0), reglas.MaxNumero(30)).Label("mínimo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Maximo, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(30)).
			Label("máximo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Opciones,
			rule.Required.Message("Agrega al menos una opción."),
			rule.Max(30).Message("Un grupo lleva como máximo :max opciones."),
		).Label("opciones"),
	)
}

// OpcionForm es una opción del grupo; con id, la que ya existe (se edita), sin él, una nueva.
type OpcionForm struct {
	ID       *int64           `json:"id"`
	Nombre   string           `json:"nombre"`
	Precio   numeric.Decimal  `json:"precio"`
	InsumoID *int64           `json:"insumo_id"`
	Cantidad *numeric.Decimal `json:"cantidad"`
	Activo   bool             `json:"activo"`
}

func (o *OpcionForm) Rules() validation.Rules {
	return validation.For(o,
		rule.Field(&o.ID).Label("opción").Invalid(reglas.NoEsNumero),
		rule.Field(&o.Nombre, reglas.Requerido, reglas.MaxTexto(100)).Label("nombre"),
		rule.Field(&o.Precio, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("precio").Invalid(reglas.NoEsNumero),
		rule.Field(&o.InsumoID).Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&o.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

// revisar valida lo que cruza campos: el mínimo frente al máximo y a las opciones, nombres
// repetidos, que cada opción sea del grupo y que el insumo (si gasta uno) sea de la sucursal.
func (f *GrupoForm) revisar(ctx context.Context, existentes []models.ModificadorOpcion) (*web.Response, error) {
	var invalidos validation.Errors
	activas := 0
	for _, o := range f.Opciones {
		if o.Activo {
			activas++
		}
	}
	minimo := models.ModificadorGrupo{Minimo: f.Minimo, Obligatorio: f.Obligatorio}.MinimoAElegir()
	if f.Minimo > f.Maximo {
		invalidos.Add("minimo", "El mínimo no puede pasar del máximo.")
	} else if minimo > activas {
		invalidos.Add("minimo", "Hay menos opciones activas que las que se piden como mínimo.")
	}

	propias := map[int64]bool{}
	for _, o := range existentes {
		propias[o.ID] = true
	}
	insumos := make([]int64, 0, len(f.Opciones))
	for _, o := range f.Opciones {
		if o.InsumoID != nil {
			insumos = append(insumos, *o.InsumoID)
		}
	}
	asignados, err := catalogo.Insumos.Asignados(ctx, f.sucursalID, insumos)
	if err != nil {
		return nil, err
	}

	nombres := map[string]bool{}
	for i, o := range f.Opciones {
		campo := fmt.Sprintf("opciones.%d", i)
		if o.ID != nil && !propias[*o.ID] {
			invalidos.Add(campo+".id", "Esa opción no es de este grupo.")
		}
		clave := strings.ToLower(strings.TrimSpace(o.Nombre))
		if nombres[clave] {
			invalidos.Add(campo+".nombre", "Esta opción ya está en el grupo.")
		}
		nombres[clave] = true
		switch {
		case o.InsumoID != nil && !asignados[*o.InsumoID]:
			invalidos.Add(campo+".insumo_id", catalogo.Insumos.NoAsignado())
		case o.InsumoID != nil && (o.Cantidad == nil || o.Cantidad.Sign() <= 0):
			invalidos.Add(campo+".cantidad", "Pon cuánto del insumo gasta la opción.")
		}
	}
	if len(invalidos) > 0 {
		return web.InvalidErrors(invalidos), nil
	}

	return nil, nil
}

// DelUsuario trae el grupo de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.ModificadorGrupo, *web.Response) {
	grupo, err := model.FromRoute[models.ModificadorGrupo](r, "modificador")
	if err != nil {
		return grupo, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(grupo.SucursalID) {
		return grupo, web.Abort(http.StatusNotFound)
	}

	return grupo, nil
}

// Listado son los grupos de la carta de la sucursal con sus opciones y en cuántos productos se usan.
func Listado(ctx context.Context, sucursalID int64) ([]models.ModificadorGrupo, error) {
	return model.Query[models.ModificadorGrupo]().WhereEq("sucursal_id", sucursalID).
		WithQuery("opciones", func(q *model.Builder[models.ModificadorOpcion]) *model.Builder[models.ModificadorOpcion] {
			return q.OrderBy("id").With("insumo")
		}).
		WithCount("productos").OrderByDesc("obligatorio").OrderBy("nombre").Get(ctx)
}

// ConOpciones trae el grupo con sus opciones, como lo devuelve la API.
func ConOpciones(ctx context.Context, id int64) (models.ModificadorGrupo, error) {
	return model.Query[models.ModificadorGrupo]().WhereEq("id", id).
		WithQuery("opciones", func(q *model.Builder[models.ModificadorOpcion]) *model.Builder[models.ModificadorOpcion] {
			return q.OrderBy("id")
		}).
		WithCount("productos").First(ctx)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.ModificadorGrupo, *web.Response) {
	var grupo models.ModificadorGrupo
	if err := auth.Authorize(r, models.Can("modificador.create")); err != nil {
		return grupo, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return grupo, fail
	}
	grupo.SucursalID = sucursal.ID

	return guardar(r, grupo, nil)
}

func Actualizar(r *web.Request) (models.ModificadorGrupo, *web.Response) {
	if err := auth.Authorize(r, models.Can("modificador.edit")); err != nil {
		return models.ModificadorGrupo{}, web.Fail(err)
	}

	grupo, fail := DelUsuario(r)
	if fail != nil {
		return grupo, fail
	}

	existentes, err := model.Query[models.ModificadorOpcion]().WhereEq("modificador_grupo_id", grupo.ID).Get(r)
	if err != nil {
		return grupo, web.Fail(err)
	}

	return guardar(r, grupo, existentes)
}

func Eliminar(r *web.Request) (models.ModificadorGrupo, *web.Response) {
	if err := auth.Authorize(r, models.Can("modificador.delete")); err != nil {
		return models.ModificadorGrupo{}, web.Fail(err)
	}

	grupo, fail := DelUsuario(r)
	if fail != nil {
		return grupo, fail
	}

	if err := model.Delete(r, &grupo); err != nil {
		return grupo, web.Fail(err)
	}

	return grupo, nil
}

// guardar valida y guarda el grupo con sus opciones: edita las que vienen con id, crea las nuevas y
// borra las que ya no vienen. Lo ya pedido no cambia: cada plato guarda su copia.
func guardar(r *web.Request, grupo models.ModificadorGrupo, existentes []models.ModificadorOpcion) (models.ModificadorGrupo, *web.Response) {
	form := GrupoForm{sucursalID: grupo.SucursalID}
	if grupo.ID != 0 {
		form.actual = &grupo
	}
	if err := r.ValidateInto(&form); err != nil {
		return grupo, web.Fail(err)
	}
	fail, err := form.revisar(r, existentes)
	if err != nil {
		return grupo, web.Fail(err)
	}
	if fail != nil {
		return grupo, fail
	}

	grupo.Nombre = strings.TrimSpace(form.Nombre)
	grupo.Minimo, grupo.Maximo, grupo.Obligatorio = form.Minimo, form.Maximo, form.Obligatorio
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := crearOGuardar(ctx, &grupo); err != nil {
			return err
		}

		quedan := map[int64]bool{}
		for _, o := range form.Opciones {
			opcion := models.ModificadorOpcion{ModificadorGrupoID: grupo.ID}
			if o.ID != nil {
				opcion.ID = *o.ID
				quedan[*o.ID] = true
			}
			opcion.Nombre = strings.TrimSpace(o.Nombre)
			opcion.Precio = o.Precio.Round(2)
			opcion.InsumoID, opcion.Cantidad, opcion.Activo = o.InsumoID, nil, o.Activo
			if o.InsumoID != nil {
				opcion.Cantidad = new(o.Cantidad.Round(3))
			}
			if err := guardarOpcion(ctx, opcion); err != nil {
				return err
			}
		}

		for _, o := range existentes {
			if !quedan[o.ID] {
				if err := model.Delete(ctx, &o); err != nil {
					return err
				}
			}
		}

		return nil
	})
	if err != nil {
		return grupo, web.Fail(err)
	}

	return grupo, nil
}

func crearOGuardar(ctx context.Context, grupo *models.ModificadorGrupo) error {
	if grupo.ID == 0 {
		return model.Create(ctx, grupo)
	}

	return model.Save(ctx, grupo)
}

func guardarOpcion(ctx context.Context, opcion models.ModificadorOpcion) error {
	if opcion.ID == 0 {
		return model.Create(ctx, &opcion)
	}

	_, err := model.Query[models.ModificadorOpcion]().WhereEq("id", opcion.ID).Update(ctx, db.Values{
		"nombre": opcion.Nombre, "precio": opcion.Precio, "insumo_id": opcion.InsumoID,
		"cantidad": opcion.Cantidad, "activo": opcion.Activo,
	})

	return err
}

func Store(r *web.Request) *web.Response {
	grupo, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Grupo de modificadores creado")

	return web.RedirectRoute("productos.show", "sucursal", grupo.SucursalID)
}

func Update(r *web.Request) *web.Response {
	grupo, fail := Actualizar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Grupo de modificadores actualizado")

	return web.RedirectRoute("productos.show", "sucursal", grupo.SucursalID)
}

func Destroy(r *web.Request) *web.Response {
	grupo, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Grupo de modificadores eliminado")

	return web.RedirectRoute("productos.show", "sucursal", grupo.SucursalID)
}
