// Package detracciones mantiene el catálogo de bienes y servicios sujetos a detracción (SPOT) con su
// porcentaje y el monto desde el que aplica. Lo usan las compras y las facturas que se emiten.
package detracciones

import (
	"context"
	"strings"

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

type CodigoForm struct {
	Codigo      string          `json:"codigo"`
	Descripcion string          `json:"descripcion"`
	Porcentaje  numeric.Decimal `json:"porcentaje"`
	Minimo      numeric.Decimal `json:"minimo"`
	Activo      bool            `json:"activo"`
}

func (f *CodigoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Codigo, reglas.Requerido, reglas.Formato(`^\d{3}$`, "El código tiene 3 dígitos (catálogo 54).")).Label("código"),
		rule.Field(&f.Descripcion, reglas.Requerido, reglas.MaxTexto(150)).Label("descripción"),
		rule.Field(&f.Porcentaje, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(100)).
			Label("porcentaje").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Minimo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("monto mínimo").Invalid(reglas.NoEsNumero),
	)
}

func (f *CodigoForm) Fill(c *models.DetraccionCodigo) {
	c.Codigo = f.Codigo
	c.Descripcion = strings.TrimSpace(f.Descripcion)
	c.Porcentaje = f.Porcentaje.Round(2)
	c.Minimo = f.Minimo.Round(2)
	c.Activo = f.Activo
}

// Catalogo trae todos los códigos, los activos primero.
func Catalogo(ctx context.Context) ([]models.DetraccionCodigo, error) {
	return model.Query[models.DetraccionCodigo]().OrderByDesc("activo").OrderBy("codigo").Get(ctx)
}

// Activos son los códigos que se pueden elegir al registrar una compra o emitir una factura.
func Activos(ctx context.Context) ([]models.DetraccionCodigo, error) {
	return model.Query[models.DetraccionCodigo]().WhereEq("activo", true).OrderBy("codigo").Get(ctx)
}

// Buscar trae el código activo; nil si no existe o está desactivado.
func Buscar(ctx context.Context, codigo string) (*models.DetraccionCodigo, error) {
	c, err := model.Query[models.DetraccionCodigo]().WhereEq("codigo", codigo).WhereEq("activo", true).First(ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &c, nil
}

// Guardar, Eliminar los comparten la web y la API; sin código en la ruta, Guardar crea uno nuevo.
func Guardar(r *web.Request) (models.DetraccionCodigo, *web.Response) {
	var codigo models.DetraccionCodigo
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return codigo, web.Fail(err)
	}

	nuevo := r.PathValue("detraccion") == ""
	if !nuevo {
		var err error
		if codigo, err = model.FromRoute[models.DetraccionCodigo](r, "detraccion"); err != nil {
			return codigo, web.Fail(err)
		}
	}

	form, err := r.Validate[CodigoForm]()
	if err != nil {
		return codigo, web.Fail(err)
	}
	repetido, err := model.Query[models.DetraccionCodigo]().WhereEq("codigo", form.Codigo).WhereNe("id", codigo.ID).Exists(r)
	if err != nil {
		return codigo, web.Fail(err)
	}
	if repetido {
		return codigo, web.Invalid("codigo", "Ese código ya está en el catálogo.")
	}

	form.Fill(&codigo)
	if nuevo {
		err = model.Create(r, &codigo)
	} else {
		err = model.Save(r, &codigo)
	}
	if err != nil {
		return codigo, web.Fail(err)
	}

	return codigo, nil
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("facturacion.config")); err != nil {
		return web.Fail(err)
	}

	codigo, err := model.FromRoute[models.DetraccionCodigo](r, "detraccion")
	if err != nil {
		return web.Fail(err)
	}

	enCompras, err := model.Query[models.Compra]().WhereEq("detraccion_codigo", codigo.Codigo).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	enVentas, err := model.Query[models.Comprobante]().WhereEq("detraccion_codigo", codigo.Codigo).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if enCompras || enVentas {
		return web.Invalid("codigo", "Este código ya se usó; desactívalo en vez de eliminarlo.")
	}

	if err := model.Delete(r, &codigo); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	codigo, fail := Guardar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Código "+codigo.Codigo+" agregado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	codigo, fail := Guardar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Código "+codigo.Codigo+" actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Código eliminado")

	return web.Back()
}
