// Package reservaestados lleva una reserva por su día: se confirma, el cliente llega (se sienta),
// cancela o no viene. La mesa de hoy se marca reservada mientras la reserva cuenta.
package reservaestados

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/mesas"
	"app/handlers/reservas"
	"app/models"
	"app/reglas"
)

type EstadoForm struct {
	Estado string `json:"estado"`
}

func (f *EstadoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Estado, reglas.Requerido,
			reglas.Opcion(models.ReservaConfirmada, models.ReservaSentada, models.ReservaCancelada, models.ReservaNoVino),
		).Label("estado"),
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

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &reserva, db.Values{"estado": form.Estado}); err != nil {
			return err
		}

		return marcarMesa(ctx, reserva)
	})
	if err != nil {
		return reserva, web.Fail(err)
	}

	return reserva, nil
}

// marcarMesa deja la mesa de una reserva de hoy como reservada mientras cuenta, y la libera al
// cerrarse (si nadie la ocupó entre tanto).
func marcarMesa(ctx context.Context, reserva models.Reserva) error {
	if reserva.MesaID == nil || reserva.Fecha != date.Of(models.Ahora()) {
		return nil
	}
	mesa, err := model.Query[models.Mesa]().WhereEq("id", *reserva.MesaID).First(ctx)
	if err != nil {
		return err
	}

	if reserva.Estado == models.ReservaConfirmada && mesa.Estado == models.MesaLibre {
		return mesas.CambiarEstado(ctx, mesa.ID, models.MesaReservada)
	}
	cerrada := slices.Contains([]string{models.ReservaSentada, models.ReservaCancelada, models.ReservaNoVino}, reserva.Estado)
	if cerrada && mesa.Estado == models.MesaReservada {
		return mesas.CambiarEstado(ctx, mesa.ID, models.MesaLibre)
	}

	return nil
}

func Update(r *web.Request) *web.Response {
	reserva, fail := Cambiar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", mensajes[reserva.Estado])

	return web.Back()
}
