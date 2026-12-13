// Package cartapedidos recibe el pedido que el cliente manda desde la carta QR de su mesa y le
// muestra cómo va. El pedido no va directo a la cocina: espera a que el personal lo confirme.
package cartapedidos

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/eleccion"
	"app/handlers/carta"
	"app/models"
	"app/reglas"
)

type PedidoForm struct {
	Cliente *string `json:"cliente"`
	Items   []Linea `json:"items"`
}

func (f *PedidoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Cliente, reglas.MaxTexto(60)).Label("nombre"),
		rule.Field(&f.Items,
			rule.Required.Message("Agrega al menos un plato."),
			rule.Max(models.MaxLineasQR).Message("Pide como máximo :max platos distintos a la vez."),
		).Label("platos"),
	)
}

type Linea struct {
	ProductoID  int64   `json:"producto_id"`
	Cantidad    int     `json:"cantidad"`
	Nota        *string `json:"nota"`
	Opciones    []int64 `json:"opciones"`
	Componentes []int64 `json:"componentes"`
}

func (l *Linea) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.ProductoID, reglas.Requerido).Label("producto").Invalid(reglas.NoEsNumero),
		rule.Field(&l.Cantidad, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(models.MaxCantidadQR)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&l.Nota, reglas.MaxTexto(120)).Label("nota"),
		rule.Field(&l.Opciones, rule.Max(30).Message("Elige como máximo :max opciones.")).
			Label("opciones").Invalid("Las opciones van como una lista de números."),
		rule.Field(&l.Componentes, rule.Max(20).Message("Elige como máximo :max platos del combo.")).
			Label("componentes").Invalid("Los platos del combo van como una lista de números."),
	)
}

// Pedir crea el pedido QR de la mesa del token, si la carta recibe pedidos y está dentro de los
// límites: pocos platos por pedido y pocos pedidos esperando a la vez en la mesa.
func Pedir(r *web.Request) (models.PedidoQr, *web.Response) {
	var solicitud models.PedidoQr
	lugar, fail := carta.Buscar(r, r.PathValue("token"))
	if fail != nil {
		return solicitud, fail
	}
	if lugar.Mesa == nil {
		return solicitud, web.Abort(http.StatusNotFound)
	}
	if !lugar.AceptaPedidos() {
		return solicitud, web.Invalid("items", "Esta carta no recibe pedidos por ahora: pídele al mozo.")
	}

	form, err := r.Validate[PedidoForm]()
	if err != nil {
		return solicitud, web.Fail(err)
	}
	if platos(form.Items) > models.MaxPlatosQR {
		return solicitud, web.Invalid("items", fmt.Sprintf("Pide como máximo %d platos a la vez.", models.MaxPlatosQR))
	}

	pendientes, err := model.Query[models.PedidoQr]().
		WhereEq("mesa_id", lugar.Mesa.ID).WhereEq("estado", models.PedidoQrPendiente).Count(r)
	if err != nil {
		return solicitud, web.Fail(err)
	}
	if pendientes >= models.MaxPendientesQR {
		return solicitud, web.Invalid("items", "Tu mesa ya tiene pedidos esperando confirmación: espera a que el mozo los confirme.")
	}

	productos, armados, fail, err := aLaVenta(r, lugar.Sucursal.ID, form.Items)
	if err != nil {
		return solicitud, web.Fail(err)
	}
	if fail != nil {
		return solicitud, fail
	}

	solicitud = models.PedidoQr{
		SucursalID:    lugar.Sucursal.ID,
		MesaID:        lugar.Mesa.ID,
		Codigo:        models.NuevoTokenQR(),
		ClienteNombre: limpio(form.Cliente),
		Estado:        models.PedidoQrPendiente,
	}
	items := make([]models.PedidoQrItem, len(form.Items))
	for i, linea := range form.Items {
		p := productos[linea.ProductoID]
		items[i] = models.PedidoQrItem{
			ProductoID: p.ID, Nombre: p.Nombre, Precio: armados[i].Precio, Opciones: armados[i].Copia(),
			Cantidad: linea.Cantidad, Nota: limpio(linea.Nota),
		}
		solicitud.Total = solicitud.Total.Add(items[i].Subtotal())
	}
	solicitud.Total = solicitud.Total.Round(2)

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &solicitud); err != nil {
			return err
		}
		for i := range items {
			items[i].PedidoQrID = solicitud.ID
		}

		return model.CreateMany(ctx, items)
	})
	if err != nil {
		return solicitud, web.Fail(err)
	}

	return solicitud, nil
}

// aLaVenta trae los productos pedidos que siguen activos en la carta de la sucursal, armados con lo
// elegido; responde 422 por cada uno que no está o no cumple con sus opciones.
func aLaVenta(ctx context.Context, sucursalID int64, lineas []Linea) (map[int64]models.Producto, []eleccion.Armado, *web.Response, error) {
	ids := make([]any, len(lineas))
	for i, l := range lineas {
		ids[i] = l.ProductoID
	}
	lista, err := eleccion.Con(model.Query[models.Producto]().
		WhereIn("id", ids).WhereEq("sucursal_id", sucursalID).WhereEq("activo", true)).Get(ctx)
	if err != nil {
		return nil, nil, nil, err
	}

	productos := map[int64]models.Producto{}
	for _, p := range lista {
		productos[p.ID] = p
	}
	var invalidos validation.Errors
	armados := make([]eleccion.Armado, len(lineas))
	ahora := date.Now(ctx)
	for i, l := range lineas {
		p, ok := productos[l.ProductoID]
		if !ok {
			invalidos.Add(fmt.Sprintf("items.%d.producto_id", i), "Este plato ya no está disponible.")
			continue
		}
		pedida := eleccion.Pedida{Opciones: l.Opciones, Componentes: l.Componentes}
		armados[i] = eleccion.Armar(p.EnCanal(models.CanalQR), pedida, ahora, fmt.Sprintf("items.%d", i), &invalidos)
	}
	if len(invalidos) > 0 {
		return nil, nil, web.InvalidErrors(invalidos), nil
	}

	return productos, armados, nil, nil
}

func platos(lineas []Linea) int {
	total := 0
	for _, l := range lineas {
		total += l.Cantidad
	}

	return total
}

// limpio quita los espacios de un texto opcional; vacío es nil.
func limpio(texto *string) *string {
	if texto == nil || strings.TrimSpace(*texto) == "" {
		return nil
	}

	return new(strings.TrimSpace(*texto))
}

func Store(r *web.Request) *web.Response {
	solicitud, fail := Pedir(r)
	if fail != nil {
		return fail
	}

	return web.RedirectRoute("mi-pedido.show", "codigo", solicitud.Codigo)
}

// Seguimiento es lo que el cliente ve de su pedido.
type Seguimiento struct {
	Codigo        string                `json:"codigo"`
	Estado        string                `json:"estado"`
	ClienteNombre *string               `json:"cliente_nombre"`
	Total         numeric.Decimal       `json:"total"`
	Motivo        *string               `json:"motivo"`
	Items         []models.PedidoQrItem `json:"items"`
	CreatedAt     time.Time             `json:"created_at"`
}

// Show muestra al cliente cómo va su pedido: pendiente de confirmar, confirmado, preparando,
// listo, servido (o rechazado, con el motivo). La página se vuelve a pedir sola cada pocos segundos.
func Show(r *web.Request) *web.Response {
	solicitudes, err := model.Query[models.PedidoQr]().WhereEq("codigo", r.PathValue("codigo")).With("mesa", "items").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(solicitudes) == 0 {
		return web.Abort(http.StatusNotFound)
	}
	solicitud := solicitudes[0]

	estado, err := estadoDe(r, solicitud)
	if err != nil {
		return web.Fail(err)
	}
	sucursal, err := model.Find[models.Sucursal](r, solicitud.SucursalID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Carta/Pedido", inertia.Props{
		"sucursal": map[string]any{"nombre": sucursal.Nombre},
		"mesa":     map[string]any{"numero": solicitud.Mesa.Numero},
		"pedido": Seguimiento{
			Codigo: solicitud.Codigo, Estado: estado, ClienteNombre: solicitud.ClienteNombre, Total: solicitud.Total,
			Motivo: solicitud.Motivo, Items: solicitud.Items, CreatedAt: solicitud.CreatedAt,
		},
	})
}

// estadoDe es el estado del pedido QR o, ya confirmado, cómo van sus platos en la cocina.
func estadoDe(ctx context.Context, solicitud models.PedidoQr) (string, error) {
	if solicitud.Estado != models.PedidoQrConfirmado || solicitud.PedidoID == nil || solicitud.Ronda == nil {
		return solicitud.Estado, nil
	}

	items, err := model.Query[models.PedidoItem]().
		WhereEq("pedido_id", *solicitud.PedidoID).WhereEq("ronda", *solicitud.Ronda).Get(ctx)
	if err != nil {
		return "", err
	}

	return models.Seguimiento(items), nil
}
