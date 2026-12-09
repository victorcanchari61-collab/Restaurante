// Package compradetracciones registra el depósito de la detracción de una compra en la cuenta del
// proveedor en el Banco de la Nación: sale de una de nuestras cuentas con su N° de operación y queda la
// constancia de depósito que pide el Registro de Compras.
package compradetracciones

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/compras"
	"app/models"
	"app/reglas"
)

type DepositoForm struct {
	CuentaID   int64      `json:"cuenta_id"`
	Operacion  *string    `json:"operacion"`
	Constancia string     `json:"constancia"`
	Fecha      *date.Date `json:"fecha"`
}

func (f *DepositoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CuentaID, reglas.Requerido).Label("cuenta").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
		rule.Field(&f.Constancia, reglas.Requerido,
			reglas.Formato(`^[0-9A-Za-z-]{4,20}$`, "Escribe el número de la constancia de depósito (hasta 20 caracteres)."),
		).Label("constancia"),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
	)
}

// Depositar lo comparten la web y la API.
func Depositar(r *web.Request) (models.Compra, *web.Response) {
	if err := auth.Authorize(r, models.Can("compra.pagar")); err != nil {
		return models.Compra{}, web.Fail(err)
	}

	compra, fail := compras.DelUsuario(r)
	if fail != nil {
		return compra, fail
	}
	switch {
	case compra.Estado == models.CompraAnulada:
		return compra, web.Invalid("constancia", "Esta compra está anulada.")
	case compra.DetraccionMonto.Sign() <= 0:
		return compra, web.Invalid("constancia", "Esta compra no tiene detracción.")
	case compra.DetraccionConstancia != nil:
		return compra, web.Invalid("constancia", "La detracción ya se depositó (constancia "+*compra.DetraccionConstancia+").")
	}

	form, err := r.Validate[DepositoForm]()
	if err != nil {
		return compra, web.Fail(err)
	}
	hoy := date.Of(models.Ahora())
	fecha := hoy
	if form.Fecha != nil {
		fecha = *form.Fecha
	}
	if hoy.Before(fecha) {
		return compra, web.Invalid("fecha", "La fecha no puede ser futura.")
	}
	operacion := bancos.Limpia(form.Operacion)
	if fail := bancos.RevisarOperacion(r, form.CuentaID, operacion, "operacion", true); fail != nil {
		return compra, fail
	}

	constancia := strings.ToUpper(form.Constancia)
	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		concepto, err := concepto(ctx, compra)
		if err != nil {
			return err
		}
		mov, err := bancos.Mover(ctx, form.CuentaID, models.CuentaEgreso, models.OrigenDetraccion, compra.DetraccionMonto,
			fecha, concepto, operacion, userID)
		if err != nil {
			return err
		}

		return model.Update(ctx, &compra, db.Values{
			"detraccion_constancia":    constancia,
			"detraccion_fecha":         fecha,
			"detraccion_movimiento_id": mov.ID,
		})
	})
	if fail := bancos.ErrorDeFuente(err); fail != nil {
		return compra, fail
	}
	if err != nil {
		return compra, web.Fail(err)
	}

	return compra, nil
}

func concepto(ctx context.Context, compra models.Compra) (string, error) {
	concepto := fmt.Sprintf("Detracción compra #%d", compra.ID)
	if compra.ProveedorID == nil {
		return concepto, nil
	}
	proveedor, err := model.Query[models.Proveedor]().WhereEq("id", *compra.ProveedorID).First(ctx)
	if err != nil {
		return "", err
	}

	return concepto + " · " + proveedor.RazonSocial, nil
}

func Store(r *web.Request) *web.Response {
	if _, fail := Depositar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Depósito de detracción registrado")

	return web.Back()
}
