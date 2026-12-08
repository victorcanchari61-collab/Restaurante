// Package comensales cambia cuántas personas (y niños) hay en una mesa ya abierta.
package comensales

import (
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/pedidos"
	"app/models"
)

func Cambiar(r *web.Request) (models.Pedido, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.create")); err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	pedido, fail := pedidos.PedidoDelUsuario(r)
	if fail != nil {
		return pedido, fail
	}
	if pedido.Estado != models.PedidoAbierto {
		return pedido, web.Invalid("personas", "La cuenta de este pedido ya fue pedida.")
	}

	form, err := r.Validate[pedidos.ComensalesForm]()
	if err != nil {
		return pedido, web.Fail(err)
	}

	// No se puede quitar a un comensal que ya tiene platos a su nombre.
	conPlatos, err := model.Query[models.PedidoItem]().
		WhereEq("pedido_id", pedido.ID).WhereNe("estado", models.ItemAnulado).
		WhereGt("comensal", form.Personas).OrderByDesc("comensal").Get(r)
	if err != nil {
		return pedido, web.Fail(err)
	}
	if len(conPlatos) > 0 {
		return pedido, web.Invalid("personas",
			"El comensal "+strconv.Itoa(*conPlatos[0].Comensal)+" ya tiene platos: no puedes bajar de "+
				strconv.Itoa(*conPlatos[0].Comensal)+" personas.")
	}

	if err := model.Update(r, &pedido, db.Values{"personas": form.Personas, "ninos": form.Ninos}); err != nil {
		return pedido, web.Fail(err)
	}

	return pedido, nil
}

func Update(r *web.Request) *web.Response {
	if _, fail := Cambiar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Comensales actualizados")

	return web.Back()
}
