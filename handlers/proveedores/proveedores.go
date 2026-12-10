// Package proveedores es la agenda de a quién se le compra: una sola para la empresa (un proveedor
// por RUC), con cada proveedor asignado a las sucursales que le compran.
package proveedores

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type ProveedorForm struct {
	TipoDoc         string  `json:"tipo_doc"`
	NumDoc          *string `json:"num_doc"`
	RazonSocial     string  `json:"razon_social"`
	NombreComercial *string `json:"nombre_comercial"`
	Rubro           string  `json:"rubro"`
	Telefono        *string `json:"telefono"`
	Email           *string `json:"email"`
	Direccion       *string `json:"direccion"`
	Contacto        *string `json:"contacto"`
	DiasCredito     int     `json:"dias_credito"`
	// Buen contribuyente o agente de retención o percepción: no se le retiene.
	ExentoRetencion bool    `json:"exento_retencion"`
	Activo          bool    `json:"activo"`
	Sucursales      []int64 `json:"sucursales"`

	actual *models.Proveedor
}

func (f *ProveedorForm) Rules() validation.Rules {
	ruc := f.TipoDoc == "ruc"
	dni := f.TipoDoc == "dni"
	return validation.For(f,
		rule.Field(&f.TipoDoc, reglas.Requerido, reglas.Opcion(models.DocsProveedor...)).Label("tipo de documento"),
		rule.Field(&f.NumDoc,
			rule.When(ruc || dni, reglas.Requerido),
			rule.When(ruc, reglas.Formato(`^(10|15|17|20)\d{9}$`, "El RUC tiene 11 dígitos y empieza con 10, 15, 17 o 20.")),
			rule.When(dni, reglas.Formato(`^\d{8}$`, "El DNI tiene 8 dígitos.")),
			reglas.MaxTexto(15),
			model.Unique[models.Proveedor]().Ignore(f.actual).Message("Ya hay un proveedor con ese documento."),
		).Label("número de documento"),
		rule.Field(&f.RazonSocial, reglas.Requerido, reglas.MaxTexto(150)).Label("razón social"),
		rule.Field(&f.NombreComercial, reglas.MaxTexto(150)).Label("nombre comercial"),
		rule.Field(&f.Rubro, reglas.Requerido, reglas.Opcion(models.RubrosProveedor...)).Label("rubro"),
		rule.Field(&f.Telefono, reglas.MaxTexto(20)).Label("teléfono"),
		rule.Field(&f.Email, rule.Email, reglas.MaxTexto(120)).Label("correo"),
		rule.Field(&f.Direccion, reglas.MaxTexto(200)).Label("dirección"),
		rule.Field(&f.Contacto, reglas.MaxTexto(100)).Label("contacto"),
		rule.Field(&f.DiasCredito, reglas.MinNumero(0), reglas.MaxNumero(365)).Label("días de crédito").Invalid(reglas.NoEsNumero),
		catalogo.ReglaSucursales(&f.Sucursales),
	)
}

func (f *ProveedorForm) Fill(p *models.Proveedor) {
	p.TipoDoc = f.TipoDoc
	p.NumDoc = activos.Limpio(f.NumDoc)
	p.RazonSocial = strings.TrimSpace(f.RazonSocial)
	p.NombreComercial = activos.Limpio(f.NombreComercial)
	p.Rubro = f.Rubro
	p.Telefono = activos.Limpio(f.Telefono)
	p.Email = activos.Limpio(f.Email)
	p.Direccion = activos.Limpio(f.Direccion)
	p.Contacto = activos.Limpio(f.Contacto)
	p.DiasCredito = f.DiasCredito
	p.ExentoRetencion = f.ExentoRetencion
	p.Activo = f.Activo
}

// Listado trae los proveedores con sus sucursales, de la sucursal pedida (?sucursal=) o de la del
// usuario si tiene una fija.
func Listado(r *web.Request) ([]models.Proveedor, catalogo.Filtro, error) {
	consulta, filtro := catalogo.Filtrar(r, catalogo.Proveedores,
		model.Query[models.Proveedor]().WithCount("compras").With("sucursales").OrderBy("razon_social"))
	proveedores, err := consulta.Get(r)

	return proveedores, filtro, err
}

// guardar crea o actualiza el proveedor y lo deja asignado a sus sucursales.
func guardar(r *web.Request, proveedor *models.Proveedor, actuales []int64) *web.Response {
	form := ProveedorForm{}
	if proveedor.ID != 0 {
		form.actual = proveedor
	}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}
	sucursales, fail := catalogo.Elegir(r, form.Sucursales, actuales, proveedor.ID == 0)
	if fail != nil {
		return fail
	}

	form.Fill(proveedor)
	err := db.Transaction(r, func(ctx context.Context) error {
		if proveedor.ID == 0 {
			if err := model.Create(ctx, proveedor); err != nil {
				return err
			}
		} else if err := model.Save(ctx, proveedor); err != nil {
			return err
		}

		return catalogo.Proveedores.Guardar(ctx, proveedor.ID, sucursales)
	})
	if err == nil {
		err = model.Load(r, proveedor, "sucursales")
	}
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Proveedor, *web.Response) {
	var proveedor models.Proveedor
	if err := auth.Authorize(r, models.Can("proveedor.create")); err != nil {
		return proveedor, web.Fail(err)
	}

	return proveedor, guardar(r, &proveedor, nil)
}

func Actualizar(r *web.Request) (models.Proveedor, *web.Response) {
	if err := auth.Authorize(r, models.Can("proveedor.edit")); err != nil {
		return models.Proveedor{}, web.Fail(err)
	}

	proveedor, err := model.FromRoute[models.Proveedor](r, "proveedor")
	if err != nil {
		return proveedor, web.Fail(err)
	}
	actuales, fail := catalogo.Proveedores.DelUsuario(r, proveedor.ID)
	if fail != nil {
		return proveedor, fail
	}

	return proveedor, guardar(r, &proveedor, actuales)
}

// Eliminar borra un proveedor sin compras; con compras, se desactiva.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("proveedor.delete")); err != nil {
		return web.Fail(err)
	}

	proveedor, err := model.FromRoute[models.Proveedor](r, "proveedor")
	if err != nil {
		return web.Fail(err)
	}
	sucursales, fail := catalogo.Proveedores.DelUsuario(r, proveedor.ID)
	if fail != nil {
		return fail
	}
	if fail := catalogo.PuedeBorrar(r, sucursales, "proveedor"); fail != nil {
		return fail
	}

	usado, err := model.Query[models.Compra]().WhereEq("proveedor_id", proveedor.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usado {
		return web.Invalid("proveedor", "Este proveedor ya tiene compras; desactívalo en vez de borrarlo.")
	}

	if err := model.Delete(r, &proveedor); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("proveedor.list")); err != nil {
		return web.Fail(err)
	}

	proveedores, filtro, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Proveedores/Index", inertia.Props{
		"proveedores":     proveedores,
		"rubros":          models.RubrosProveedor,
		"sucursales":      sucursales,
		"sucursal_activa": sucursalactiva.Elegida(r, sucursales),
		"filtros":         filtro,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Proveedor creado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Proveedor actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Proveedor eliminado")

	return web.Back()
}
