// Package cupones guarda los códigos de descuento que el cliente presenta al pagar: uno por código
// para toda la empresa, que vale solo en las sucursales a las que se asigna.
package cupones

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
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

type CuponForm struct {
	Codigo      string          `json:"codigo"`
	Descripcion *string         `json:"descripcion"`
	Tipo        string          `json:"tipo"`
	Valor       numeric.Decimal `json:"valor"`
	Minimo      numeric.Decimal `json:"minimo"`
	UsosMax     *int            `json:"usos_max"`
	Desde       *date.Date      `json:"desde"`
	Hasta       *date.Date      `json:"hasta"`
	Activo      bool            `json:"activo"`
	Sucursales  []int64         `json:"sucursales"`

	actual *models.Cupon
}

func (f *CuponForm) Rules() validation.Rules {
	tope := 99999
	if f.Tipo == models.CuponPorcentaje {
		tope = 100
	}

	return validation.For(f,
		rule.Field(&f.Codigo,
			reglas.Requerido,
			reglas.Formato(`^\s*[A-Za-z0-9_-]{3,30}\s*$`, "Usa de 3 a 30 letras, números, - o _ (sin espacios)."),
			model.Unique[models.Cupon]().Ignore(f.actual).Message("Ya hay un cupón con ese código."),
		).Label("código"),
		rule.Field(&f.Descripcion, reglas.MaxTexto(150)).Label("descripción"),
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.TiposCupon...)).Label("tipo"),
		rule.Field(&f.Valor, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(tope)).Label("valor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Minimo, reglas.MinNumero(0), reglas.MaxNumero(99999)).Label("mínimo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.UsosMax, reglas.MinNumero(1), reglas.MaxNumero(1000000)).Label("usos").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Desde).Label("desde").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Hasta).Label("hasta").Invalid("Escribe una fecha válida."),
		catalogo.ReglaSucursales(&f.Sucursales),
	)
}

func (f *CuponForm) Fill(c *models.Cupon) {
	c.Codigo = strings.ToUpper(strings.TrimSpace(f.Codigo))
	c.Descripcion = activos.Limpio(f.Descripcion)
	c.Tipo = f.Tipo
	c.Valor = f.Valor.Round(2)
	c.Minimo = f.Minimo.Round(2)
	c.UsosMax = f.UsosMax
	c.Desde, c.Hasta = f.Desde, f.Hasta
	c.Activo = f.Activo
}

// Listado trae los cupones con sus sucursales, de la sucursal pedida (?sucursal=) o de la del usuario
// si tiene una fija.
func Listado(r *web.Request) ([]models.Cupon, catalogo.Filtro, error) {
	consulta, filtro := catalogo.Filtrar(r, catalogo.Cupones,
		model.Query[models.Cupon]().With("sucursales").OrderByDesc("activo").OrderBy("codigo"))
	cupones, err := consulta.Get(r)

	return cupones, filtro, err
}

// guardar crea o actualiza el cupón y lo deja asignado a las sucursales donde vale.
func guardar(r *web.Request, cupon *models.Cupon, actuales []int64) *web.Response {
	form := CuponForm{}
	if cupon.ID != 0 {
		form.actual = cupon
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	if form.Valor.Sign() <= 0 {
		return web.Invalid("valor", "El valor debe ser mayor que 0.")
	}
	if form.Desde != nil && form.Hasta != nil && form.Hasta.Before(*form.Desde) {
		return web.Invalid("hasta", "La fecha final es antes de la inicial.")
	}
	sucursales, fail := catalogo.Elegir(r, form.Sucursales, actuales, cupon.ID == 0)
	if fail != nil {
		return fail
	}

	form.Fill(cupon)
	err := db.Transaction(r, func(ctx context.Context) error {
		if cupon.ID == 0 {
			if err := model.Create(ctx, cupon); err != nil {
				return err
			}
		} else if err := model.Save(ctx, cupon); err != nil {
			return err
		}

		return catalogo.Cupones.Guardar(ctx, cupon.ID, sucursales)
	})
	if err == nil {
		err = model.Load(r, cupon, "sucursales")
	}
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Cupon, *web.Response) {
	var cupon models.Cupon
	if err := auth.Authorize(r, models.Can("cupon.create")); err != nil {
		return cupon, web.Fail(err)
	}

	return cupon, guardar(r, &cupon, nil)
}

func Actualizar(r *web.Request) (models.Cupon, *web.Response) {
	if err := auth.Authorize(r, models.Can("cupon.edit")); err != nil {
		return models.Cupon{}, web.Fail(err)
	}

	cupon, err := model.FromRoute[models.Cupon](r, "cupon")
	if err != nil {
		return cupon, web.Fail(err)
	}
	actuales, fail := catalogo.Cupones.DelUsuario(r, cupon.ID)
	if fail != nil {
		return cupon, fail
	}

	return cupon, guardar(r, &cupon, actuales)
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cupon.delete")); err != nil {
		return web.Fail(err)
	}

	cupon, err := model.FromRoute[models.Cupon](r, "cupon")
	if err != nil {
		return web.Fail(err)
	}
	sucursales, fail := catalogo.Cupones.DelUsuario(r, cupon.ID)
	if fail != nil {
		return fail
	}
	if fail := catalogo.PuedeBorrar(r, sucursales, "cupon"); fail != nil {
		return fail
	}
	if cupon.Usos > 0 {
		return web.Invalid("cupon", "Este cupón ya se usó; desactívalo en vez de borrarlo.")
	}
	if err := model.Delete(r, &cupon); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cupon.list")); err != nil {
		return web.Fail(err)
	}

	cupones, filtro, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cupones/Index", inertia.Props{
		"cupones":         cupones,
		"tipos":           models.TiposCupon,
		"hoy":             date.Of(models.Ahora()),
		"sucursales":      sucursales,
		"sucursal_activa": sucursalactiva.Elegida(r, sucursales),
		"filtros":         filtro,
	})
}

func Store(r *web.Request) *web.Response {
	cupon, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cupón "+cupon.Codigo+" creado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cupón actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cupón eliminado")

	return web.Back()
}
