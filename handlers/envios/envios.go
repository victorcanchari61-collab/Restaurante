// Package envios manda a cocina una ronda de platos de un pedido.
package envios

import (
	"context"
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/pedidos"
	"app/inventario"
	"app/models"
	"app/reglas"
)

type EnvioForm struct {
	Items []EnvioItem `json:"items"`
}

func (f *EnvioForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Items,
			rule.Required.Message("Agrega al menos un plato."),
			rule.Max(50).Message("Envía como máximo :max platos a la vez."),
		).Label("platos"),
	)
}

type EnvioItem struct {
	ProductoID int64   `json:"producto_id"`
	Cantidad   int     `json:"cantidad"`
	Nota       *string `json:"nota"`
	Comensal   *int    `json:"comensal"`
}

func (i *EnvioItem) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ProductoID, reglas.Requerido).Label("producto").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(99)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&i.Comensal, reglas.MinNumero(1)).Label("comensal").Invalid(reglas.NoEsNumero),
	)
}

// Enviar agrega la ronda al pedido, copiando nombre, precio y estación de cada producto.
func Enviar(r *web.Request) (models.Pedido, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.create")); err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	pedido, fail := pedidos.PedidoDelUsuario(r)
	if fail != nil {
		return pedido, fail
	}
	if pedido.Estado != models.PedidoAbierto {
		return pedido, web.Invalid("items", "El pedido ya no recibe platos.")
	}

	form, err := r.Validate[EnvioForm]()
	if err != nil {
		return pedido, web.Fail(err)
	}

	pedido, fail, err = AgregarRonda(r, pedido, form.Items, models.CurrentUser(r).ID)
	if err != nil {
		return pedido, web.Fail(err)
	}

	return pedido, fail
}

// AgregarRonda manda a cocina una ronda de platos del pedido: valida que cada producto sea de la
// carta de la sucursal del pedido y siga a la venta, y que el comensal esté en la mesa, y copia nombre, precio y estación de cada uno. Responde
// 422 (sin error) si algún plato no pasa.
func AgregarRonda(ctx context.Context, pedido models.Pedido, envio []EnvioItem, userID int64) (models.Pedido, *web.Response, error) {
	ids := make([]any, len(envio))
	for i, item := range envio {
		ids[i] = item.ProductoID
	}
	lista, err := model.Query[models.Producto]().
		WhereIn("id", ids).WhereEq("sucursal_id", pedido.SucursalID).WhereEq("activo", true).Get(ctx)
	if err != nil {
		return pedido, nil, err
	}
	productos := map[int64]models.Producto{}
	for _, p := range lista {
		productos[p.ID] = p
	}

	var invalidos validation.Errors
	for i, item := range envio {
		if _, ok := productos[item.ProductoID]; !ok {
			invalidos.Add(fmt.Sprintf("items.%d.producto_id", i), "Este producto ya no está a la venta.")
		}
		if item.Comensal != nil && *item.Comensal > pedido.Personas {
			invalidos.Add(fmt.Sprintf("items.%d.comensal", i), "Ese comensal no está en la mesa.")
		}
	}
	if len(invalidos) > 0 {
		return pedido, web.InvalidErrors(invalidos), nil
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		bloqueado, err := model.Query[models.Pedido]().WhereEq("id", pedido.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		pedido = bloqueado
		ronda := pedido.Rondas + 1

		items := make([]models.PedidoItem, len(envio))
		total := pedido.Total
		for i, plato := range envio {
			producto := productos[plato.ProductoID]
			items[i] = models.PedidoItem{
				PedidoID:   pedido.ID,
				ProductoID: producto.ID,
				EstacionID: producto.EstacionID,
				Nombre:     producto.Nombre,
				Precio:     producto.Precio,
				Cantidad:   plato.Cantidad,
				Nota:       plato.Nota,
				Comensal:   plato.Comensal,
				Ronda:      ronda,
				Estado:     models.ItemEnviado,
			}
			total = total.Add(items[i].Subtotal())
		}
		if err := model.CreateMany(ctx, items); err != nil {
			return err
		}
		if err := inventario.DescontarVenta(ctx, pedido, items, userID); err != nil {
			return err
		}

		return model.Update(ctx, &pedido, db.Values{"rondas": ronda, "total": total.Round(2)})
	})

	return pedido, nil, err
}

func Store(r *web.Request) *web.Response {
	pedido, fail := Enviar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Enviado a cocina")

	return web.RedirectRoute("pedidos.show", "pedido", pedido.ID)
}
