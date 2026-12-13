// Package promos rebaja los platos pedidos con las promociones (happy hour) de su sucursal: a cada
// plato la que más le descuenta, según la hora en que se pidió y el canal por el que entró. Las
// promociones no se suman entre sí. En un 2x1 se regala el más barato de cada par entre los platos
// de la cuenta a los que les toca; para elegir, un 2x1 cuenta como la mitad del plato.
package promos

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var (
	cien = numeric.FromInt(100)
	dos  = numeric.FromInt(2)
)

// Rebaja es la promoción que le toca a un plato y lo que le descuenta de su subtotal.
type Rebaja struct {
	Promocion *string
	Descuento numeric.Decimal
}

// Vigente dice si la promoción vale para un plato de la sucursal pedido por ese canal en ese
// momento. Un horario que cruza la medianoche (22:00–02:00) sigue de madrugada como parte del día
// en que empezó: sus días y fechas se miran con ese día.
func Vigente(p models.Promocion, sucursalID int64, canal string, cuando time.Time) bool {
	if !p.Activo || (p.SucursalID != nil && *p.SucursalID != sucursalID) || !PorCanal(p, canal) {
		return false
	}

	t := cuando.In(models.Lima)
	hora := t.Format("15:04")
	if !models.EnHorario(p.HoraDesde, p.HoraHasta, hora) {
		return false
	}
	if p.HoraDesde != nil && p.HoraHasta != nil && *p.HoraDesde > *p.HoraHasta && hora < *p.HoraHasta {
		t = t.AddDate(0, 0, -1)
	}

	dia := date.Of(t)
	if (p.Desde != nil && dia.Before(*p.Desde)) || (p.Hasta != nil && dia.After(*p.Hasta)) {
		return false
	}
	if p.Dias != nil && *p.Dias != "" {
		semana := strconv.Itoa((int(t.Weekday())+6)%7 + 1)
		return slices.Contains(strings.Split(*p.Dias, ","), semana)
	}

	return true
}

// PorCanal dice si la promoción vale en el canal; sin canales, en todos.
func PorCanal(p models.Promocion, canal string) bool {
	return p.Canales == nil || *p.Canales == "" || slices.Contains(strings.Split(*p.Canales, ","), canal)
}

// Toca dice si la promoción alcanza al producto (de esa categoría).
func Toca(p models.Promocion, productoID, categoriaID int64) bool {
	switch p.Alcance {
	case models.AlcanceTodo:
		return true
	case models.AlcanceCategoria:
		return p.CategoriaID != nil && *p.CategoriaID == categoriaID
	case models.AlcanceProducto:
		return p.ProductoID != nil && *p.ProductoID == productoID
	}

	return false
}

// CanalDe es el canal por el que entró el plato; los de antes de guardarlo, el del pedido.
func CanalDe(pedido models.Pedido, item models.PedidoItem) string {
	if item.Canal != nil && *item.Canal != "" {
		return *item.Canal
	}

	return models.CanalDe(pedido)
}

// Repartir da a cada plato (en el mismo orden) su rebaja. categoria dice la categoría de cada producto.
func Repartir(promociones []models.Promocion, pedido models.Pedido, items []models.PedidoItem, categoria map[int64]int64) []Rebaja {
	rebajas := make([]Rebaja, len(items))
	elegida := make([]*models.Promocion, len(items))
	for i, item := range items {
		if item.Estado == models.ItemAnulado {
			continue
		}
		canal := CanalDe(pedido, item)
		var mejor numeric.Decimal
		for k, p := range promociones {
			if !Toca(p, item.ProductoID, categoria[item.ProductoID]) || !Vigente(p, pedido.SucursalID, canal, item.CreatedAt) {
				continue
			}
			if valor := estimar(p, item); valor.Cmp(mejor) > 0 {
				mejor, elegida[i] = valor, &promociones[k]
			}
		}
		if p := elegida[i]; p != nil && p.Tipo != models.PromocionDosPorUno {
			rebajas[i] = Rebaja{Promocion: &p.Nombre, Descuento: mejor}
		}
	}

	regalar(elegida, items, rebajas)

	return rebajas
}

// estimar es lo que la promoción descuenta al plato; un 2x1, la mitad (se reparte después).
func estimar(p models.Promocion, item models.PedidoItem) numeric.Decimal {
	cantidad := numeric.FromInt(int64(item.Cantidad))
	switch p.Tipo {
	case models.PromocionPrecioFijo:
		if p.Precio == nil {
			return numeric.Decimal{}
		}
		unidad := base(item).Sub(*p.Precio)
		if unidad.Sign() <= 0 {
			return numeric.Decimal{}
		}
		return unidad.Mul(cantidad).Round(2)
	case models.PromocionDosPorUno:
		return item.Subtotal().Div(dos, 4)
	default:
		return item.Subtotal().Mul(p.Porcentaje).Div(cien, 2)
	}
}

// base es el precio del plato sin lo que suman sus opciones y los platos elegidos del combo.
func base(item models.PedidoItem) numeric.Decimal {
	precio := item.Precio
	for _, e := range item.Elecciones() {
		precio = precio.Sub(e.Precio)
	}

	return precio
}

// regalar reparte cada 2x1 entre sus platos: ordenadas las unidades de la más cara a la más barata,
// la segunda de cada par sale gratis. Lo regalado se reparte entre las dos unidades del par en
// proporción a su precio, para que ninguna línea del comprobante salga en S/ 0.
func regalar(elegida []*models.Promocion, items []models.PedidoItem, rebajas []Rebaja) {
	type unidad struct {
		item   int
		precio numeric.Decimal
	}
	porPromocion := map[int64][]unidad{}
	var orden []int64
	for i, p := range elegida {
		if p == nil || p.Tipo != models.PromocionDosPorUno {
			continue
		}
		if _, ok := porPromocion[p.ID]; !ok {
			orden = append(orden, p.ID)
		}
		for range items[i].Cantidad {
			porPromocion[p.ID] = append(porPromocion[p.ID], unidad{item: i, precio: items[i].Precio})
		}
	}

	for _, id := range orden {
		unidades := porPromocion[id]
		slices.SortStableFunc(unidades, func(a, b unidad) int {
			return cmp.Or(b.precio.Cmp(a.precio), a.item-b.item)
		})
		for k := 1; k < len(unidades); k += 2 {
			cara, barata := unidades[k-1], unidades[k]
			suma := cara.precio.Add(barata.precio)
			if suma.Sign() <= 0 {
				continue
			}
			parte := barata.precio.Mul(cara.precio).Div(suma, 2)
			rebajar(rebajas, cara.item, elegida[cara.item].Nombre, parte)
			rebajar(rebajas, barata.item, elegida[barata.item].Nombre, barata.precio.Sub(parte))
		}
	}
}

// Calcular trae las promociones activas y la categoría de cada plato y reparte las rebajas.
func Calcular(ctx context.Context, pedido models.Pedido, items []models.PedidoItem) ([]Rebaja, error) {
	promociones, err := model.Query[models.Promocion]().WhereEq("activo", true).OrderBy("id").Get(ctx)
	if err != nil || len(promociones) == 0 {
		return make([]Rebaja, len(items)), err
	}

	categoria := map[int64]int64{}
	ids := make([]any, 0, len(items))
	for _, i := range items {
		ids = append(ids, i.ProductoID)
	}
	if len(ids) > 0 {
		productos, err := model.Query[models.Producto]().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, p := range productos {
			categoria[p.ID] = p.CategoriaID
		}
	}

	return Repartir(promociones, pedido, items, categoria), nil
}

// Total suma lo que descuentan las rebajas.
func Total(rebajas []Rebaja) numeric.Decimal {
	var total numeric.Decimal
	for _, r := range rebajas {
		total = total.Add(r.Descuento)
	}

	return total.Round(2)
}

// Guardar anota en cada plato su rebaja, solo en los que cambió.
func Guardar(ctx context.Context, items []models.PedidoItem, rebajas []Rebaja) error {
	for i, item := range items {
		r := rebajas[i]
		if item.PromocionDescuento.Cmp(r.Descuento) == 0 && iguales(item.Promocion, r.Promocion) {
			continue
		}
		if _, err := model.Query[models.PedidoItem]().WhereEq("id", item.ID).Update(ctx, db.Values{
			"promocion": r.Promocion, "promocion_descuento": r.Descuento.Round(2),
		}); err != nil {
			return err
		}
		items[i].Promocion, items[i].PromocionDescuento = r.Promocion, r.Descuento.Round(2)
	}

	return nil
}

// Refrescar recalcula y anota las rebajas de los platos vivos del pedido: cada ronda puede
// completar un 2x1.
func Refrescar(ctx context.Context, pedido models.Pedido) error {
	items, err := model.Query[models.PedidoItem]().
		WhereEq("pedido_id", pedido.ID).WhereNe("estado", models.ItemAnulado).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	rebajas, err := Calcular(ctx, pedido, items)
	if err != nil {
		return err
	}

	return Guardar(ctx, items, rebajas)
}

func iguales(a, b *string) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func rebajar(rebajas []Rebaja, i int, promocion string, monto numeric.Decimal) {
	rebajas[i].Descuento = rebajas[i].Descuento.Add(monto)
	rebajas[i].Promocion = &promocion
}
