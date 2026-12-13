package pedidos

import (
	"context"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/eleccion"
	"app/handlers/areas"
	"app/handlers/mesas"
	"app/handlers/pedidosqr"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

var abiertos = []any{models.PedidoAbierto, models.PedidoPorCobrar}

// ComensalesForm dice cuántas personas se sientan a la mesa (niños incluidos) y cuántas son niños.
// Pueden ser más que la capacidad de la mesa: se agregan sillas.
type ComensalesForm struct {
	Personas int `json:"personas"`
	Ninos    int `json:"ninos"`
}

func (f *ComensalesForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Personas, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(50)).
			Label("personas").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Ninos, reglas.MinNumero(0), reglas.MaxNumero(f.Personas)).
			Label("niños").Invalid(reglas.NoEsNumero),
	)
}

// PedidoDelUsuario carga el pedido de la ruta; para un usuario de otra sucursal responde 404.
func PedidoDelUsuario(r *web.Request) (models.Pedido, *web.Response) {
	pedido, err := model.FromRoute[models.Pedido](r, "pedido")
	if err != nil {
		return pedido, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(pedido.SucursalID) {
		return pedido, web.Abort(http.StatusNotFound)
	}

	return pedido, nil
}

// Abiertos lista los pedidos en curso de la sucursal, con su mesa, su mesero y sus platos: los que aún ocupan una mesa.
func Abiertos(ctx context.Context, sucursalID int64) ([]models.Pedido, error) {
	return model.Query[models.Pedido]().
		WhereEq("sucursal_id", sucursalID).
		WhereIn("estado", abiertos).
		With("mesa", "user", "items").
		OrderBy("id").
		Get(ctx)
}

// ConItems carga el pedido con su mesa y sus platos, en el orden en que se enviaron.
func ConItems(ctx context.Context, id int64) (models.Pedido, error) {
	pedido, err := model.Query[models.Pedido]().WhereEq("id", id).With("mesa", "user").First(ctx)
	if err != nil {
		return pedido, err
	}

	pedido.Items, err = model.Query[models.PedidoItem]().WhereEq("pedido_id", id).OrderBy("ronda").OrderBy("id").Get(ctx)

	return pedido, err
}

// Abrir sienta clientes en una mesa: crea su pedido, o devuelve el que ya tiene abierto.
func Abrir(r *web.Request) (pedido models.Pedido, creado bool, fail *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.create")); err != nil {
		return pedido, false, web.Fail(err)
	}

	mesa, fail := mesas.MesaDelUsuario(r)
	if fail != nil {
		return pedido, false, fail
	}
	if fail := mesas.NoUnida(mesa); fail != nil {
		return pedido, false, fail
	}

	form, err := r.Validate[ComensalesForm]()
	if err != nil {
		return pedido, false, web.Fail(err)
	}

	pedido, creado, err = AbrirMesa(r, mesa, models.CurrentUser(r).ID, form.Personas, form.Ninos)
	if err != nil {
		return pedido, false, web.Fail(err)
	}

	return pedido, creado, nil
}

// AbrirMesa crea el pedido de la mesa (con su área cargada) y la ocupa, o devuelve el que ya
// tiene en curso.
func AbrirMesa(ctx context.Context, mesa models.Mesa, userID int64, personas, ninos int) (pedido models.Pedido, creado bool, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Mesa]().WhereEq("id", mesa.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}

		existente, err := model.Query[models.Pedido]().WhereEq("mesa_id", mesa.ID).WhereIn("estado", abiertos).Get(ctx)
		if err != nil {
			return err
		}
		if len(existente) > 0 {
			pedido = existente[0]
			return nil
		}

		pedido = models.Pedido{
			SucursalID: mesa.Area.SucursalID,
			MesaID:     &mesa.ID,
			UserID:     userID,
			Tipo:       models.PedidoEnMesa,
			Estado:     models.PedidoAbierto,
			Personas:   personas,
			Ninos:      ninos,
		}
		if err := model.Create(ctx, &pedido); err != nil {
			return err
		}
		creado = true

		return mesas.CambiarEstado(ctx, mesa.ID, models.MesaOcupada)
	})

	return pedido, creado, err
}

// Cancelar anula un pedido sin platos enviados y libera su mesa.
func Cancelar(r *web.Request) (models.Pedido, *web.Response) {
	if err := auth.Authorize(r, models.Can("pedido.create")); err != nil {
		return models.Pedido{}, web.Fail(err)
	}

	pedido, fail := PedidoDelUsuario(r)
	if fail != nil {
		return pedido, fail
	}
	if pedido.Rondas > 0 || pedido.Estado != models.PedidoAbierto {
		return pedido, web.Invalid("pedido", "Solo se puede cancelar un pedido sin platos enviados.")
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &pedido, db.Values{"estado": models.PedidoAnulado}); err != nil {
			return err
		}

		return CambiarMesa(ctx, pedido, models.MesaLibre)
	})
	if err != nil {
		return pedido, web.Fail(err)
	}

	return pedido, nil
}

// CambiarMesa pone la mesa del pedido (y las unidas a ella) en el estado dado.
func CambiarMesa(ctx context.Context, pedido models.Pedido, estado string) error {
	if pedido.MesaID == nil {
		return nil
	}

	return mesas.CambiarEstado(ctx, *pedido.MesaID, estado)
}

// Carta lista las categorías activas de la sucursal con sus productos a la venta ahora (un menú
// del día fuera de su horario no sale), cada uno con sus modificadores, si es combo sus platos, y
// el precio del canal.
func Carta(ctx context.Context, sucursalID int64, canal string) ([]models.Categoria, error) {
	categorias, err := model.Query[models.Categoria]().
		WhereEq("sucursal_id", sucursalID).WhereEq("activo", true).OrderBy("orden").OrderBy("nombre").Get(ctx)
	if err != nil {
		return nil, err
	}

	productos, err := eleccion.Con(model.Query[models.Producto]().
		WhereEq("sucursal_id", sucursalID).WhereEq("activo", true).OrderBy("nombre")).Get(ctx)
	if err != nil {
		return nil, err
	}

	ahora := date.Now(ctx)
	porCategoria := map[int64][]models.Producto{}
	for _, p := range productos {
		if p.Disponible(ahora) {
			porCategoria[p.CategoriaID] = append(porCategoria[p.CategoriaID], p.EnCanal(canal))
		}
	}

	carta := categorias[:0]
	for _, c := range categorias {
		if c.Productos = porCategoria[c.ID]; len(c.Productos) > 0 {
			carta = append(carta, c)
		}
	}

	return carta, nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		plano      []models.Area
		pedidos    []models.Pedido
		porQR      []models.PedidoQr
		sucursales []models.Sucursal
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			plano, err = model.Query[models.Area]().
				WhereEq("sucursal_id", sucursal.ID).WhereEq("activo", true).
				OrderBy("orden").OrderBy("id").With("mesas").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			pedidos, err = Abiertos(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			porQR, err = pedidosqr.Pendientes(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Pedidos/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"areas":      plano,
		"pedidos":    pedidos,
		"pedidos_qr": porQR,
	})
}

func Store(r *web.Request) *web.Response {
	pedido, _, fail := Abrir(r)
	if fail != nil {
		return fail
	}

	return web.RedirectRoute("pedidos.show", "pedido", pedido.ID)
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.list")); err != nil {
		return web.Fail(err)
	}

	encontrado, fail := PedidoDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		pedido models.Pedido
		carta  []models.Categoria
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			pedido, err = ConItems(ctx, encontrado.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			carta, err = Carta(ctx, encontrado.SucursalID, models.CanalDe(encontrado))
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Pedidos/Show", inertia.Props{
		"pedido": pedido,
		"carta":  carta,
	})
}

func Destroy(r *web.Request) *web.Response {
	pedido, fail := Cancelar(r)
	if fail != nil {
		return fail
	}

	if pedido.MesaID == nil {
		inertia.Flash(r, "toast", "Pedido cancelado")

		return web.RedirectRoute("llevar.show", "sucursal", pedido.SucursalID)
	}
	inertia.Flash(r, "toast", "Pedido cancelado; la mesa quedó libre")

	return web.RedirectRoute("pedidos.index", "sucursal", pedido.SucursalID)
}
