// Package ordenescompra es la compra central de la empresa: una orden a un proveedor con cada insumo
// repartido entre las sucursales que lo reciben. Puede armarse consolidando requerimientos aprobados
// de varias sucursales, que quedan atendidos por la orden. Nace como borrador (se edita o se borra);
// aprobarla, enviarla, recibirla en cada sucursal, anularla e imprimirla son sus propios paquetes.
package ordenescompra

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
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

	"app/handlers/activos"
	"app/handlers/bancos"
	"app/handlers/compras"
	"app/handlers/comprobantes"
	"app/handlers/detracciones"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type OrdenForm struct {
	ProveedorID int64      `json:"proveedor_id"`
	EntregaEn   *date.Date `json:"entrega_en"`
	Condicion   string     `json:"condicion"`
	Nota        *string    `json:"nota"`
	// Los requerimientos aprobados que consolida (solo al crearla). Sin items, la orden se arma con
	// lo que piden: cada insumo con lo de cada sucursal.
	Requerimientos []int64    `json:"requerimientos"`
	Items          []ItemForm `json:"items"`
}

func (f *OrdenForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProveedorID, reglas.Requerido,
			model.Exists[models.Proveedor]().Message("Ese proveedor no existe."),
		).Label("proveedor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.EntregaEn).Label("fecha de entrega").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Condicion, reglas.Requerido, reglas.Opcion(models.CondicionesCompra...)).Label("condición"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&f.Requerimientos,
			rule.Max(50).Message("Consolida como máximo :max requerimientos."),
			rule.Each(model.Exists[models.Requerimiento]().Message("Ese requerimiento no existe.")),
		).Label("requerimientos"),
		rule.Field(&f.Items,
			rule.When(len(f.Requerimientos) == 0, rule.Required.Message("Agrega al menos un insumo.")),
			rule.Max(100).Message("Una orden lleva como máximo :max insumos."),
		).Label("insumos"),
	)
}

// ItemForm es un insumo, su precio (sin él, el costo del insumo) y cuánto va a cada sucursal.
type ItemForm struct {
	InsumoID int64            `json:"insumo_id"`
	Costo    *numeric.Decimal `json:"costo"`
	Destinos []DestinoForm    `json:"destinos"`
}

func (i *ItemForm) Rules() validation.Rules {
	return validation.For(i,
		rule.Field(&i.InsumoID, reglas.Requerido, model.Exists[models.Insumo]().Message("Este insumo no existe.")).
			Label("insumo").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("precio").Invalid(reglas.NoEsNumero),
		rule.Field(&i.Destinos,
			rule.Required.Message("Indica a qué sucursales va."),
			rule.Max(100).Message("Reparte entre :max sucursales como máximo."),
		).Label("sucursales"),
	)
}

type DestinoForm struct {
	SucursalID int64           `json:"sucursal_id"`
	Cantidad   numeric.Decimal `json:"cantidad"`
}

func (d *DestinoForm) Rules() validation.Rules {
	return validation.For(d,
		rule.Field(&d.SucursalID, reglas.Requerido, model.Exists[models.Sucursal]().Message("Esa sucursal no existe.")).
			Label("sucursal").Invalid(reglas.NoEsNumero),
		rule.Field(&d.Cantidad, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(9999999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
	)
}

// Crear arma la orden en borrador; lo comparten la web y la API.
func Crear(r *web.Request) (models.OrdenCompra, *web.Response) {
	var orden models.OrdenCompra
	if err := auth.Authorize(r, models.Can("ordencompra.create")); err != nil {
		return orden, web.Fail(err)
	}

	form, err := r.Validate[OrdenForm]()
	if err != nil {
		return orden, web.Fail(err)
	}
	user := models.CurrentUser(r)
	requerimientos, fail := porConsolidar(r, user, form.Requerimientos)
	if fail != nil {
		return orden, fail
	}
	if len(form.Items) == 0 {
		form.Items = Consolidar(requerimientos)
	}
	items, fail := armar(r, user, form)
	if fail != nil {
		return orden, fail
	}

	orden = models.OrdenCompra{
		ProveedorID: form.ProveedorID,
		UserID:      &user.ID,
		Estado:      models.OrdenBorrador,
		Fecha:       date.Of(models.Ahora()),
	}
	llenar(&orden, form, items)
	err = db.Transaction(r, func(ctx context.Context) error {
		if fail, err = atender(ctx, requerimientos, user.ID); fail != nil {
			return errYaNo
		}
		if err != nil {
			return err
		}
		if err := model.Create(ctx, &orden); err != nil {
			return err
		}
		if err := guardarItems(ctx, orden.ID, items); err != nil {
			return err
		}
		for _, req := range requerimientos {
			if err := db.Table("orden_compra_requerimiento").Insert(ctx, db.Values{
				"orden_compra_id": orden.ID, "requerimiento_id": req.ID,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if fail != nil {
		return orden, fail
	}
	if err != nil {
		return orden, web.Fail(err)
	}

	return orden, nil
}

// errYaNo deshace la orden cuando un requerimiento dejó de estar aprobado mientras se armaba.
var errYaNo = errors.New("un requerimiento ya no está aprobado")

// Actualizar cambia un borrador: proveedor, condiciones e ítems (se reemplazan todos). Los
// requerimientos que consolida no cambian.
func Actualizar(r *web.Request) (models.OrdenCompra, *web.Response) {
	if err := auth.Authorize(r, models.Can("ordencompra.edit")); err != nil {
		return models.OrdenCompra{}, web.Fail(err)
	}

	orden, fail := Gestionable(r)
	if fail != nil {
		return orden, fail
	}
	if orden.Estado != models.OrdenBorrador {
		return orden, web.Invalid("orden", "Solo se edita una orden en borrador.")
	}

	form, err := r.Validate[OrdenForm]()
	if err != nil {
		return orden, web.Fail(err)
	}
	if len(form.Items) == 0 {
		return orden, web.Invalid("items", "Agrega al menos un insumo.")
	}
	items, fail := armar(r, models.CurrentUser(r), form)
	if fail != nil {
		return orden, fail
	}

	orden.ProveedorID = form.ProveedorID
	llenar(&orden, form, items)
	err = db.Transaction(r, func(ctx context.Context) error {
		if _, err := model.Query[models.OrdenCompraItem]().WhereEq("orden_compra_id", orden.ID).Delete(ctx); err != nil {
			return err
		}
		if err := guardarItems(ctx, orden.ID, items); err != nil {
			return err
		}

		return model.Save(ctx, &orden)
	})
	if err != nil {
		return orden, web.Fail(err)
	}

	return orden, nil
}

// Eliminar borra un borrador y suelta los requerimientos que consolidaba.
func Eliminar(r *web.Request) (models.OrdenCompra, *web.Response) {
	if err := auth.Authorize(r, models.Can("ordencompra.delete")); err != nil {
		return models.OrdenCompra{}, web.Fail(err)
	}

	orden, fail := Gestionable(r)
	if fail != nil {
		return orden, fail
	}
	if orden.Estado != models.OrdenBorrador {
		return orden, web.Invalid("orden", "Solo se borra una orden en borrador; si ya se aprobó, anúlala.")
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		if err := Liberar(ctx, orden.ID); err != nil {
			return err
		}

		return model.Delete(ctx, &orden)
	})
	if err != nil {
		return orden, web.Fail(err)
	}

	return orden, nil
}

func llenar(orden *models.OrdenCompra, form OrdenForm, items []models.OrdenCompraItem) {
	orden.EntregaEn = form.EntregaEn
	orden.Condicion = form.Condicion
	orden.Nota = activos.Limpio(form.Nota)
	orden.Total = numeric.Decimal{}
	for _, i := range items {
		orden.Total = orden.Total.Add(i.Subtotal)
	}
	orden.Total = orden.Total.Round(2)
}

func guardarItems(ctx context.Context, ordenID int64, items []models.OrdenCompraItem) error {
	for _, item := range items {
		destinos := item.Destinos
		item.Destinos = nil
		item.OrdenCompraID = ordenID
		if err := model.Create(ctx, &item); err != nil {
			return err
		}
		for i := range destinos {
			destinos[i].OrdenCompraID = ordenID
			destinos[i].OrdenCompraItemID = item.ID
		}
		if err := model.CreateMany(ctx, destinos); err != nil {
			return err
		}
	}

	return nil
}

// armar revisa los ítems: insumos activos sin repetir, sucursales sin repetir en cada insumo (y que
// el usuario atiende) con cantidad. Cada ítem suma lo de sus sucursales, al precio dado o al costo del
// insumo.
func armar(ctx context.Context, user *models.User, form OrdenForm) ([]models.OrdenCompraItem, *web.Response) {
	ids := make([]int64, len(form.Items))
	for i, item := range form.Items {
		ids[i] = item.InsumoID
	}
	insumos := map[int64]models.Insumo{}
	lista, err := model.Query[models.Insumo]().WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, web.Fail(err)
	}
	for _, i := range lista {
		insumos[i.ID] = i
	}

	var invalidos validation.Errors
	vistos := map[int64]bool{}
	items := make([]models.OrdenCompraItem, 0, len(form.Items))
	for n, f := range form.Items {
		campo := fmt.Sprintf("items.%d.", n)
		insumo := insumos[f.InsumoID]
		switch {
		case vistos[f.InsumoID]:
			invalidos.Add(campo+"insumo_id", "Este insumo ya está en la orden.")
		case !insumo.Activo:
			invalidos.Add(campo+"insumo_id", "Este insumo está desactivado.")
		}
		vistos[f.InsumoID] = true

		costo := insumo.Costo
		if f.Costo != nil {
			costo = *f.Costo
		}
		item := models.OrdenCompraItem{InsumoID: f.InsumoID, Descripcion: insumo.Nombre, Unidad: insumo.Unidad, Costo: costo.Round(4)}
		sucursales := map[int64]bool{}
		for m, d := range f.Destinos {
			destino := fmt.Sprintf("%sdestinos.%d.", campo, m)
			switch {
			case sucursales[d.SucursalID]:
				invalidos.Add(destino+"sucursal_id", "Esta sucursal ya está en este insumo.")
			case !user.EnSucursal(d.SucursalID):
				invalidos.Add(destino+"sucursal_id", "No compras para esa sucursal.")
			}
			sucursales[d.SucursalID] = true
			if d.Cantidad.Sign() <= 0 {
				invalidos.Add(destino+"cantidad", "La cantidad debe ser mayor que 0.")
			}
			cantidad := d.Cantidad.Round(3)
			item.Cantidad = item.Cantidad.Add(cantidad)
			item.Destinos = append(item.Destinos, models.OrdenCompraDestino{SucursalID: d.SucursalID, Cantidad: cantidad})
		}
		item.Cantidad = item.Cantidad.Round(3)
		item.Subtotal = item.Cantidad.Mul(item.Costo).Round(2)
		items = append(items, item)
	}
	if len(invalidos) > 0 {
		return nil, web.InvalidErrors(invalidos)
	}

	return items, nil
}

// porConsolidar trae los requerimientos por consolidar: aprobados, de sucursales del usuario y que
// piden algún insumo (los bienes no van en una orden de compra).
func porConsolidar(ctx context.Context, user *models.User, ids []int64) ([]models.Requerimiento, *web.Response) {
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	if len(ids) == 0 {
		return nil, nil
	}
	requerimientos, err := model.Query[models.Requerimiento]().WhereIn("id", ids).With("items").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, web.Fail(err)
	}
	for _, req := range requerimientos {
		switch {
		case !user.EnSucursal(req.SucursalID):
			return nil, web.Invalid("requerimientos", fmt.Sprintf("El requerimiento #%d es de otra sucursal.", req.ID))
		case req.Estado != models.RequerimientoAprobado:
			return nil, web.Invalid("requerimientos", fmt.Sprintf("El requerimiento #%d no está aprobado.", req.ID))
		case !slices.ContainsFunc(req.Items, func(i models.RequerimientoItem) bool { return i.InsumoID != nil }):
			return nil, web.Invalid("requerimientos", fmt.Sprintf("El requerimiento #%d no pide insumos.", req.ID))
		}
	}

	return requerimientos, nil
}

// Consolidar junta lo que piden los requerimientos: un ítem por insumo, con lo de cada sucursal
// sumado y el costo estimado del primero que lo trae.
func Consolidar(requerimientos []models.Requerimiento) []ItemForm {
	type clave struct{ insumo, sucursal int64 }
	var items []ItemForm
	porInsumo := map[int64]int{}
	porDestino := map[clave]int{}
	for _, req := range requerimientos {
		for _, i := range req.Items {
			pedida := i.Pedida()
			if i.InsumoID == nil || pedida.Sign() <= 0 {
				continue
			}
			n, ok := porInsumo[*i.InsumoID]
			if !ok {
				n = len(items)
				porInsumo[*i.InsumoID] = n
				items = append(items, ItemForm{InsumoID: *i.InsumoID})
			}
			item := &items[n]
			if item.Costo == nil && i.Costo.Sign() > 0 {
				costo := i.Costo
				item.Costo = &costo
			}
			k := clave{*i.InsumoID, req.SucursalID}
			if m, ok := porDestino[k]; ok {
				item.Destinos[m].Cantidad = item.Destinos[m].Cantidad.Add(pedida)
				continue
			}
			porDestino[k] = len(item.Destinos)
			item.Destinos = append(item.Destinos, DestinoForm{SucursalID: req.SucursalID, Cantidad: pedida})
		}
	}

	return items
}

// atender bloquea los requerimientos, que deben seguir aprobados, y los deja atendidos por la orden:
// así ni una compra suelta ni un traslado los atiende dos veces.
func atender(ctx context.Context, requerimientos []models.Requerimiento, userID int64) (*web.Response, error) {
	ahora := time.Now()
	for _, req := range requerimientos {
		actual, err := model.Query[models.Requerimiento]().WhereEq("id", req.ID).LockForUpdate().First(ctx)
		if err != nil {
			return nil, err
		}
		if actual.Estado != models.RequerimientoAprobado {
			return web.Invalid("requerimientos", fmt.Sprintf("El requerimiento #%d ya no está aprobado.", req.ID)), nil
		}
		if err := model.Update(ctx, &actual, db.Values{
			"estado": models.RequerimientoAtendido, "atendido_por": userID, "atendido_en": ahora,
		}); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

// Liberar devuelve a aprobados los requerimientos que la orden atendía, sin lo recibido: la orden se
// borró o se anuló y pueden atenderse de otra forma.
func Liberar(ctx context.Context, ordenID int64) error {
	ligados := db.Table("orden_compra_requerimiento").Select("requerimiento_id").WhereEq("orden_compra_id", ordenID)
	_, err := model.Query[models.Requerimiento]().WhereIn("id", ligados).WhereEq("estado", models.RequerimientoAtendido).
		Update(ctx, db.Values{"estado": models.RequerimientoAprobado, "atendido_por": nil, "atendido_en": nil})
	if err != nil {
		return err
	}
	ligados = db.Table("orden_compra_requerimiento").Select("requerimiento_id").WhereEq("orden_compra_id", ordenID)
	_, err = model.Query[models.RequerimientoItem]().WhereIn("requerimiento_id", ligados).
		Update(ctx, db.Values{"cantidad_recibida": nil})

	return err
}

// DelUsuario trae la orden de la ruta. Quien tiene una sucursal fija solo ve las que van a ella.
func DelUsuario(r *web.Request) (models.OrdenCompra, *web.Response) {
	orden, err := model.FromRoute[models.OrdenCompra](r, "orden")
	if err != nil {
		return orden, web.Fail(err)
	}
	user := models.CurrentUser(r)
	if user.SucursalID == nil {
		return orden, nil
	}
	llega, err := model.Query[models.OrdenCompraDestino]().
		WhereEq("orden_compra_id", orden.ID).WhereEq("sucursal_id", *user.SucursalID).Exists(r)
	if err != nil {
		return orden, web.Fail(err)
	}
	if !llega {
		return orden, web.Abort(http.StatusNotFound)
	}

	return orden, nil
}

// Gestionable trae la orden si el usuario la gestiona entera: quien tiene una sucursal fija no edita,
// aprueba, envía ni anula una orden que también va a otras sucursales.
func Gestionable(r *web.Request) (models.OrdenCompra, *web.Response) {
	orden, fail := DelUsuario(r)
	if fail != nil {
		return orden, fail
	}
	user := models.CurrentUser(r)
	if user.SucursalID == nil {
		return orden, nil
	}
	ajena, err := model.Query[models.OrdenCompraDestino]().
		WhereEq("orden_compra_id", orden.ID).WhereNe("sucursal_id", *user.SucursalID).Exists(r)
	if err != nil {
		return orden, web.Fail(err)
	}
	if ajena {
		return orden, web.Invalid("orden", "Esta orden va también a otras sucursales: la gestiona compras central.")
	}

	return orden, nil
}

// Bloqueada vuelve a leer la orden bloqueándola, para que no se reciba, anule ni apruebe a la vez.
func Bloqueada(ctx context.Context, id int64) (models.OrdenCompra, error) {
	return model.Query[models.OrdenCompra]().WhereEq("id", id).LockForUpdate().First(ctx)
}

func conRelaciones() *model.Builder[models.OrdenCompra] {
	return model.Query[models.OrdenCompra]().With(
		"proveedor", "user", "aprobador", "enviador", "anulador", "items.insumo", "items.destinos.sucursal",
		"requerimientos", "recepciones.sucursal", "recepciones.user", "recepciones.compra",
	)
}

// Detalle trae la orden con su proveedor, quién hizo cada paso, sus ítems con lo de cada sucursal,
// los requerimientos que consolida y sus recepciones con la compra de cada una.
func Detalle(ctx context.Context, id int64) (models.OrdenCompra, error) {
	return conRelaciones().WhereEq("id", id).First(ctx)
}

type Filtro struct {
	Estado string `json:"estado"`
}

// Listar autoriza y trae las últimas órdenes (?estado=); quien tiene una sucursal fija ve solo las que
// van a ella. Lo comparten la web y la API.
func Listar(r *web.Request) ([]models.OrdenCompra, *web.Response) {
	if err := auth.Authorize(r, models.Can("ordencompra.list")); err != nil {
		return nil, web.Fail(err)
	}
	var filtro Filtro
	if err := r.QueryInto(&filtro); err != nil {
		return nil, web.Fail(err)
	}

	consulta := conRelaciones().OrderByDesc("id").Limit(300)
	if user := models.CurrentUser(r); user.SucursalID != nil {
		consulta = consulta.WhereIn("id",
			db.Table("orden_compra_destinos").Select("orden_compra_id").WhereEq("sucursal_id", *user.SucursalID))
	}
	if filtro.Estado != "" {
		consulta = consulta.WhereEq("estado", filtro.Estado)
	}
	ordenes, err := consulta.Get(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	return ordenes, nil
}

// PorRecibir cuenta, en cada una de esas sucursales, las órdenes enviadas al proveedor que aún le
// deben mercadería.
func PorRecibir(ctx context.Context, ids []int64) (map[int64]int, error) {
	type conteo struct {
		SucursalID int64
		Ordenes    int
	}
	conteos, err := db.Table("orden_compra_destinos as d").Join("ordenes_compra as o", "o.id", "=", "d.orden_compra_id").
		Select("d.sucursal_id").SelectRaw("count(distinct d.orden_compra_id) as ordenes").
		WhereIn("d.sucursal_id", ids).WhereIn("o.estado", []string{models.OrdenEnviada, models.OrdenParcial}).
		WhereColumn("d.recibida", "<", "d.cantidad").GroupBy("d.sucursal_id").Get[conteo](ctx)
	ordenes := make(map[int64]int, len(conteos))
	for _, c := range conteos {
		ordenes[c.SucursalID] = c.Ordenes
	}

	return ordenes, err
}

func Index(r *web.Request) *web.Response {
	ordenes, fail := Listar(r)
	if fail != nil {
		return fail
	}

	var (
		sucursales     []models.Sucursal
		proveedores    []models.Proveedor
		insumos        []models.Insumo
		requerimientos []models.Requerimiento
		abiertas       []int64
		cuentas        []models.Cuenta
		codigos        []models.DetraccionCodigo
		emisor         *models.Emisor
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			proveedores, err = model.Query[models.Proveedor]().WhereEq("activo", true).OrderBy("razon_social").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			consulta := model.Query[models.Requerimiento]().WhereEq("estado", models.RequerimientoAprobado).
				With("items").OrderByDesc("id").Limit(200)
			if user := models.CurrentUser(r); user.SucursalID != nil {
				consulta = consulta.WhereEq("sucursal_id", *user.SucursalID)
			}
			requerimientos, err = consulta.Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			abiertas, err = db.Table("cajas").WhereEq("estado", models.CajaAbierta).Pluck[int64](ctx, "sucursal_id")
			return err
		},
		func(ctx context.Context) (err error) {
			cuentas, err = bancos.Activas(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			codigos, err = detracciones.Activos(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			emisor, err = comprobantes.EmisorActual(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("OrdenesCompra/Index", inertia.Props{
		"ordenes":        ordenes,
		"sucursales":     sucursales,
		"proveedores":    proveedores,
		"insumos":        insumos,
		"requerimientos": conInsumos(requerimientos),
		"cajas_abiertas": abiertas,
		"cuentas":        cuentas,
		"metodos":        models.MetodosPago,
		"detracciones":   codigos,
		"retencion":      compras.RetencionDe(emisor),
		"hoy":            date.Of(models.Ahora()),
	})
}

// conInsumos deja los requerimientos que piden algún insumo, solo con esos ítems.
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
	orden, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Orden de compra #%d guardada como borrador", orden.ID))

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	orden, fail := Actualizar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Orden de compra #%d actualizada", orden.ID))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	orden, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Orden de compra #%d borrada", orden.ID))

	return web.Back()
}
