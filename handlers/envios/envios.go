// Package envios manda a cocina una ronda de platos de un pedido.
package envios

import (
	"context"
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
	"app/handlers/pedidos"
	"app/inventario"
	"app/models"
	"app/promos"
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
	// Ids de las opciones de sus modificadores y, si es combo, de los platos elegidos.
	Opciones    []int64 `json:"opciones"`
	Componentes []int64 `json:"componentes"`
}

func (i *EnvioItem) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.ProductoID, reglas.Requerido).Label("producto").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(99)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&i.Comensal, reglas.MinNumero(1)).Label("comensal").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Opciones, rule.Max(30).Message("Elige como máximo :max opciones.")).
			Label("opciones").Invalid("Las opciones van como una lista de números."),
		rule.Field(&i.Componentes, rule.Max(20).Message("Elige como máximo :max platos del combo.")).
			Label("componentes").Invalid("Los platos del combo van como una lista de números."),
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

	pedido, fail, err = AgregarRonda(r, pedido, form.Items, models.CurrentUser(r).ID, models.CanalDe(pedido))
	if err != nil {
		return pedido, web.Fail(err)
	}

	return pedido, fail
}

// AgregarRonda manda a cocina una ronda de platos del pedido: valida que cada producto sea de la
// carta de la sucursal del pedido y siga a la venta, lo elegido de sus modificadores (o del combo) y
// que el comensal esté en la mesa, y copia nombre, precio del canal (con extras), lo elegido y
// estación de cada uno; luego recalcula las promociones del pedido. Responde 422 (sin error) si algún
// plato no pasa.
func AgregarRonda(ctx context.Context, pedido models.Pedido, envio []EnvioItem, userID int64, canal string) (models.Pedido, *web.Response, error) {
	ids := make([]any, len(envio))
	for i, item := range envio {
		ids[i] = item.ProductoID
	}
	lista, err := eleccion.Con(model.Query[models.Producto]().
		WhereIn("id", ids).WhereEq("sucursal_id", pedido.SucursalID).WhereEq("activo", true)).Get(ctx)
	if err != nil {
		return pedido, nil, err
	}
	productos := map[int64]models.Producto{}
	for _, p := range lista {
		productos[p.ID] = p
	}

	var invalidos validation.Errors
	armados := make([]eleccion.Armado, len(envio))
	ahora := date.Now(ctx)
	for i, item := range envio {
		producto, ok := productos[item.ProductoID]
		if !ok {
			invalidos.Add(fmt.Sprintf("items.%d.producto_id", i), "Este producto ya no está a la venta.")
		} else {
			pedida := eleccion.Pedida{Opciones: item.Opciones, Componentes: item.Componentes}
			armados[i] = eleccion.Armar(producto.EnCanal(canal), pedida, ahora, fmt.Sprintf("items.%d", i), &invalidos)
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
				Precio:     armados[i].Precio,
				Canal:      &canal,
				Opciones:   armados[i].Copia(),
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
		if err := promos.Refrescar(ctx, pedido); err != nil {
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
