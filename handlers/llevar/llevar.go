// Package llevar atiende los pedidos sin mesa: para llevar y delivery.
package llevar

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/clientes"
	"app/handlers/sucursalactiva"
	"app/handlers/zonas"
	"app/models"
	"app/reglas"
)

type LlevarForm struct {
	ClienteID     *int64  `json:"cliente_id"`
	Tipo          string  `json:"tipo"`
	ClienteNombre string  `json:"cliente_nombre"`
	Telefono      *string `json:"telefono"`
	Direccion     *string `json:"direccion"`
	ZonaID        *int64  `json:"zona_id"`
}

func (f *LlevarForm) Rules() validation.Rules {
	delivery := f.Tipo == models.PedidoDelivery

	return validation.For(f,
		rule.Field(&f.ClienteID, model.Exists[models.Cliente]().Message("Ese cliente no existe.")).
			Label("cliente").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.PedidoParaLlevar, models.PedidoDelivery)).Label("tipo"),
		rule.Field(&f.ClienteNombre, reglas.Requerido, reglas.MaxTexto(150)).Label("cliente"),
		rule.Field(&f.Telefono, rule.When(delivery, reglas.Requerido), reglas.MaxTexto(30)).Label("teléfono"),
		rule.Field(&f.Direccion, rule.When(delivery, reglas.Requerido), reglas.MaxTexto(255)).Label("dirección"),
		rule.Field(&f.ZonaID).Label("zona").Invalid(reglas.NoEsNumero),
	)
}

// EnCurso lista los pedidos para llevar y delivery de la sucursal que aún no se cobran, con sus platos.
func EnCurso(ctx context.Context, sucursalID int64) ([]models.Pedido, error) {
	return model.Query[models.Pedido]().
		WhereEq("sucursal_id", sucursalID).
		WhereIn("tipo", []string{models.PedidoParaLlevar, models.PedidoDelivery}).
		WhereIn("estado", []string{models.PedidoAbierto, models.PedidoPorCobrar}).
		With("user", "items", "zona").
		OrderBy("id").
		Get(ctx)
}

// Abrir crea un pedido para llevar o delivery en la sucursal de la ruta.
func Abrir(r *web.Request) (models.Pedido, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.create")); err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return models.Pedido{}, fail
	}

	form, err := r.Validate[LlevarForm]()
	if err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	nombre := strings.TrimSpace(form.ClienteNombre)
	pedido := models.Pedido{
		SucursalID:    sucursal.ID,
		UserID:        models.CurrentUser(r).ID,
		Tipo:          form.Tipo,
		Estado:        models.PedidoAbierto,
		Personas:      1,
		ClienteNombre: &nombre,
		Telefono:      limpio(form.Telefono),
	}
	if form.Tipo == models.PedidoDelivery {
		pedido.Direccion = limpio(form.Direccion)
		reparto := models.RepartoPreparando
		pedido.Reparto = &reparto
		if form.ZonaID != nil {
			zona, fail, err := zonas.Elegible(r, *form.ZonaID, sucursal.ID)
			if err != nil {
				return pedido, web.Fail(err)
			}
			if fail != nil {
				return pedido, fail
			}
			pedido.ZonaID, pedido.Envio = &zona.ID, zona.Tarifa
		}
	}
	pedido.ClienteID = form.ClienteID
	if pedido.ClienteID == nil {
		if pedido.ClienteID, err = clientes.PorTelefono(r, nombre, pedido.Telefono, pedido.Direccion); err != nil {
			return pedido, web.Fail(err)
		}
	}
	if err := model.Create(r, &pedido); err != nil {
		return pedido, web.Fail(err)
	}

	return pedido, nil
}

func limpio(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)

	return &t
}

// Index lleva a los pedidos para llevar de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "llevar.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		pedidos    []models.Pedido
		sucursales []models.Sucursal
		frecuentes []models.Cliente
		lista      []models.Zona
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			pedidos, err = EnCurso(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			frecuentes, err = clientes.Frecuentes(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			lista, err = zonas.DeLaSucursal(ctx, sucursal.ID, true)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Llevar/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"pedidos":    pedidos,
		"clientes":   frecuentes,
		"zonas":      lista,
	})
}

func Store(r *web.Request) *web.Response {
	pedido, fail := Abrir(r)
	if fail != nil {
		return fail
	}

	return web.RedirectRoute("pedidos.show", "pedido", pedido.ID)
}
