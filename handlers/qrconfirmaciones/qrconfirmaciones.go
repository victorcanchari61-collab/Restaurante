// Package qrconfirmaciones confirma un pedido QR: sus platos entran al pedido de la mesa (que se
// abre si no lo tiene) como una ronda más, y así llegan a la cocina.
package qrconfirmaciones

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/eleccion"
	"app/handlers/envios"
	"app/handlers/pedidos"
	"app/handlers/pedidosqr"
	"app/models"
	"app/reglas"
)

// ConfirmacionForm dice cuántas personas hay en la mesa, por si hay que abrirla; sin él, una.
type ConfirmacionForm struct {
	Personas int `json:"personas"`
}

func (f *ConfirmacionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Personas, reglas.MinNumero(0), reglas.MaxNumero(50)).Label("personas").Invalid(reglas.NoEsNumero),
	)
}

// errDevuelto deshace la transacción cuando la confirmación termina en un 422.
var errDevuelto = errors.New("confirmación devuelta")

// Confirmar pasa el pedido QR de la ruta al pedido de su mesa; lo comparten la web y la API.
func Confirmar(r *web.Request) (models.PedidoQr, models.Pedido, *web.Response) {
	var pedido models.Pedido
	if err := auth.Authorize(r, models.Can("pedido.create")); err != nil {
		return models.PedidoQr{}, pedido, web.Fail(err)
	}

	solicitud, fail := pedidosqr.DelUsuario(r)
	if fail != nil {
		return solicitud, pedido, fail
	}
	if fail := pedidosqr.SinAtender(solicitud); fail != nil {
		return solicitud, pedido, fail
	}
	form, err := r.Validate[ConfirmacionForm]()
	if err != nil {
		return solicitud, pedido, web.Fail(err)
	}

	user := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		bloqueada, err := model.Query[models.PedidoQr]().WhereEq("id", solicitud.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if fail = pedidosqr.SinAtender(bloqueada); fail != nil {
			return errDevuelto
		}

		mesa, err := mesaQueAtiende(ctx, solicitud.MesaID)
		if err != nil {
			return err
		}
		pedido, _, err = pedidos.AbrirMesa(ctx, mesa, user, max(form.Personas, 1), 0)
		if err != nil {
			return err
		}
		if pedido.Estado != models.PedidoAbierto {
			fail = web.Invalid("pedido", fmt.Sprintf("La mesa %s ya pidió la cuenta: no recibe más platos.", mesa.Numero))
			return errDevuelto
		}

		pedido, fail, err = envios.AgregarRonda(ctx, pedido, platos(solicitud), user, models.CanalQR)
		if err != nil {
			return err
		}
		if fail != nil {
			return errDevuelto
		}

		return model.Update(ctx, &bloqueada, db.Values{
			"estado": models.PedidoQrConfirmado, "pedido_id": pedido.ID, "ronda": pedido.Rondas,
			"user_id": user, "resuelto_en": date.Now(ctx),
		})
	})
	if fail != nil {
		return solicitud, pedido, fail
	}
	if err != nil {
		return solicitud, pedido, web.Fail(err)
	}

	return solicitud, pedido, nil
}

// mesaQueAtiende es la mesa del pedido QR con su área o, si está unida a otra, la principal del
// grupo: ahí vive el pedido.
func mesaQueAtiende(ctx context.Context, mesaID int64) (models.Mesa, error) {
	mesa, err := model.Query[models.Mesa]().WhereEq("id", mesaID).With("area").First(ctx)
	if err != nil || mesa.UnidaA == nil {
		return mesa, err
	}

	return model.Query[models.Mesa]().WhereEq("id", *mesa.UnidaA).With("area").First(ctx)
}

func platos(solicitud models.PedidoQr) []envios.EnvioItem {
	items := make([]envios.EnvioItem, len(solicitud.Items))
	for i, item := range solicitud.Items {
		elegido := eleccion.Ids(item.Elecciones())
		items[i] = envios.EnvioItem{
			ProductoID: item.ProductoID, Cantidad: item.Cantidad, Nota: item.Nota,
			Opciones: elegido.Opciones, Componentes: elegido.Componentes,
		}
	}

	return items
}

func Store(r *web.Request) *web.Response {
	_, pedido, fail := Confirmar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Pedido QR confirmado y enviado a cocina")

	return web.RedirectRoute("pedidos.index", "sucursal", pedido.SucursalID)
}
