// Package inventariomovimientos registra a mano entradas, salidas y ajustes de stock de una sucursal.
package inventariomovimientos

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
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
	// Solo en una entrada.
	VenceEn *date.Date       `json:"vence_en"`
	Codigo  *string          `json:"codigo"`
	Costo   *numeric.Decimal `json:"costo"`
}

func (f *MovimientoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.InsumoID, reglas.Requerido,
			model.Exists[models.Insumo]().Message("El insumo elegido no existe."),
		).Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Tipo, reglas.Requerido, reglas.Opcion(models.MovEntrada, models.MovSalida, models.MovAjuste)).Label("tipo"),
		rule.Field(&f.Cantidad, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Motivo, rule.When(f.Tipo == models.MovSalida, reglas.Requerido), reglas.MaxTexto(150)).Label("motivo"),
		rule.Field(&f.VenceEn).Label("vencimiento").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Codigo, reglas.MaxTexto(40)).Label("lote"),
		rule.Field(&f.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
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
	if fail := catalogo.Insumos.Revisar(r, sucursal.ID, &form.InsumoID, "insumo_id"); fail != nil {
		return movimiento, fail
	}

	insumo, err := model.Query[models.Insumo]().WhereEq("id", form.InsumoID).First(r)
	if err != nil {
		return movimiento, web.Fail(err)
	}
	cambio := inventario.Cambio{InsumoID: insumo.ID, Tipo: form.Tipo}
	if form.Tipo == models.MovEntrada {
		if insumo.Perecible && form.VenceEn == nil {
			return movimiento, web.Invalid("vence_en", "Este insumo es perecible: indica su fecha de vencimiento.")
		}
		if form.VenceEn != nil && form.VenceEn.Before(date.Of(models.Ahora())) {
			return movimiento, web.Invalid("vence_en", "Esa fecha ya pasó: no ingreses mercadería vencida.")
		}
		cambio.VenceEn = form.VenceEn
		cambio.Codigo = limpio(form.Codigo)
		cambio.Costo = form.Costo
	}

	cantidad := form.Cantidad.Round(3)
	if form.Tipo == models.MovSalida {
		cantidad = cantidad.Neg()
	}
	cambio.Cantidad = cantidad
	cambio.Motivo = limpio(form.Motivo)

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		hechos, err := inventario.Mover(ctx, sucursal.ID, &userID, []inventario.Cambio{cambio})
		if err != nil {
			return err
		}
		movimiento = hechos[0]
		// El costo de la última compra pasa a ser el del insumo.
		if cambio.Costo != nil && cambio.Costo.Sign() > 0 {
			return model.Update(ctx, &insumo, db.Values{"costo": cambio.Costo.Round(4)})
		}

		return nil
	})
	if err != nil {
		return movimiento, web.Fail(err)
	}

	return movimiento, nil
}

func limpio(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)

	return &t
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
