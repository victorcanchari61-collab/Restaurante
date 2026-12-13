package reservas

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/models"
)

// AdelantoForm es la plata que el cliente deja al reservar. Entra como un cobro más: el efectivo a
// la caja abierta; Yape, Plin, tarjeta o transferencia a la cuenta de su medio de cobro.
type AdelantoForm struct {
	Adelanto             numeric.Decimal `json:"adelanto"`
	AdelantoMetodo       *string         `json:"adelanto_metodo"`
	AdelantoMedioCobroID *int64          `json:"adelanto_medio_cobro_id"`
	AdelantoOperacion    *string         `json:"adelanto_operacion"`
}

// Qué hacer con el adelanto al cancelar la reserva o si el cliente no vino.
const (
	Devolver = "devolver"
	Retener  = "retener"
)

// medioDelAdelanto dice a qué medio de cobro entra un adelanto digital (nil si es en efectivo o el
// método no tiene medio en la sucursal) y avisa si su N° de operación ya está en esa cuenta.
func medioDelAdelanto(ctx context.Context, sucursalID int64, f AdelantoForm) (*models.MedioCobro, *web.Response) {
	if f.Adelanto.Sign() <= 0 || f.AdelantoMetodo == nil {
		return nil, nil
	}
	medio, err := bancos.MedioDe(ctx, sucursalID, *f.AdelantoMetodo, f.AdelantoMedioCobroID)
	switch {
	case err == bancos.ErrEligeMedio:
		return nil, web.Invalid("adelanto_medio_cobro_id", "Elige a cuál "+models.NombreMetodo(*f.AdelantoMetodo)+" entró.")
	case err == bancos.ErrMedioAjeno:
		return nil, web.Invalid("adelanto_medio_cobro_id", "Ese medio no es de esta sucursal o está desactivado.")
	case err != nil:
		return nil, web.Fail(err)
	case medio == nil:
		return nil, nil
	}
	if fail := bancos.RevisarOperacion(ctx, medio.CuentaID, bancos.Limpia(f.AdelantoOperacion), "adelanto_operacion", false); fail != nil {
		return nil, fail
	}

	return medio, nil
}

func concepto(reserva models.Reserva) string {
	return fmt.Sprintf("Adelanto reserva %s · %s %s", reserva.Nombre, reserva.Fecha.Format("02/01"), reserva.Hora)
}

// recibirAdelanto mete la plata del adelanto (si hay) a la caja o a la cuenta de su medio, y lo
// anota en la reserva como pendiente de aplicar. Sin caja abierta, el efectivo da cajas.ErrSinCaja.
func recibirAdelanto(ctx context.Context, reserva *models.Reserva, f AdelantoForm, medio *models.MedioCobro, userID int64) error {
	if f.Adelanto.Sign() <= 0 || f.AdelantoMetodo == nil {
		return nil
	}
	monto := f.Adelanto.Round(2)
	estado := models.AdelantoPendiente
	reserva.Adelanto, reserva.AdelantoMetodo, reserva.AdelantoEstado = monto, f.AdelantoMetodo, &estado

	if *f.AdelantoMetodo == models.PagoEfectivo {
		id, err := cajas.Ingreso(ctx, reserva.SucursalID, userID, monto, concepto(*reserva))
		if err != nil {
			return err
		}
		reserva.AdelantoCajaMovimientoID = &id
		return nil
	}

	reserva.AdelantoOperacion = bancos.Limpia(f.AdelantoOperacion)
	if medio == nil {
		return nil
	}
	reserva.AdelantoMedioCobroID = &medio.ID
	mov, err := bancos.Mover(ctx, medio.CuentaID, models.CuentaIngreso, models.OrigenReserva, monto,
		date.Of(models.Ahora()), concepto(*reserva)+" · "+medio.Nombre, reserva.AdelantoOperacion, userID)
	if err == bancos.ErrInactiva {
		// Como un cobro: con la cuenta del medio desactivada, queda solo anotado.
		reserva.AdelantoMedioCobroID = nil
		return nil
	}
	if err != nil {
		return err
	}
	reserva.AdelantoCuentaMovimientoID = &mov.ID

	return nil
}

// CerrarAdelanto decide el adelanto pendiente de una reserva que se cancela o a la que no vinieron:
// devolverlo (el efectivo sale de la caja abierta; lo digital, de la cuenta a la que entró) o
// retenerlo (la plata se queda donde entró).
func CerrarAdelanto(ctx context.Context, reserva *models.Reserva, destino string, userID int64) error {
	if !reserva.AdelantoPorAplicar() {
		return nil
	}

	estado := models.AdelantoRetenido
	if destino == Devolver {
		estado = models.AdelantoDevuelto
		if err := devolver(ctx, *reserva, userID); err != nil {
			return err
		}
	}

	return model.Update(ctx, reserva, db.Values{"adelanto_estado": estado})
}

func devolver(ctx context.Context, reserva models.Reserva, userID int64) error {
	texto := "Devolución " + concepto(reserva)
	if reserva.AdelantoMetodo != nil && *reserva.AdelantoMetodo == models.PagoEfectivo {
		_, err := cajas.Egreso(ctx, reserva.SucursalID, userID, reserva.Adelanto, texto)
		return err
	}
	if reserva.AdelantoCuentaMovimientoID == nil {
		return nil
	}
	entrada, err := model.Query[models.CuentaMovimiento]().WhereEq("id", *reserva.AdelantoCuentaMovimientoID).First(ctx)
	if err != nil {
		return err
	}
	_, err = bancos.Salida(ctx, entrada.CuentaID, models.OrigenReserva, reserva.Adelanto, texto, nil, userID)

	return err
}

// AdelantoDe busca, bloqueándola, la reserva sentada cuyo adelanto pendiente toca al pedido: la de
// su mesa o la del salón de su mesa, del día en que se abrió el pedido. nil si no hay.
func AdelantoDe(ctx context.Context, pedido models.Pedido) (*models.Reserva, error) {
	if pedido.MesaID == nil {
		return nil, nil
	}
	reservas, err := model.Query[models.Reserva]().
		WhereEq("sucursal_id", pedido.SucursalID).
		WhereEq("estado", models.ReservaSentada).WhereEq("adelanto_estado", models.AdelantoPendiente).
		WhereEq("fecha", date.Of(pedido.CreatedAt.In(models.Lima)).String()).
		WhereRaw("(mesa_id = ? or area_id = (select area_id from mesas where id = ?))", *pedido.MesaID, *pedido.MesaID).
		OrderBy("hora").Limit(1).LockForUpdate().Get(ctx)
	if err != nil || len(reservas) == 0 {
		return nil, err
	}

	return &reservas[0], nil
}

// Aplicado es cuánto del adelanto se descuenta de lo que queda por pagar: todo, o lo que alcance
// la cuenta si fue menor (el resto no se devuelve en el cobro).
func Aplicado(reserva *models.Reserva, porPagar numeric.Decimal) numeric.Decimal {
	if reserva == nil {
		return numeric.Decimal{}
	}
	if reserva.Adelanto.Cmp(porPagar) > 0 {
		return porPagar
	}

	return reserva.Adelanto
}

// Aplicar marca el adelanto como usado en el cobro del pedido.
func Aplicar(ctx context.Context, reserva *models.Reserva, pedidoID int64) error {
	return model.Update(ctx, reserva, db.Values{"adelanto_estado": models.AdelantoAplicado, "pedido_id": pedidoID})
}
