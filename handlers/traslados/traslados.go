// Package traslados lleva insumos de una sucursal a otra de la empresa. El traslado nace como borrador
// (no toca el stock); al enviarse sale del stock del origen con el costo de los lotes de donde salió, y
// al recibirse entra al destino con ese costo y lo que de verdad llegó: la diferencia queda como
// faltante. Enviarlo, recibirlo y anularlo son sus propios paquetes.
package traslados

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/stock"
	"app/handlers/sucursalactiva"
	"app/inventario"
	"app/models"
	"app/reglas"
)

type TrasladoForm struct {
	DestinoID *int64 `json:"destino_id"`
	// El requerimiento aprobado de la sucursal de destino que el traslado atiende.
	RequerimientoID *int64     `json:"requerimiento_id"`
	Nota            *string    `json:"nota"`
	Enviar          bool       `json:"enviar"`
	Items           []ItemForm `json:"items"`
}

func (f *TrasladoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.DestinoID, rule.When(f.RequerimientoID == nil, reglas.Requerido),
			model.Exists[models.Sucursal]().Message("Esa sucursal no existe."),
		).Label("sucursal de destino").Invalid(reglas.NoEsNumero),
		rule.Field(&f.RequerimientoID, model.Exists[models.Requerimiento]().Message("Ese requerimiento no existe.")).
			Label("requerimiento").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&f.Items,
			rule.Required.Message("Agrega al menos un insumo."),
			rule.Max(100).Message("Un traslado lleva como máximo :max insumos."),
		).Label("insumos"),
	)
}

// ItemForm es un insumo y cuánto se manda; con LoteID sale de ese lote, si no del que vence antes.
type ItemForm struct {
	InsumoID int64           `json:"insumo_id"`
	LoteID   *int64          `json:"lote_id"`
	Cantidad numeric.Decimal `json:"cantidad"`
}

func (i *ItemForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.InsumoID, reglas.Requerido, model.Exists[models.Insumo]().Message("Este insumo no existe.")).
			Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.LoteID).Label("lote").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

// Crear arma el traslado desde la sucursal de la ruta; con enviar, además lo despacha. Lo comparten la
// web y la API.
func Crear(r *web.Request) (models.Traslado, *web.Response) {
	var traslado models.Traslado
	if err := auth.Authorize(r, models.Can("traslado.create")); err != nil {
		return traslado, web.Fail(err)
	}

	origen, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return traslado, fail
	}

	form, err := r.Validate[TrasladoForm]()
	if err != nil {
		return traslado, web.Fail(err)
	}

	requerimiento, fail := requerimientoDe(r, form)
	if fail != nil {
		return traslado, fail
	}
	var destinoID int64
	if requerimiento != nil {
		destinoID = requerimiento.SucursalID
	} else {
		destinoID = *form.DestinoID
	}
	if destinoID == origen.ID {
		return traslado, web.Invalid("destino_id", "El destino debe ser otra sucursal.")
	}

	items, fail := armarItems(r, origen.ID, form.Items, requerimiento)
	if fail != nil {
		return traslado, fail
	}

	user := models.CurrentUser(r)
	traslado = models.Traslado{
		OrigenID:        origen.ID,
		DestinoID:       destinoID,
		UserID:          &user.ID,
		RequerimientoID: form.RequerimientoID,
		Estado:          models.TrasladoBorrador,
		Nota:            activos.Limpio(form.Nota),
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &traslado); err != nil {
			return err
		}
		for i := range items {
			items[i].TrasladoID = traslado.ID
		}
		if err := model.CreateMany(ctx, items); err != nil {
			return err
		}
		if !form.Enviar {
			return nil
		}
		fail, err = Despachar(ctx, &traslado, user.ID)
		if err == nil && fail != nil {
			return errNoSale
		}

		return err
	})
	if fail != nil {
		return traslado, fail
	}
	if err != nil {
		return traslado, web.Fail(err)
	}

	return traslado, nil
}

// errNoSale deshace el traslado recién creado cuando no se puede enviar: no queda un borrador a medias.
var errNoSale = errors.New("el traslado no se pudo enviar")

// requerimientoDe trae el requerimiento que se atiende: aprobado y de otra sucursal, que pasa a ser el
// destino (si se eligió otro destino, no cuadra).
func requerimientoDe(ctx context.Context, form TrasladoForm) (*models.Requerimiento, *web.Response) {
	if form.RequerimientoID == nil {
		return nil, nil
	}
	requerimiento, err := model.Query[models.Requerimiento]().WhereEq("id", *form.RequerimientoID).With("items").First(ctx)
	if err != nil {
		return nil, web.Fail(err)
	}
	if requerimiento.Estado != models.RequerimientoAprobado {
		return nil, web.Invalid("requerimiento_id", "Solo se atiende un requerimiento aprobado.")
	}
	if form.DestinoID != nil && *form.DestinoID != requerimiento.SucursalID {
		return nil, web.Invalid("destino_id", "El requerimiento es de otra sucursal: el destino es esa.")
	}

	return &requerimiento, nil
}

// armarItems revisa los insumos del traslado: asignados al origen, sin repetir, con cantidad y, si se
// eligió lote, uno del origen y de ese insumo. Los que pide el requerimiento quedan ligados a su ítem.
func armarItems(ctx context.Context, origenID int64, lineas []ItemForm, requerimiento *models.Requerimiento) ([]models.TrasladoItem, *web.Response) {
	ids := make([]int64, len(lineas))
	for i, l := range lineas {
		ids[i] = l.InsumoID
	}
	asignados, err := catalogo.Insumos.Asignados(ctx, origenID, ids)
	if err != nil {
		return nil, web.Fail(err)
	}
	pedidos := map[int64]int64{}
	if requerimiento != nil {
		for _, i := range requerimiento.Items {
			if i.InsumoID != nil {
				pedidos[*i.InsumoID] = i.ID
			}
		}
	}

	var invalidos validation.Errors
	vistos := map[int64]bool{}
	items := make([]models.TrasladoItem, 0, len(lineas))
	for n, l := range lineas {
		campo := fmt.Sprintf("items.%d.", n)
		switch {
		case !asignados[l.InsumoID]:
			invalidos.Add(campo+"insumo_id", catalogo.Insumos.NoAsignado())
		case vistos[l.InsumoID]:
			invalidos.Add(campo+"insumo_id", "Este insumo ya está en el traslado.")
		}
		vistos[l.InsumoID] = true
		if l.Cantidad.Sign() <= 0 {
			invalidos.Add(campo+"cantidad", "La cantidad debe ser mayor que 0.")
		}
		if l.LoteID != nil {
			ok, err := model.Query[models.InsumoLote]().
				WhereEq("id", *l.LoteID).WhereEq("sucursal_id", origenID).WhereEq("insumo_id", l.InsumoID).Exists(ctx)
			if err != nil {
				return nil, web.Fail(err)
			}
			if !ok {
				invalidos.Add(campo+"lote_id", "Ese lote no es de este insumo en la sucursal.")
			}
		}

		item := models.TrasladoItem{InsumoID: l.InsumoID, LoteID: l.LoteID, Cantidad: l.Cantidad.Round(3)}
		if id, ok := pedidos[l.InsumoID]; ok {
			item.RequerimientoItemID = &id
		}
		items = append(items, item)
	}
	if len(invalidos) > 0 {
		return nil, web.InvalidErrors(invalidos)
	}

	return items, nil
}

// Despachar saca los insumos del stock del origen y deja el traslado enviado, con el costo y el
// vencimiento de lo que salió en cada ítem. Si falta stock (o el lote elegido no alcanza) responde 422
// y no mueve nada. Debe correr en una transacción, con el traslado aún en borrador.
func Despachar(ctx context.Context, traslado *models.Traslado, userID int64) (*web.Response, error) {
	items, err := model.Query[models.TrasladoItem]().
		WhereEq("traslado_id", traslado.ID).With("insumo").OrderBy("insumo_id").Get(ctx)
	if err != nil {
		return nil, err
	}
	requerimiento, fail, err := requerimientoPorAtender(ctx, traslado)
	if fail != nil || err != nil {
		return fail, err
	}
	if fail, err := alcanza(ctx, traslado.OrigenID, items); fail != nil || err != nil {
		return fail, err
	}

	destino, err := model.Query[models.Sucursal]().WhereEq("id", traslado.DestinoID).First(ctx)
	if err != nil {
		return nil, err
	}
	motivo := fmt.Sprintf("Traslado #%d a %s", traslado.ID, destino.Nombre)
	cambios := make([]inventario.Cambio, len(items))
	for i, item := range items {
		cambios[i] = inventario.Cambio{
			InsumoID: item.InsumoID, Tipo: models.MovTraslado, Cantidad: item.Cantidad.Neg(), Motivo: &motivo, LoteID: item.LoteID,
		}
	}
	hechos, err := inventario.Aplicar(ctx, traslado.OrigenID, &userID, cambios)
	if err != nil {
		return nil, err
	}

	var total numeric.Decimal
	for i, item := range items {
		costo := hechos[i].Costo(item.Insumo.Costo).Div(item.Cantidad, 4)
		total = total.Add(costo.Mul(item.Cantidad))
		if err := model.Update(ctx, &item, db.Values{
			"costo": costo, "vence_en": venceAntes(hechos[i].Consumos), "codigo": codigoUnico(hechos[i].Consumos),
		}); err != nil {
			return nil, err
		}
	}

	ahora := time.Now()
	if requerimiento != nil {
		if err := model.Update(ctx, requerimiento, db.Values{
			"estado": models.RequerimientoAtendido, "atendido_por": userID, "atendido_en": ahora,
		}); err != nil {
			return nil, err
		}
	}

	return nil, model.Update(ctx, traslado, db.Values{
		"estado": models.TrasladoEnviado, "enviado_por": userID, "enviado_en": ahora, "total": total.Round(2),
	})
}

// requerimientoPorAtender bloquea el requerimiento del traslado, que debe seguir aprobado: si entre
// tanto se compró o se rechazó, el traslado ya no lo atiende.
func requerimientoPorAtender(ctx context.Context, traslado *models.Traslado) (*models.Requerimiento, *web.Response, error) {
	if traslado.RequerimientoID == nil {
		return nil, nil, nil
	}
	requerimiento, err := model.Query[models.Requerimiento]().WhereEq("id", *traslado.RequerimientoID).LockForUpdate().First(ctx)
	if err != nil {
		return nil, nil, err
	}
	if requerimiento.Estado != models.RequerimientoAprobado {
		return nil, web.Invalid("requerimiento_id", fmt.Sprintf("El requerimiento #%d ya no está aprobado.", requerimiento.ID)), nil
	}

	return &requerimiento, nil, nil
}

// alcanza revisa, con el stock bloqueado, que haya de cada insumo lo que se manda y, si se eligió
// lote, que el lote lo tenga.
func alcanza(ctx context.Context, sucursalID int64, items []models.TrasladoItem) (*web.Response, error) {
	ids := make([]int64, len(items))
	for i, item := range items {
		ids[i] = item.InsumoID
	}
	hay, err := inventario.Existencias(ctx, sucursalID, ids)
	if err != nil {
		return nil, err
	}

	var invalidos validation.Errors
	for n, item := range items {
		campo := fmt.Sprintf("items.%d.cantidad", n)
		if hay[item.InsumoID].Cmp(item.Cantidad) < 0 {
			invalidos.Add(campo, fmt.Sprintf("Solo hay %s %s de %s.", Cantidad(hay[item.InsumoID]), item.Insumo.Unidad, item.Insumo.Nombre))
			continue
		}
		if item.LoteID == nil {
			continue
		}
		lote, err := model.Query[models.InsumoLote]().WhereEq("id", *item.LoteID).LockForUpdate().First(ctx)
		if err != nil {
			return nil, err
		}
		if lote.Cantidad.Cmp(item.Cantidad) < 0 {
			invalidos.Add(campo, fmt.Sprintf("El lote elegido solo tiene %s %s.", Cantidad(lote.Cantidad), item.Insumo.Unidad))
		}
	}
	if len(invalidos) > 0 {
		return web.InvalidErrors(invalidos), nil
	}

	return nil, nil
}

// Cantidad escribe una cantidad sin ceros de más: 2.500 → 2.5.
func Cantidad(d numeric.Decimal) string {
	s := d.Round(3).String()
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}

	return s
}

// venceAntes es el vencimiento más cercano de los lotes de donde salió: el lote del destino no debe
// parecer más fresco que lo que de verdad llega.
func venceAntes(consumos []inventario.Consumo) *date.Date {
	var antes *date.Date
	for _, c := range consumos {
		if v := c.Lote.VenceEn; v != nil && (antes == nil || v.Before(*antes)) {
			antes = v
		}
	}

	return antes
}

// codigoUnico es el código del lote si todo salió de uno solo que lo tiene.
func codigoUnico(consumos []inventario.Consumo) *string {
	if len(consumos) != 1 {
		return nil
	}

	return consumos[0].Lote.Codigo
}

// DelUsuario trae el traslado de la ruta si sale de una sucursal del usuario o, ya enviado, llega a una.
func DelUsuario(r *web.Request) (models.Traslado, *web.Response) {
	traslado, err := model.FromRoute[models.Traslado](r, "traslado")
	if err != nil {
		return traslado, web.Fail(err)
	}
	user := models.CurrentUser(r)
	llega := traslado.Estado != models.TrasladoBorrador && user.EnSucursal(traslado.DestinoID)
	if !user.EnSucursal(traslado.OrigenID) && !llega {
		return traslado, web.Abort(http.StatusNotFound)
	}

	return traslado, nil
}

// DelOrigen trae el traslado de la ruta si sale de una sucursal del usuario: solo ahí se envía o se anula.
func DelOrigen(r *web.Request) (models.Traslado, *web.Response) {
	traslado, fail := DelUsuario(r)
	if fail != nil {
		return traslado, fail
	}
	if !models.CurrentUser(r).EnSucursal(traslado.OrigenID) {
		return traslado, web.Invalid("traslado", "Esto lo hace la sucursal de origen.")
	}

	return traslado, nil
}

// Bloqueado vuelve a leer el traslado bloqueándolo, para que no se envíe, reciba y anule a la vez.
func Bloqueado(ctx context.Context, id int64) (models.Traslado, error) {
	return model.Query[models.Traslado]().WhereEq("id", id).LockForUpdate().First(ctx)
}

func conRelaciones() *model.Builder[models.Traslado] {
	return model.Query[models.Traslado]().
		With("origen", "destino", "user", "enviador", "receptor", "anulador", "items.insumo", "items.lote")
}

// Detalle trae el traslado con sus sucursales, quién hizo cada paso y sus insumos.
func Detalle(ctx context.Context, id int64) (models.Traslado, error) {
	return conRelaciones().WhereEq("id", id).First(ctx)
}

// Listado trae los últimos traslados que salen de la sucursal o que, ya enviados, llegan a ella.
func Listado(ctx context.Context, sucursalID int64) ([]models.Traslado, error) {
	return conRelaciones().
		WhereRaw("(origen_id = ? or (destino_id = ? and estado <> ?))", sucursalID, sucursalID, models.TrasladoBorrador).
		OrderByDesc("id").
		Limit(300).
		Get(ctx)
}

// Pendientes son los traslados ya enviados que todavía no se reciben, vistos desde una sucursal: los
// que mandó (Enviados) y los que le llegan (PorRecibir).
type Pendientes struct {
	Enviados   int `json:"enviados"`
	PorRecibir int `json:"por_recibir"`
}

// PendientesDe cuenta los traslados en camino de cada una de esas sucursales.
func PendientesDe(ctx context.Context, ids []int64) (map[int64]Pendientes, error) {
	type conteo struct {
		SucursalID int64
		Cantidad   int
	}
	contar := func(ctx context.Context, columna string) ([]conteo, error) {
		return db.Table("traslados").Select(columna+" as sucursal_id").SelectRaw("count(*) as cantidad").
			WhereIn(columna, ids).WhereEq("estado", models.TrasladoEnviado).GroupBy(columna).Get[conteo](ctx)
	}

	var enviados, porRecibir []conteo
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			enviados, err = contar(ctx, "origen_id")
			return err
		},
		func(ctx context.Context) (err error) {
			porRecibir, err = contar(ctx, "destino_id")
			return err
		},
	)
	pendientes := map[int64]Pendientes{}
	for _, c := range enviados {
		p := pendientes[c.SucursalID]
		p.Enviados = c.Cantidad
		pendientes[c.SucursalID] = p
	}
	for _, c := range porRecibir {
		p := pendientes[c.SucursalID]
		p.PorRecibir = c.Cantidad
		pendientes[c.SucursalID] = p
	}

	return pendientes, err
}

// Index lleva a los traslados de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("traslado.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "traslados.show")
}

// Listar autoriza y trae los traslados de la sucursal de la ruta; lo comparten la web y la API.
func Listar(r *web.Request) (models.Sucursal, []models.Traslado, *web.Response) {
	if err := auth.Authorize(r, models.Can("traslado.list")); err != nil {
		return models.Sucursal{}, nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, nil, fail
	}
	traslados, err := Listado(r, sucursal.ID)
	if err != nil {
		return sucursal, nil, web.Fail(err)
	}

	return sucursal, traslados, nil
}

func Show(r *web.Request) *web.Response {
	sucursal, lista, fail := Listar(r)
	if fail != nil {
		return fail
	}

	var (
		sucursales     []models.Sucursal
		destinos       []models.Sucursal
		insumos        []stock.Fila
		lotes          []models.InsumoLote
		requerimientos []models.Requerimiento
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			destinos, err = model.Query[models.Sucursal]().
				WhereEq("activo", true).WhereNe("id", sucursal.ID).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			filas, err := stock.DeSucursal(ctx, sucursal.ID)
			insumos = stock.Asignadas(filas)
			return err
		},
		func(ctx context.Context) (err error) {
			lotes, err = stock.Lotes(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			requerimientos, err = model.Query[models.Requerimiento]().
				WhereEq("estado", models.RequerimientoAprobado).WhereNe("sucursal_id", sucursal.ID).
				With("items").OrderByDesc("id").Limit(100).Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Traslados/Index", inertia.Props{
		"sucursal":       sucursal,
		"sucursales":     sucursales,
		"traslados":      lista,
		"destinos":       destinos,
		"insumos":        insumos,
		"lotes":          lotes,
		"requerimientos": conInsumos(requerimientos),
	})
}

// conInsumos deja los requerimientos que piden algún insumo, solo con esos ítems: los bienes no se trasladan.
func conInsumos(requerimientos []models.Requerimiento) []models.Requerimiento {
	quedan := make([]models.Requerimiento, 0, len(requerimientos))
	for _, req := range requerimientos {
		req.Items = slices.DeleteFunc(req.Items, func(i models.RequerimientoItem) bool { return i.InsumoID == nil })
		if len(req.Items) > 0 {
			quedan = append(quedan, req)
		}
	}

	return quedan
}

func Store(r *web.Request) *web.Response {
	traslado, fail := Crear(r)
	if fail != nil {
		return fail
	}

	mensaje := fmt.Sprintf("Traslado #%d guardado como borrador", traslado.ID)
	if traslado.Estado == models.TrasladoEnviado {
		mensaje = fmt.Sprintf("Traslado #%d enviado", traslado.ID)
	}
	inertia.Flash(r, "toast", mensaje)

	return web.Back()
}
