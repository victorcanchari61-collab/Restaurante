// Package descuentos calcula lo que se descuenta de una cuenta al cobrarla: las promociones que
// tocan a sus platos, el cupón que trae el cliente y los puntos que canjea.
package descuentos

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/pedidos"
	"app/handlers/porcobrar"
	"app/models"
)

var cien = numeric.FromInt(100)

type Aplicada struct {
	Nombre string          `json:"nombre"`
	Monto  numeric.Decimal `json:"monto"`
}

// Vigente dice si la promoción toca a un plato pedido en ese momento, en esa sucursal.
func Vigente(p models.Promocion, sucursalID int64, cuando models.PedidoItem) bool {
	t := cuando.CreatedAt.In(models.Lima)
	dia := date.Of(t)
	switch {
	case !p.Activo, p.SucursalID != nil && *p.SucursalID != sucursalID:
		return false
	case p.Desde != nil && dia.Before(*p.Desde), p.Hasta != nil && dia.After(*p.Hasta):
		return false
	}
	if p.Dias != nil && *p.Dias != "" {
		hoy := strconv.Itoa((int(t.Weekday())+6)%7 + 1)
		if !slices.Contains(strings.Split(*p.Dias, ","), hoy) {
			return false
		}
	}

	return models.EnHorario(p.HoraDesde, p.HoraHasta, t.Format("15:04"))
}

// Promociones descuenta a cada plato la mejor promoción que le toca (no se suman entre sí).
func Promociones(ctx context.Context, pedido models.Pedido, items []models.PedidoItem) ([]Aplicada, numeric.Decimal, error) {
	var total numeric.Decimal
	promos, err := model.Query[models.Promocion]().WhereEq("activo", true).Get(ctx)
	if err != nil || len(promos) == 0 {
		return nil, total, err
	}

	ids := make([]int64, 0, len(items))
	for _, i := range items {
		ids = append(ids, i.ProductoID)
	}
	categoria := map[int64]int64{}
	if len(ids) > 0 {
		productos, err := model.Query[models.Producto]().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return nil, total, err
		}
		for _, p := range productos {
			categoria[p.ID] = p.CategoriaID
		}
	}

	montos := map[string]numeric.Decimal{}
	var orden []string
	for _, item := range items {
		var mejor *models.Promocion
		for k, p := range promos {
			toca := p.Alcance == models.AlcanceTodo ||
				(p.Alcance == models.AlcanceCategoria && p.CategoriaID != nil && *p.CategoriaID == categoria[item.ProductoID]) ||
				(p.Alcance == models.AlcanceProducto && p.ProductoID != nil && *p.ProductoID == item.ProductoID)
			if toca && Vigente(p, pedido.SucursalID, item) && (mejor == nil || p.Porcentaje.Cmp(mejor.Porcentaje) > 0) {
				mejor = &promos[k]
			}
		}
		if mejor == nil {
			continue
		}
		monto := item.Subtotal().Mul(mejor.Porcentaje).Div(cien, 2)
		if _, ya := montos[mejor.Nombre]; !ya {
			orden = append(orden, mejor.Nombre)
		}
		montos[mejor.Nombre] = montos[mejor.Nombre].Add(monto)
		total = total.Add(monto)
	}

	aplicadas := make([]Aplicada, 0, len(orden))
	for _, n := range orden {
		aplicadas = append(aplicadas, Aplicada{Nombre: n, Monto: montos[n]})
	}

	return aplicadas, total, nil
}

// Cupon busca el cupón por su código y calcula lo que descuenta de la base (la cuenta ya con promociones)
// en la sucursal; si no se puede usar, dice por qué. Dentro del cobro bloquea el cupón, para que no pase
// de sus usos.
func Cupon(ctx context.Context, codigo string, sucursalID int64, base numeric.Decimal) (models.Cupon, numeric.Decimal, string, error) {
	var monto numeric.Decimal
	hoy := date.Of(models.Ahora())
	cupon, err := model.Query[models.Cupon]().
		WhereEq("codigo", strings.ToUpper(strings.TrimSpace(codigo))).LockForUpdate().First(ctx)
	switch {
	case db.IsNotFound(err) || (err == nil && !cupon.Activo):
		return cupon, monto, "Ese cupón no existe o está desactivado.", nil
	case err != nil:
		return cupon, monto, "", err
	}
	asignados, err := catalogo.Cupones.Asignados(ctx, sucursalID, []int64{cupon.ID})
	switch {
	case err != nil:
		return cupon, monto, "", err
	case !asignados[cupon.ID]:
		return cupon, monto, catalogo.Cupones.NoAsignado(), nil
	case cupon.Desde != nil && hoy.Before(*cupon.Desde):
		return cupon, monto, "Ese cupón vale desde el " + corta(*cupon.Desde) + ".", nil
	case cupon.Hasta != nil && hoy.After(*cupon.Hasta):
		return cupon, monto, "Ese cupón venció el " + corta(*cupon.Hasta) + ".", nil
	case cupon.UsosMax != nil && cupon.Usos >= *cupon.UsosMax:
		return cupon, monto, "Ese cupón ya se usó todas las veces que permitía.", nil
	case base.Cmp(cupon.Minimo) < 0:
		return cupon, monto, "Ese cupón es para cuentas desde S/ " + cupon.Minimo.Round(2).String() + ".", nil
	}

	if cupon.Tipo == models.CuponPorcentaje {
		monto = base.Mul(cupon.Valor).Div(cien, 2)
	} else {
		monto = cupon.Valor
		if monto.Cmp(base) > 0 {
			monto = base
		}
	}

	return cupon, monto.Round(2), "", nil
}

func corta(d date.Date) string {
	s := d.String()
	return s[8:10] + "/" + s[5:7] + "/" + s[:4]
}

// Programa es la configuración de puntos; si nunca se guardó, una apagada con valores de partida.
func Programa(ctx context.Context) (models.ProgramaPuntos, error) {
	programa, err := model.Query[models.ProgramaPuntos]().OrderBy("id").First(ctx)
	if db.IsNotFound(err) {
		return models.ProgramaPuntos{
			SolesPorPunto: numeric.FromInt(10), ValorPunto: numeric.MustParse("0.10"), MinimoCanje: 50,
		}, nil
	}

	return programa, err
}

// Canje calcula lo que valen los puntos que el cliente quiere canjear; no pueden pasar del tope.
func Canje(programa models.ProgramaPuntos, cliente *models.Cliente, puntos int, tope numeric.Decimal) (numeric.Decimal, *web.Response) {
	var valor numeric.Decimal
	switch {
	case puntos <= 0:
		return valor, nil
	case !programa.Activo:
		return valor, web.Invalid("puntos", "El programa de puntos está apagado.")
	case cliente == nil:
		return valor, web.Invalid("puntos", "Elige al cliente que canjea sus puntos.")
	case puntos > cliente.Puntos:
		return valor, web.Invalid("puntos", fmt.Sprintf("%s solo tiene %d puntos.", cliente.Nombre, cliente.Puntos))
	case puntos < programa.MinimoCanje:
		return valor, web.Invalid("puntos", fmt.Sprintf("Se canjea desde %d puntos.", programa.MinimoCanje))
	}

	valor = numeric.FromInt(int64(puntos)).Mul(programa.ValorPunto).Round(2)
	if valor.Cmp(tope) > 0 {
		return valor, web.Invalid("puntos", "Esos puntos valen S/ "+valor.String()+", más que lo que queda por pagar.")
	}

	return valor, nil
}

// Ganados son los puntos que da una compra: uno por cada soles_por_punto gastados.
func Ganados(programa models.ProgramaPuntos, monto numeric.Decimal) int {
	if !programa.Activo || programa.SolesPorPunto.Sign() <= 0 || monto.Sign() <= 0 {
		return 0
	}
	entero, _, _ := strings.Cut(monto.Div(programa.SolesPorPunto, 4).String(), ".")
	n, _ := strconv.Atoi(entero)

	return n
}

// Mover suma (o resta) puntos al cliente y deja el movimiento.
func Mover(ctx context.Context, cliente models.Cliente, pedidoID, userID *int64, tipo string, puntos int, nota *string) error {
	if puntos == 0 {
		return nil
	}
	if err := model.Create(ctx, &models.PuntoMovimiento{
		ClienteID: cliente.ID, PedidoID: pedidoID, UserID: userID, Tipo: tipo, Puntos: puntos, Nota: nota,
	}); err != nil {
		return err
	}

	return model.Update(ctx, &cliente, db.Values{"puntos": cliente.Puntos + puntos})
}

type Filtro struct {
	Cupon     string `json:"cupon"`
	ClienteID int64  `json:"cliente_id"`
}

// Show dice a la caja, antes de cobrar, qué promociones tocan a la cuenta, cuánto descuenta un
// cupón y cuántos puntos tiene el cliente.
func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("pedido.cobrar")); err != nil {
		return web.Fail(err)
	}

	pedido, fail := pedidos.PedidoDelUsuario(r)
	if fail != nil {
		return fail
	}
	var filtro Filtro
	_ = r.QueryInto(&filtro)

	items, err := model.Query[models.PedidoItem]().
		WhereEq("pedido_id", pedido.ID).WhereNe("estado", models.ItemAnulado).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	aplicadas, promocion, err := Promociones(r, pedido, items)
	if err != nil {
		return web.Fail(err)
	}
	programa, err := Programa(r)
	if err != nil {
		return web.Fail(err)
	}

	datos := map[string]any{
		"promociones": aplicadas,
		"promocion":   promocion.Round(2),
		"programa":    programa,
		"cliente":     nil,
	}
	if filtro.Cupon != "" {
		_, monto, motivo, err := Cupon(r, filtro.Cupon, pedido.SucursalID, pedido.Total.Sub(promocion))
		if err != nil {
			return web.Fail(err)
		}
		if motivo != "" {
			datos["cupon_error"] = motivo
		} else {
			datos["cupon_descuento"] = monto
		}
	}

	clienteID := filtro.ClienteID
	if clienteID == 0 && pedido.ClienteID != nil {
		clienteID = *pedido.ClienteID
	}
	if clienteID != 0 {
		cliente, err := model.Query[models.Cliente]().WhereEq("id", clienteID).First(r)
		if err != nil && !db.IsNotFound(err) {
			return web.Fail(err)
		}
		if err == nil {
			datos["cliente"] = map[string]any{"id": cliente.ID, "nombre": cliente.Nombre, "puntos": cliente.Puntos}
			if cliente.DaCredito() {
				disponible, err := porcobrar.Disponible(r, cliente)
				if err != nil {
					return web.Fail(err)
				}
				datos["credito"] = map[string]any{"limite": cliente.LimiteCredito, "disponible": disponible, "dias": cliente.DiasCredito}
			}
		}
	}

	return web.JSON(map[string]any{"data": datos})
}
