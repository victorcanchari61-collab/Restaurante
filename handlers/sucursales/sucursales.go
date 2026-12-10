package sucursales

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type SucursalForm struct {
	Nombre    string `json:"nombre"`
	Direccion string `json:"direccion"`
	// Para las guías de remisión: el ubigeo del local y su código de establecimiento anexo en SUNAT.
	Ubigeo                *string         `json:"ubigeo"`
	CodigoEstablecimiento *string         `json:"codigo_establecimiento"`
	Telefono              *string         `json:"telefono"`
	Horarios              *string         `json:"horarios"`
	Impuesto              numeric.Decimal `json:"impuesto"`
	Activo                bool            `json:"activo"`
}

func (f *SucursalForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(255)).Label("nombre"),
		rule.Field(&f.Direccion, reglas.Requerido, reglas.MaxTexto(255)).Label("dirección"),
		rule.Field(&f.Ubigeo, reglas.Formato(`^\d{6}$`, "El ubigeo tiene 6 dígitos.")).Label("ubigeo"),
		rule.Field(&f.CodigoEstablecimiento,
			reglas.Formato(`^\d{4}$`, "El código de establecimiento tiene 4 dígitos (0000 es el domicilio fiscal)."),
		).Label("código de establecimiento"),
		rule.Field(&f.Telefono, reglas.MaxTexto(30)).Label("teléfono"),
		rule.Field(&f.Horarios, reglas.MaxTexto(255)).Label("horarios"),
		rule.Field(&f.Impuesto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(100)).
			Label("impuesto").
			Invalid(reglas.NoEsNumero),
	)
}

func (f *SucursalForm) Fill(s *models.Sucursal) {
	s.Nombre = f.Nombre
	s.Direccion = f.Direccion
	s.Ubigeo = f.Ubigeo
	s.CodigoEstablecimiento = f.CodigoEstablecimiento
	s.Telefono = f.Telefono
	s.Horarios = f.Horarios
	s.Impuesto = f.Impuesto
	s.Activo = f.Activo
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.list")); err != nil {
		return web.Fail(err)
	}

	sucursales, err := model.Query[models.Sucursal]().WithCount("users").OrderBy("nombre").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Sucursales/Index", inertia.Props{"sucursales": sucursales})
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.create")); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SucursalForm]()
	if err != nil {
		return web.Fail(err)
	}

	var sucursal models.Sucursal
	form.Fill(&sucursal)
	if err := model.Create(r, &sucursal); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sucursal creada")

	return web.RedirectRoute("sucursales.index")
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.edit")); err != nil {
		return web.Fail(err)
	}

	sucursal, err := model.FromRoute[models.Sucursal](r, "sucursal")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SucursalForm]()
	if err != nil {
		return web.Fail(err)
	}

	form.Fill(&sucursal)
	if err := model.Save(r, &sucursal); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sucursal actualizada")

	return web.RedirectRoute("sucursales.index")
}

// SinCarta responde 422 si la sucursal aún tiene productos, categorías o estaciones: su carta se
// vacía antes de eliminarla.
func SinCarta(r *web.Request, sucursalID int64) *web.Response {
	for _, tabla := range []string{"productos", "categorias", "estaciones"} {
		hay, err := db.Table(tabla).WhereEq("sucursal_id", sucursalID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if hay {
			return web.Invalid("sucursal", "Esta sucursal tiene carta: elimina sus productos, categorías y estaciones primero.")
		}
	}

	return nil
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("sucursal.delete")); err != nil {
		return web.Fail(err)
	}

	sucursal, err := model.FromRoute[models.Sucursal](r, "sucursal")
	if err != nil {
		return web.Fail(err)
	}
	if fail := SinCarta(r, sucursal.ID); fail != nil {
		return fail
	}

	if err := model.Delete(r, &sucursal); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Sucursal eliminada")

	return web.RedirectRoute("sucursales.index")
}
