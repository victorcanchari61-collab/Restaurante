// Package reservaestados lleva una reserva por su día: se confirma, el cliente llega (se sienta),
// cancela o no viene. La mesa de hoy (o las mesas del salón privado) se marca reservada mientras la
// reserva cuenta. Al cancelar o no venir, el adelanto pendiente se devuelve o se retiene.
package reservaestados

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/cajas"
	"app/handlers/mesas"
	"app/handlers/reservas"
	"app/models"
	"app/reglas"
)

type EstadoForm struct {
	Estado string `json:"estado"`
	// Con adelanto pendiente, al cancelar o no venir: "devolver" o "retener".
	Adelanto string `json:"adelanto"`
}

func (f *EstadoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Estado, reglas.Requerido,
			reglas.Opcion(models.ReservaConfirmada, models.ReservaSentada, models.ReservaCancelada, models.ReservaNoVino),
		).Label("estado"),
		rule.Field(&f.Adelanto, reglas.Opcion(reservas.Devolver, reservas.Retener)).Label("adelanto"),
	)
}

var mensajes = map[string]string{
	models.ReservaConfirmada: "Reserva confirmada",
	models.ReservaSentada:    "Cliente sentado",
	models.ReservaCancelada:  "Reserva cancelada",
	models.ReservaNoVino:     "Marcada como no vino",
}

// Cambiar lo comparten la web y la API.
func Cambiar(r *web.Request) (models.Reserva, *web.Response) {
	if err := auth.Authorize(r, models.Can("reserva.estado")); err != nil {
		return models.Reserva{}, web.Fail(err)
	}

	reserva, fail := reservas.DelUsuario(r)
	if fail != nil {
		return reserva, fail
	}

	form, err := r.Validate[EstadoForm]()
	if err != nil {
		return reserva, web.Fail(err)
	}
	if !reserva.Activa() {
		return reserva, web.Invalid("estado", "Esta reserva ya se cerró.")
	}
	if form.Estado == models.ReservaConfirmada && reserva.Estado == models.ReservaConfirmada {
		return reserva, web.Invalid("estado", "Ya estaba confirmada.")
	}
	falta := form.Estado == models.ReservaCancelada || form.Estado == models.ReservaNoVino
	if falta && reserva.AdelantoPorAplicar() && form.Adelanto == "" {
		return reserva, web.Invalid("adelanto", "Indica si el adelanto se devuelve o se retiene.")
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &reserva, db.Values{"estado": form.Estado}); err != nil {
			return err
		}
		if falta {
			if err := reservas.CerrarAdelanto(ctx, &reserva, form.Adelanto, models.CurrentUser(r).ID); err != nil {
				return err
			}
		}

		return marcarMesas(ctx, reserva)
	})
	if errors.Is(err, cajas.ErrSinCaja) {
		return reserva, web.Invalid("adelanto", "No hay caja abierta en esta sucursal para devolver el efectivo.")
	}
	if err != nil {
		if fail := reservas.ErrorDeAdelanto(err); fail != nil {
			return reserva, fail
		}
		return reserva, web.Fail(err)
	}

	return reserva, nil
}

// marcarMesas deja la mesa de una reserva de hoy (o las del salón privado) como reservada mientras
// cuenta, y la libera al cerrarse (si nadie la ocupó entre tanto). Al sentarse el cliente solo
// cambia el estado: el mozo abre el pedido en la mesa, y si la reserva tenía adelanto, la caja lo
// aplica al cobrar ese pedido.
func marcarMesas(ctx context.Context, reserva models.Reserva) error {
	if reserva.Fecha != date.Of(models.Ahora()) {
		return nil
	}
	var q *model.Builder[models.Mesa]
	switch {
	case reserva.MesaID != nil:
		q = model.Query[models.Mesa]().WhereEq("id", *reserva.MesaID)
	case reserva.AreaID != nil:
		q = model.Query[models.Mesa]().WhereEq("area_id", *reserva.AreaID)
	default:
		return nil
	}
	lista, err := q.Get(ctx)
	if err != nil {
		return err
	}

	cerrada := slices.Contains([]string{models.ReservaSentada, models.ReservaCancelada, models.ReservaNoVino}, reserva.Estado)
	for _, mesa := range lista {
		switch {
		case reserva.Estado == models.ReservaConfirmada && mesa.Estado == models.MesaLibre:
			err = mesas.CambiarEstado(ctx, mesa.ID, models.MesaReservada)
		case cerrada && mesa.Estado == models.MesaReservada:
			err = mesas.CambiarEstado(ctx, mesa.ID, models.MesaLibre)
		}
		if err != nil {
			return err
		}
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	reserva, fail := Cambiar(r)
	if fail != nil {
		return fail
	}

	mensaje := mensajes[reserva.Estado]
	if reserva.AdelantoEstado != nil {
		switch *reserva.AdelantoEstado {
		case models.AdelantoDevuelto:
			mensaje += " · adelanto devuelto"
		case models.AdelantoRetenido:
			mensaje += " · adelanto retenido"
		}
	}
	inertia.Flash(r, "toast", mensaje)

	return web.Back()
}
