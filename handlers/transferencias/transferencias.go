// Package transferencias pasa plata de una cuenta a otra: sale de una y entra en la otra, unidas,
// para que al anular una se anule también la otra.
package transferencias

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

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/cuentamovimientos"
	"app/models"
	"app/reglas"
)

type TransferenciaForm struct {
	OrigenID  int64           `json:"origen_id"`
	DestinoID int64           `json:"destino_id"`
	Monto     numeric.Decimal `json:"monto"`
	Fecha     *date.Date      `json:"fecha"`
	Concepto  *string         `json:"concepto"`
	Operacion *string         `json:"operacion"`
}

func (f *TransferenciaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrigenID, reglas.Requerido).Label("cuenta de origen").Invalid(reglas.NoEsNumero),
		rule.Field(&f.DestinoID, reglas.Requerido).Label("cuenta de destino").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(999999999)).
			Label("monto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Concepto, reglas.MaxTexto(120)).Label("concepto"),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
	)
}

// Transferir lo comparten la web y la API; devuelve la salida (con su pareja, la entrada).
func Transferir(r *web.Request) (models.CuentaMovimiento, *web.Response) {
	var salida models.CuentaMovimiento
	if err := auth.Authorize(r, models.Can("cuenta.movimiento")); err != nil {
		return salida, web.Fail(err)
	}

	form, err := r.Validate[TransferenciaForm]()
	if err != nil {
		return salida, web.Fail(err)
	}
	if form.OrigenID == form.DestinoID {
		return salida, web.Invalid("destino_id", "Elige otra cuenta de destino.")
	}
	if form.Monto.Sign() <= 0 {
		return salida, web.Invalid("monto", "El monto debe ser mayor que 0.")
	}
	fecha, fail := cuentamovimientos.Fecha(form.Fecha)
	if fail != nil {
		return salida, fail
	}

	origen, err := bancos.Activa(r, form.OrigenID)
	if err == bancos.ErrInactiva || err == nil && !bancos.Visible(r, origen) {
		return salida, web.Invalid("origen_id", "Esa cuenta no existe o está desactivada.")
	}
	if err != nil {
		return salida, web.Fail(err)
	}
	destino, err := bancos.Activa(r, form.DestinoID)
	if err == bancos.ErrInactiva || err == nil && !bancos.Visible(r, destino) {
		return salida, web.Invalid("destino_id", "Esa cuenta no existe o está desactivada.")
	}
	if err != nil {
		return salida, web.Fail(err)
	}

	operacion := bancos.Limpia(form.Operacion)
	// Entre bóvedas el efectivo se lleva a mano: sin N° de operación.
	for _, c := range []models.Cuenta{origen, destino} {
		if fail := bancos.RevisarOperacion(r, c.ID, operacion, "operacion", !c.EsBoveda()); fail != nil {
			return salida, fail
		}
	}
	detalle := ""
	if form.Concepto != nil && strings.TrimSpace(*form.Concepto) != "" {
		detalle = " · " + strings.TrimSpace(*form.Concepto)
	}
	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		salida, err = bancos.Mover(ctx, origen.ID, models.CuentaEgreso, models.OrigenTransferencia, form.Monto, fecha,
			"A "+destino.Nombre+detalle, operacion, userID)
		if err != nil {
			return err
		}
		entrada, err := bancos.Mover(ctx, destino.ID, models.CuentaIngreso, models.OrigenTransferencia, form.Monto, fecha,
			"De "+origen.Nombre+detalle, operacion, userID)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, &salida, db.Values{"pareja_id": entrada.ID}); err != nil {
			return err
		}

		return model.Update(ctx, &entrada, db.Values{"pareja_id": salida.ID})
	})
	if err == cajas.ErrBovedaSinSaldo {
		return salida, web.Invalid("monto", "La bóveda no tiene ese efectivo.")
	}
	if err != nil {
		return salida, web.Fail(err)
	}

	return salida, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Transferir(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Transferencia registrada")

	return web.Back()
}
