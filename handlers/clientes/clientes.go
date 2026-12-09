// Package clientes es la agenda de clientes, común a todas las sucursales: para facturarles sin
// volver a escribir su RUC y para el delivery de los que piden seguido.
package clientes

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

	"app/handlers/activos"
	"app/models"
	"app/reglas"
	"app/sunat"
)

type ClienteForm struct {
	TipoDoc    string  `json:"tipo_doc"`
	NumDoc     *string `json:"num_doc"`
	Nombre     string  `json:"nombre"`
	Telefono   *string `json:"telefono"`
	Email      *string `json:"email"`
	Direccion  *string `json:"direccion"`
	Referencia *string `json:"referencia"`
	Nota       *string `json:"nota"`
	Activo     bool    `json:"activo"`
	// Sin límite (o en 0) no se le vende al crédito.
	LimiteCredito *numeric.Decimal `json:"limite_credito"`
	DiasCredito   int              `json:"dias_credito"`

	actual *models.Cliente
}

func (f *ClienteForm) Rules() validation.Rules {
	doc := f.TipoDoc != "otro"
	return validation.For(f,
		rule.Field(&f.TipoDoc, reglas.Requerido, reglas.Opcion(models.DocsCliente...)).Label("tipo de documento"),
		rule.Field(&f.NumDoc,
			rule.When(doc, reglas.Requerido),
			rule.When(f.TipoDoc == "dni", reglas.Formato(`^\d{8}$`, "El DNI tiene 8 dígitos.")),
			rule.When(f.TipoDoc == "ruc", reglas.Formato(`^(10|15|17|20)\d{9}$`, "El RUC tiene 11 dígitos y empieza con 10, 15, 17 o 20.")),
			rule.When(f.TipoDoc == "ce", reglas.Formato(`^[A-Za-z0-9]{6,12}$`, "El carné de extranjería tiene de 6 a 12 caracteres.")),
			reglas.MaxTexto(15),
			model.Unique[models.Cliente]().Ignore(f.actual).Message("Ya hay un cliente con ese documento."),
		).Label("número de documento"),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150)).Label("nombre"),
		rule.Field(&f.Telefono, reglas.MaxTexto(30)).Label("teléfono"),
		rule.Field(&f.Email, rule.Email, reglas.MaxTexto(120)).Label("correo"),
		rule.Field(&f.Direccion, reglas.MaxTexto(255)).Label("dirección"),
		rule.Field(&f.Referencia, reglas.MaxTexto(255)).Label("referencia"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&f.LimiteCredito, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("límite de crédito").Invalid(reglas.NoEsNumero),
		rule.Field(&f.DiasCredito, reglas.MinNumero(0), reglas.MaxNumero(365)).Label("días de crédito").Invalid(reglas.NoEsNumero),
	)
}

func (f *ClienteForm) Fill(c *models.Cliente) {
	c.TipoDoc = f.TipoDoc
	c.NumDoc = activos.Limpio(f.NumDoc)
	if c.NumDoc != nil {
		n := strings.ToUpper(*c.NumDoc)
		c.NumDoc = &n
	}
	c.Nombre = strings.TrimSpace(f.Nombre)
	c.Telefono = activos.Limpio(f.Telefono)
	c.Email = activos.Limpio(f.Email)
	c.Direccion = activos.Limpio(f.Direccion)
	c.Referencia = activos.Limpio(f.Referencia)
	c.Nota = activos.Limpio(f.Nota)
	c.Activo = f.Activo
	c.LimiteCredito, c.DiasCredito = nil, f.DiasCredito
	if f.LimiteCredito != nil && f.LimiteCredito.Sign() > 0 {
		limite := f.LimiteCredito.Round(2)
		c.LimiteCredito = &limite
	}
}

var docDeSunat = map[string]string{sunat.DocDNI: "dni", sunat.DocRUC: "ruc", sunat.DocCE: "ce"}

// PorComprobante guarda (o pone al día) al cliente a quien se le emitió un comprobante con
// documento y devuelve su id; nil para "clientes varios".
func PorComprobante(ctx context.Context, c sunat.Cliente) (*int64, error) {
	tipo, ok := docDeSunat[c.TipoDoc]
	if !ok || c.NumDoc == "" || c.NumDoc == "00000000" {
		return nil, nil
	}

	cliente, err := model.Query[models.Cliente]().WhereEq("num_doc", c.NumDoc).First(ctx)
	if db.IsNotFound(err) {
		cliente = models.Cliente{TipoDoc: tipo, NumDoc: &c.NumDoc, Nombre: c.Nombre, Activo: true}
		if c.Direccion != "" {
			cliente.Direccion = &c.Direccion
		}
		if err := model.Create(ctx, &cliente); err != nil {
			return nil, err
		}
		return &cliente.ID, nil
	}
	if err != nil {
		return nil, err
	}
	cambios := db.Values{"nombre": c.Nombre}
	if c.Direccion != "" {
		cambios["direccion"] = c.Direccion
	}

	return &cliente.ID, model.Update(ctx, &cliente, cambios)
}

// PorTelefono encuentra al cliente de ese teléfono o lo registra; así el delivery de quien vuelve
// a pedir ya tiene su dirección.
func PorTelefono(ctx context.Context, nombre string, telefono, direccion *string) (*int64, error) {
	if telefono == nil {
		return nil, nil
	}

	cliente, err := model.Query[models.Cliente]().WhereEq("telefono", *telefono).OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		cliente = models.Cliente{TipoDoc: "otro", Nombre: nombre, Telefono: telefono, Direccion: direccion, Activo: true}
		if err := model.Create(ctx, &cliente); err != nil {
			return nil, err
		}
		return &cliente.ID, nil
	}
	if err != nil {
		return nil, err
	}
	if direccion != nil && (cliente.Direccion == nil || *cliente.Direccion != *direccion) {
		if err := model.Update(ctx, &cliente, db.Values{"direccion": *direccion}); err != nil {
			return nil, err
		}
	}

	return &cliente.ID, nil
}

// Frecuentes son los clientes activos para elegir al pedir o al cobrar.
func Frecuentes(ctx context.Context) ([]models.Cliente, error) {
	return model.Query[models.Cliente]().WhereEq("activo", true).OrderBy("nombre").Limit(3000).Get(ctx)
}

// ConDocumento son los clientes a quienes se les puede emitir boleta o factura con su documento.
func ConDocumento(ctx context.Context) ([]models.Cliente, error) {
	return model.Query[models.Cliente]().WhereEq("activo", true).WhereNotNull("num_doc").OrderBy("nombre").Limit(3000).Get(ctx)
}

func Listado(r *web.Request) ([]models.Cliente, error) {
	return model.Query[models.Cliente]().WithCount("pedidos").OrderBy("nombre").Get(r)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Cliente, *web.Response) {
	var cliente models.Cliente
	if err := auth.Authorize(r, models.Can("cliente.create")); err != nil {
		return cliente, web.Fail(err)
	}

	form := ClienteForm{}
	if err := r.ValidateInto(&form); err != nil {
		return cliente, web.Fail(err)
	}

	form.Fill(&cliente)
	if err := model.Create(r, &cliente); err != nil {
		return cliente, web.Fail(err)
	}

	return cliente, nil
}

func Actualizar(r *web.Request) (models.Cliente, *web.Response) {
	if err := auth.Authorize(r, models.Can("cliente.edit")); err != nil {
		return models.Cliente{}, web.Fail(err)
	}

	cliente, err := model.FromRoute[models.Cliente](r, "cliente")
	if err != nil {
		return cliente, web.Fail(err)
	}

	form := ClienteForm{actual: &cliente}
	if err := r.ValidateInto(&form); err != nil {
		return cliente, web.Fail(err)
	}

	form.Fill(&cliente)
	if err := model.Save(r, &cliente); err != nil {
		return cliente, web.Fail(err)
	}

	return cliente, nil
}

// Eliminar borra un cliente sin pedidos; con pedidos, se desactiva.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cliente.delete")); err != nil {
		return web.Fail(err)
	}

	cliente, err := model.FromRoute[models.Cliente](r, "cliente")
	if err != nil {
		return web.Fail(err)
	}

	usado, err := model.Query[models.Pedido]().WhereEq("cliente_id", cliente.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if usado {
		return web.Invalid("cliente", "Este cliente ya tiene pedidos; desactívalo en vez de borrarlo.")
	}

	if err := model.Delete(r, &cliente); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("cliente.list")); err != nil {
		return web.Fail(err)
	}

	lista, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Clientes/Index", inertia.Props{"clientes": lista})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cliente creado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cliente actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Cliente eliminado")

	return web.Back()
}
