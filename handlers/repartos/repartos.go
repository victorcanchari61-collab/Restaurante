// Package repartos sigue los pedidos delivery de la sucursal: quién los lleva, si ya salieron y si
// llegaron, y cuánto tiene que rendir cada repartidor.
package repartos

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/sucursalactiva"
	"app/handlers/zonas"
	"app/models"
	"app/reglas"
)

type RepartoForm struct {
	Estado       string `json:"estado"`
	RepartidorID *int64 `json:"repartidor_id"`
	ZonaID       *int64 `json:"zona_id"`
}

func (f *RepartoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Estado, reglas.Requerido, reglas.Opcion(models.EstadosReparto...)).Label("estado"),
		rule.Field(&f.RepartidorID).Label("repartidor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ZonaID).Label("zona").Invalid(reglas.NoEsNumero),
	)
}

// Tablero son los pedidos delivery de la sucursal que siguen en curso, más todos los de hoy,
// con su zona, su repartidor y sus platos.
func Tablero(ctx context.Context, sucursalID int64) ([]models.Pedido, error) {
	ahora := models.Ahora()
	hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ahora.Location())

	return model.Query[models.Pedido]().
		WhereEq("sucursal_id", sucursalID).WhereEq("tipo", models.PedidoDelivery).
		WhereNe("estado", models.PedidoAnulado).
		WhereRaw("(estado in (?, ?) or reparto <> ? or created_at >= ?)",
			models.PedidoAbierto, models.PedidoPorCobrar, models.RepartoEntregado, hoy).
		With("zona", "repartidor", "items").
		OrderBy("id").
		Get(ctx)
}

// Repartidores son los empleados activos de la sucursal con cargo delivery.
func Repartidores(ctx context.Context, sucursalID int64) ([]models.Empleado, error) {
	return model.Query[models.Empleado]().
		WhereEq("sucursal_id", sucursalID).WhereEq("cargo", models.CargoRepartidor).WhereEq("activo", true).
		OrderBy("nombre").Get(ctx)
}

// Mover cambia el reparto de un pedido delivery; lo comparten la web y la API.
func Mover(r *web.Request) (models.Pedido, *web.Response) {
	if err := auth.Authorize(r, models.Can("reparto.estado")); err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	pedido, err := model.FromRoute[models.Pedido](r, "pedido")
	if err != nil {
		return pedido, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(pedido.SucursalID) {
		return pedido, web.Abort(http.StatusNotFound)
	}

	form, err := r.Validate[RepartoForm]()
	if err != nil {
		return pedido, web.Fail(err)
	}

	switch {
	case pedido.Tipo != models.PedidoDelivery:
		return pedido, web.Invalid("estado", "Este pedido no es delivery.")
	case pedido.Estado == models.PedidoAnulado:
		return pedido, web.Invalid("estado", "Este pedido fue anulado.")
	case form.Estado != models.RepartoPreparando && form.RepartidorID == nil:
		return pedido, web.Invalid("repartidor_id", "Elige quién lleva el pedido.")
	}

	if form.RepartidorID != nil {
		deAqui, err := model.Query[models.Empleado]().
			WhereEq("id", *form.RepartidorID).WhereEq("sucursal_id", pedido.SucursalID).WhereEq("activo", true).Exists(r)
		if err != nil {
			return pedido, web.Fail(err)
		}
		if !deAqui {
			return pedido, web.Invalid("repartidor_id", "Ese repartidor no trabaja en esta sucursal.")
		}
	}

	// Cambiar de zona cambia el envío, así que solo se puede antes de cobrar.
	switch {
	case mismo(form.ZonaID, pedido.ZonaID):
	case pedido.Estado == models.PedidoPagado:
		return pedido, web.Invalid("zona_id", "La cuenta ya se cobró: no se puede cambiar la zona.")
	case form.ZonaID == nil:
		pedido.ZonaID, pedido.Envio = nil, numeric.Decimal{}
	default:
		zona, fail, err := zonas.Elegible(r, *form.ZonaID, pedido.SucursalID)
		if err != nil {
			return pedido, web.Fail(err)
		}
		if fail != nil {
			return pedido, fail
		}
		pedido.ZonaID, pedido.Envio = &zona.ID, zona.Tarifa
	}

	ahora := time.Now()
	pedido.Reparto, pedido.RepartidorID = &form.Estado, form.RepartidorID
	switch form.Estado {
	case models.RepartoPreparando:
		pedido.SalioEn, pedido.EntregadoEn = nil, nil
	case models.RepartoEnCamino:
		pedido.SalioEn, pedido.EntregadoEn = cuando(pedido.SalioEn, ahora), nil
	case models.RepartoEntregado:
		pedido.SalioEn, pedido.EntregadoEn = cuando(pedido.SalioEn, ahora), cuando(pedido.EntregadoEn, ahora)
	}

	if err := model.Save(r, &pedido); err != nil {
		return pedido, web.Fail(err)
	}

	return pedido, nil
}

func mismo(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func cuando(t *time.Time, ahora time.Time) *time.Time {
	if t != nil {
		return t
	}

	return &ahora
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reparto.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "delivery.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reparto.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		pedidos      []models.Pedido
		sucursales   []models.Sucursal
		repartidores []models.Empleado
		lista        []models.Zona
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			pedidos, err = Tablero(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			repartidores, err = Repartidores(ctx, sucursal.ID)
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

	return inertia.Render("Delivery/Index", inertia.Props{
		"sucursal":     sucursal,
		"sucursales":   sucursales,
		"pedidos":      pedidos,
		"repartidores": repartidores,
		"zonas":        lista,
	})
}

var avisos = map[string]string{
	models.RepartoPreparando: "Pedido #%d en preparación",
	models.RepartoEnCamino:   "Pedido #%d en camino",
	models.RepartoEntregado:  "Pedido #%d entregado",
}

func Update(r *web.Request) *web.Response {
	pedido, fail := Mover(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf(avisos[*pedido.Reparto], pedido.ID))

	return web.Back()
}
