// Package porcobrar junta lo que deben los clientes por las ventas al crédito en las sucursales del
// usuario, y fía la parte de una cuenta que se cobra al crédito.
package porcobrar

import (
	"context"
	"fmt"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/porpagar"
	"app/handlers/sucursalactiva"
	"app/models"
)

// Deuda es lo que el cliente aún debe de sus ventas al crédito.
func Deuda(ctx context.Context, clienteID int64) (numeric.Decimal, error) {
	var deuda numeric.Decimal
	pendientes, err := model.Query[models.CuentaPorCobrar]().
		WhereEq("cliente_id", clienteID).WhereEq("estado", models.PorCobrarPendiente).Get(ctx)
	for _, c := range pendientes {
		deuda = deuda.Add(c.Saldo())
	}

	return deuda.Round(2), err
}

// Disponible es lo que aún se le puede fiar al cliente: su límite menos lo que debe.
func Disponible(ctx context.Context, cliente models.Cliente) (numeric.Decimal, error) {
	if !cliente.DaCredito() {
		return numeric.Decimal{}, nil
	}
	deuda, err := Deuda(ctx, cliente.ID)

	return cliente.LimiteCredito.Sub(deuda).Round(2), err
}

// Fiar registra lo que el cliente queda debiendo de la cuenta del pedido, si tiene crédito y le
// alcanza. Debe correr en una transacción: bloquea al cliente para que dos cobros a la vez no
// pasen su límite.
func Fiar(ctx context.Context, pedido models.Pedido, clienteID, comprobanteID *int64, monto numeric.Decimal,
	userID int64) (*web.Response, error) {
	if clienteID == nil {
		return web.Invalid("cliente_id", "Elige al cliente que queda debiendo."), nil
	}
	cliente, err := model.Query[models.Cliente]().WhereEq("id", *clienteID).LockForUpdate().First(ctx)
	if err != nil {
		return nil, err
	}
	if !cliente.DaCredito() {
		return web.Invalid("cliente_id", cliente.Nombre+" no tiene crédito."), nil
	}
	disponible, err := Disponible(ctx, cliente)
	if err != nil {
		return nil, err
	}
	if monto.Cmp(disponible) > 0 {
		if disponible.Sign() < 0 {
			disponible = numeric.Decimal{}.Round(2)
		}
		return web.Invalid("pagos", fmt.Sprintf("Pasa el crédito de %s: le quedan S/ %s.", cliente.Nombre, disponible)), nil
	}

	hoy := date.Of(models.Ahora())
	cuenta := models.CuentaPorCobrar{
		SucursalID: pedido.SucursalID, ClienteID: cliente.ID, PedidoID: &pedido.ID, ComprobanteID: comprobanteID,
		UserID: &userID, Fecha: hoy, VenceEn: hoy.AddDays(cliente.DiasCredito), Monto: monto.Round(2),
		Estado: models.PorCobrarPendiente,
	}

	return nil, model.Create(ctx, &cuenta)
}

// Pendiente trae la cuenta por cobrar sin pagar del pedido; nil si no tiene.
func Pendiente(ctx context.Context, pedidoID int64) (*models.CuentaPorCobrar, error) {
	cuentas, err := model.Query[models.CuentaPorCobrar]().
		WhereEq("pedido_id", pedidoID).WhereEq("estado", models.PorCobrarPendiente).Limit(1).Get(ctx)
	if err != nil || len(cuentas) == 0 {
		return nil, err
	}

	return &cuentas[0], nil
}

// DelUsuario trae la cuenta por cobrar de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.CuentaPorCobrar, *web.Response) {
	cuenta, err := model.FromRoute[models.CuentaPorCobrar](r, "cuenta")
	if err != nil {
		return cuenta, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(cuenta.SucursalID) {
		return cuenta, web.Abort(http.StatusNotFound)
	}

	return cuenta, nil
}

func consulta() *model.Builder[models.CuentaPorCobrar] {
	return model.Query[models.CuentaPorCobrar]().With("cliente", "comprobante", "abonos.user")
}

// Cuentas son las pendientes de esas sucursales (la que vence antes primero) y las últimas ya
// pagadas o anuladas.
func Cuentas(ctx context.Context, sucursales []int64) ([]models.CuentaPorCobrar, error) {
	filtro, args := porpagar.EnSucursales("sucursal_id", sucursales)
	var pendientes, cerradas []models.CuentaPorCobrar
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			pendientes, err = consulta().WhereRaw(filtro, args...).WhereEq("estado", models.PorCobrarPendiente).
				OrderBy("vence_en").OrderBy("id").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			cerradas, err = consulta().WhereRaw(filtro, args...).WhereNe("estado", models.PorCobrarPendiente).
				OrderByDesc("updated_at").Limit(300).Get(ctx)
			return err
		},
	)

	return append(pendientes, cerradas...), err
}

func ids(sucursales []models.Sucursal) []int64 {
	lista := make([]int64, len(sucursales))
	for i, s := range sucursales {
		lista[i] = s.ID
	}

	return lista
}

// Listado autoriza y trae las cuentas por cobrar de las sucursales del usuario; lo comparten la
// web y la API.
func Listado(r *web.Request) ([]models.CuentaPorCobrar, []models.Sucursal, *web.Response) {
	if err := auth.Authorize(r, models.Can("porcobrar.list")); err != nil {
		return nil, nil, web.Fail(err)
	}

	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return nil, nil, web.Fail(err)
	}
	cuentas, err := Cuentas(r, ids(sucursales))
	if err != nil {
		return nil, nil, web.Fail(err)
	}

	return cuentas, sucursales, nil
}

// Detalle trae la cuenta por cobrar de la ruta con su cliente y sus abonos; lo usa la API.
func Detalle(r *web.Request) (models.CuentaPorCobrar, *web.Response) {
	if err := auth.Authorize(r, models.Can("porcobrar.list")); err != nil {
		return models.CuentaPorCobrar{}, web.Fail(err)
	}

	cuenta, fail := DelUsuario(r)
	if fail != nil {
		return cuenta, fail
	}
	cuenta, err := consulta().WhereEq("id", cuenta.ID).First(r)
	if err != nil {
		return cuenta, web.Fail(err)
	}

	return cuenta, nil
}

func Index(r *web.Request) *web.Response {
	cuentas, sucursales, fail := Listado(r)
	if fail != nil {
		return fail
	}

	var (
		bancosActivos []models.Cuenta
		cajas         []models.Caja
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			bancosActivos, err = bancos.Activas(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			filtro, args := porpagar.EnSucursales("sucursal_id", ids(sucursales))
			cajas, err = model.Query[models.Caja]().WhereRaw(filtro, args...).WhereEq("estado", models.CajaAbierta).Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	conCaja := make([]int64, len(cajas))
	for i, c := range cajas {
		conCaja[i] = c.SucursalID
	}

	return inertia.Render("PorCobrar/Index", inertia.Props{
		"cuentas_cobrar": cuentas,
		"sucursales":     sucursales,
		"cuentas":        bancosActivos,
		"cajas_abiertas": conCaja,
		"metodos":        models.MetodosPago,
		"hoy":            date.Of(models.Ahora()),
	})
}
