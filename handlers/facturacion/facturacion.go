// Package facturacion configura la empresa que emite boletas y facturas: sus datos, el modo (beta o
// producción) y la clave SOL. El certificado y las series tienen sus propios paquetes.
package facturacion

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/comprobantes"
	"app/handlers/detracciones"
	"app/models"
	"app/reglas"
	"app/sunat"
)

// Datos de prueba que SUNAT publica para su servidor beta.
const (
	RUCPrueba     = "20000000001"
	UsuarioPrueba = "MODDATOS"
	ClavePrueba   = "moddatos"
)

type EmisorForm struct {
	RUC             string          `json:"ruc"`
	RazonSocial     string          `json:"razon_social"`
	NombreComercial *string         `json:"nombre_comercial"`
	Direccion       string          `json:"direccion"`
	Ubigeo          string          `json:"ubigeo"`
	Departamento    string          `json:"departamento"`
	Provincia       string          `json:"provincia"`
	Distrito        string          `json:"distrito"`
	TasaIGV         numeric.Decimal `json:"tasa_igv"`
	Entorno         string          `json:"entorno"`
	UsuarioSOL      string          `json:"usuario_sol"`
	// Vacía conserva la clave guardada.
	ClaveSOL *string `json:"clave_sol"`
}

func (f *EmisorForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.RUC, reglas.Requerido, rule.Regex(`^(10|15|16|17|20)\d{9}$`).Message("El RUC debe tener 11 dígitos.")).Label("RUC"),
		rule.Field(&f.RazonSocial, reglas.Requerido, reglas.MaxTexto(200)).Label("razón social"),
		rule.Field(&f.NombreComercial, reglas.MaxTexto(200)).Label("nombre comercial"),
		rule.Field(&f.Direccion, reglas.Requerido, reglas.MaxTexto(200)).Label("dirección"),
		rule.Field(&f.Ubigeo, reglas.Requerido, rule.Regex(`^\d{6}$`).Message("El ubigeo tiene 6 dígitos.")).Label("ubigeo"),
		rule.Field(&f.Departamento, reglas.Requerido, reglas.MaxTexto(60)).Label("departamento"),
		rule.Field(&f.Provincia, reglas.Requerido, reglas.MaxTexto(60)).Label("provincia"),
		rule.Field(&f.Distrito, reglas.Requerido, reglas.MaxTexto(60)).Label("distrito"),
		rule.Field(&f.TasaIGV, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(50)).Label("IGV").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Entorno, reglas.Requerido, reglas.Opcion(sunat.Beta, sunat.Produccion)).Label("modo"),
		rule.Field(&f.UsuarioSOL, reglas.Requerido, reglas.MaxTexto(30)).Label("usuario SOL"),
		rule.Field(&f.ClaveSOL, reglas.MaxTexto(60)).Label("clave SOL"),
	)
}

// Sucursal es una sucursal con sus series de comprobantes.
type Sucursal struct {
	ID     int64          `json:"id"`
	Nombre string         `json:"nombre"`
	Series []models.Serie `json:"series"`
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return web.Fail(err)
	}

	var (
		emisor     *models.Emisor
		sucursales []models.Sucursal
		series     []models.Serie
		codigos    []models.DetraccionCodigo
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			emisor, err = comprobantes.EmisorActual(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = model.Query[models.Sucursal]().OrderBy("id").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			series, err = model.Query[models.Serie]().OrderBy("tipo").OrderBy("serie").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			codigos, err = detracciones.Catalogo(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	var logo *string
	if emisor != nil {
		logo = emisor.Logo
	}

	conSeries := make([]Sucursal, len(sucursales))
	for i, s := range sucursales {
		conSeries[i] = Sucursal{ID: s.ID, Nombre: s.Nombre, Series: []models.Serie{}}
		for _, serie := range series {
			if serie.SucursalID == s.ID {
				conSeries[i].Series = append(conSeries[i].Series, serie)
			}
		}
	}

	return inertia.Render("Facturacion/Index", inertia.Props{
		"emisor":          emisor,
		"tieneClave":      emisor != nil && emisor.ClaveSOL != nil,
		"tieneSecretoGre": emisor != nil && emisor.GreClientSecret != nil,
		"listo":           emisor != nil && emisor.Listo(),
		"sucursales":      conSeries,
		"prueba":          map[string]string{"ruc": RUCPrueba, "usuario": UsuarioPrueba, "clave": ClavePrueba},
		"detracciones":    codigos,
		"logo":            logo,
	})
}

// Guardar crea o actualiza la empresa emisora.
func Guardar(r *web.Request) (models.Emisor, *web.Response) {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	form, err := r.Validate[EmisorForm]()
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	actual, err := comprobantes.EmisorActual(r)
	if err != nil {
		return models.Emisor{}, web.Fail(err)
	}

	e := models.Emisor{}
	if actual != nil {
		e = *actual
	}
	if form.ClaveSOL != nil && *form.ClaveSOL != "" {
		clave := crypt.NewEncrypted(*form.ClaveSOL)
		e.ClaveSOL = &clave
	}
	if e.ClaveSOL == nil {
		return e, web.Invalid("clave_sol", "Escribe la clave SOL.")
	}

	e.RUC, e.RazonSocial = form.RUC, strings.ToUpper(strings.TrimSpace(form.RazonSocial))
	e.NombreComercial = nil
	if form.NombreComercial != nil && strings.TrimSpace(*form.NombreComercial) != "" {
		e.NombreComercial = form.NombreComercial
	}
	e.Direccion, e.Ubigeo = form.Direccion, form.Ubigeo
	e.Departamento, e.Provincia, e.Distrito = strings.ToUpper(form.Departamento), strings.ToUpper(form.Provincia), strings.ToUpper(form.Distrito)
	e.TasaIGV, e.Entorno = form.TasaIGV.Round(2), form.Entorno
	usuario := strings.ToUpper(strings.TrimSpace(form.UsuarioSOL))
	e.UsuarioSOL = &usuario

	if actual == nil {
		err = model.Create(r, &e)
	} else {
		err = model.Save(r, &e)
	}
	if err != nil {
		return e, web.Fail(err)
	}

	return e, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Datos de facturación guardados")

	return web.Back()
}
