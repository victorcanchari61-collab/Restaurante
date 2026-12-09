// Package inventariomovimientos registra a mano entradas, salidas y ajustes de stock de una sucursal.
package inventariomovimientos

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

	"app/handlers/areas"
	"app/inventario"
	"app/models"
	"app/reglas"
)

type MovimientoForm struct {
	InsumoID int64           `json:"insumo_id"`
	Tipo     string          `json:"tipo"`
	Cantidad numeric.Decimal `json:"cantidad"`
	Motivo   *string         `json:"motivo"`
}

func (f *MovimientoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InsumoID, reglas.Requerido,
			model.Exists[models.Insumo]().Message("El insumo elegido no existe."),
		).Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.MovEntrada, models.MovSalida, models.MovAjuste)).Label("tipo"),
		rule.Field(&f.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Motivo, rule.When(f.Tipo == models.MovSalida, reglas.Requerido), reglas.MaxTexto(150)).Label("motivo"),
	)
}

// Registrar aplica el movimiento; lo comparten la web y la API.
func Registrar(r *web.Request) (models.InventarioMovimiento, *web.Response) {
	var movimiento models.InventarioMovimiento
	if err := auth.Authorize(r, models.Can("stock.movimiento")); err != nil {
		return movimiento, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return movimiento, fail
	}

	form, err := r.Validate[MovimientoForm]()
	if err != nil {
		return movimiento, web.Fail(err)
	}
	if form.Tipo != models.MovAjuste && form.Cantidad.Sign() <= 0 {
		return movimiento, web.Invalid("cantidad", "La cantidad debe ser mayor que 0.")
	}

	cantidad := form.Cantidad.Round(3)
	if form.Tipo == models.MovSalida {
		cantidad = cantidad.Neg()
	}
	var motivo *string
	if form.Motivo != nil && strings.TrimSpace(*form.Motivo) != "" {
		m := strings.TrimSpace(*form.Motivo)
		motivo = &m
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		hechos, err := inventario.Mover(ctx, sucursal.ID, &userID, []inventario.Cambio{
			{InsumoID: form.InsumoID, Tipo: form.Tipo, Cantidad: cantidad, Motivo: motivo},
		})
		if err != nil {
			return err
		}
		movimiento = hechos[0]

		return nil
	})
	if err != nil {
		return movimiento, web.Fail(err)
	}

	return movimiento, nil
}

func Store(r *web.Request) *web.Response {
	movimiento, fail := Registrar(r)
	if fail != nil {
		return fail
	}

	mensajes := map[string]string{
		models.MovEntrada: "Entrada registrada",
		models.MovSalida:  "Salida registrada",
		models.MovAjuste:  "Stock ajustado",
	}
	inertia.Flash(r, "toast", mensajes[movimiento.Tipo])

	return web.Back()
}
