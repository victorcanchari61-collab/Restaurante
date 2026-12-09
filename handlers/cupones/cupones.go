// Package cupones guarda los códigos de descuento que el cliente presenta al pagar.
package cupones

import (
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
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

func Listado(r *web.Request) ([]models.Cupon, error) {
	return model.Query[models.Cupon]().OrderByDesc("activo").OrderBy("codigo").Get(r)
}

func guardar(r *web.Request, cupon *models.Cupon, crear bool) *web.Response {
	form := CuponForm{}
	if !crear {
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

	form.Fill(cupon)
	var err error
	if crear {
		err = model.Create(r, cupon)
	} else {
		err = model.Save(r, cupon)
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

	return cupon, guardar(r, &cupon, true)
}

func Actualizar(r *web.Request) (models.Cupon, *web.Response) {
	if err := auth.Authorize(r, models.Can("cupon.edit")); err != nil {
		return models.Cupon{}, web.Fail(err)
	}

	cupon, err := model.FromRoute[models.Cupon](r, "cupon")
	if err != nil {
		return cupon, web.Fail(err)
	}

	return cupon, guardar(r, &cupon, false)
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cupon.delete")); err != nil {
		return web.Fail(err)
	}

	cupon, err := model.FromRoute[models.Cupon](r, "cupon")
	if err != nil {
		return web.Fail(err)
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

	cupones, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Cupones/Index", inertia.Props{
		"cupones": cupones,
		"tipos":   models.TiposCupon,
		"hoy":     date.Of(models.Ahora()),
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
