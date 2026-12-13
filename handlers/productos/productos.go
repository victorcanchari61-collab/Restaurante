// Package productos guarda la carta de cada sucursal: cada una vende sus propios platos, en sus
// categorías y preparados en sus estaciones.
package productos

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalogo"
	"app/handlers/areas"
	"app/handlers/foodcost"
	"app/handlers/modificadores"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type ProductoForm struct {
	CategoriaID int64           `json:"categoria_id"`
	EstacionID  *int64          `json:"estacion_id"`
	Nombre      string          `json:"nombre"`
	Descripcion *string         `json:"descripcion"`
	Precio      numeric.Decimal `json:"precio"`
	Activo      bool            `json:"activo"`
	Tipo        string          `json:"tipo"`
	// Cuándo se vende: días del 1 (lunes) al 7 y horas "HH:MM"; vacío es siempre. Tipo, días, horas y
	// modificadores que no vienen en el cuerpo no cambian.
	Dias          []int   `json:"dias"`
	HoraDesde     *string `json:"hora_desde"`
	HoraHasta     *string `json:"hora_hasta"`
	Modificadores []int64 `json:"modificadores"`
	// Precio en otros canales; si no viene, no cambian.
	Precios *PreciosForm `json:"precios"`

	sucursalID int64
	actual     *models.Producto
}

func (f *ProductoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CategoriaID, reglas.Requerido,
			model.Exists[models.Categoria]().Where("sucursal_id", f.sucursalID).
				Message("Elige una categoría de esta sucursal."),
		).Label("categoría").Invalid(reglas.NoEsNumero),
		rule.Field(&f.EstacionID,
			model.Exists[models.Estacion]().Where("sucursal_id", f.sucursalID).
				Message("Elige una estación de esta sucursal."),
		).Label("estación").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150),
			model.Unique[models.Producto]().Where("sucursal_id", f.sucursalID).Ignore(f.actual).
				Message("Ya existe un producto con ese nombre en esta sucursal."),
		).Label("nombre"),
		rule.Field(&f.Descripcion, reglas.MaxTexto(500)).Label("descripción"),
		rule.Field(&f.Precio, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("precio").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Tipo, reglas.Opcion(models.ProductoSimple, models.ProductoCombo)).Label("tipo"),
		rule.Field(&f.Dias, rule.Each(rule.Min(1).Message(diasValidos), rule.Max(7).Message(diasValidos))).
			Label("días").Invalid(diasValidos),
		rule.Field(&f.HoraDesde, reglas.Formato(formatoHora, "Escribe la hora como 12:00.")).Label("hora desde"),
		rule.Field(&f.HoraHasta, reglas.Formato(formatoHora, "Escribe la hora como 16:00.")).Label("hora hasta"),
		rule.Field(&f.Modificadores,
			rule.Max(20).Message("Asigna como máximo :max grupos de modificadores."),
			rule.Each(model.Exists[models.ModificadorGrupo]().Where("sucursal_id", f.sucursalID).
				Message("Elige grupos de modificadores de esta sucursal.")),
		).Label("modificadores").Invalid("Los modificadores van como una lista de números."),
	)
}

// PreciosForm es el precio del producto para llevar, delivery y en la carta QR; vacío es el del salón.
type PreciosForm struct {
	Llevar   *numeric.Decimal `json:"llevar"`
	Delivery *numeric.Decimal `json:"delivery"`
	Qr       *numeric.Decimal `json:"qr"`
}

func (f *PreciosForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Llevar, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("precio para llevar").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Delivery, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("precio delivery").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Qr, reglas.MinNumero(0), reglas.MaxNumero(99999999)).
			Label("precio en la carta QR").Invalid(reglas.NoEsNumero),
	)
}

const diasValidos = "Los días van del 1 (lunes) al 7 (domingo)."

const formatoHora = `^([01]\d|2[0-3]):[0-5]\d$`

func (f *ProductoForm) Fill(p *models.Producto) {
	p.CategoriaID = f.CategoriaID
	p.EstacionID = f.EstacionID
	p.Nombre = f.Nombre
	p.Descripcion = f.Descripcion
	p.Precio = f.Precio
	p.Activo = f.Activo
	if f.Tipo != "" {
		p.Tipo = f.Tipo
	} else if p.Tipo == "" {
		p.Tipo = models.ProductoSimple
	}
	if f.Dias != nil {
		p.Dias = dias(f.Dias)
	}
	if f.HoraDesde != nil {
		p.HoraDesde = limpio(f.HoraDesde)
	}
	if f.HoraHasta != nil {
		p.HoraHasta = limpio(f.HoraHasta)
	}
	if f.Precios != nil {
		p.PrecioLlevar = redondo(f.Precios.Llevar)
		p.PrecioDelivery = redondo(f.Precios.Delivery)
		p.PrecioQr = redondo(f.Precios.Qr)
	}
}

func redondo(precio *numeric.Decimal) *numeric.Decimal {
	if precio == nil {
		return nil
	}

	return new(precio.Round(2))
}

// dias guarda los días elegidos como "1,3,5"; ninguno o todos es todos los días (nil).
func dias(elegidos []int) *string {
	if len(elegidos) == 0 || len(elegidos) >= 7 {
		return nil
	}

	ordenados := slices.Clone(elegidos)
	slices.Sort(ordenados)
	texto := make([]string, 0, len(ordenados))
	for _, d := range slices.Compact(ordenados) {
		texto = append(texto, strconv.Itoa(d))
	}
	if len(texto) == 7 {
		return nil
	}

	return new(strings.Join(texto, ","))
}

func limpio(texto *string) *string {
	if texto == nil || strings.TrimSpace(*texto) == "" {
		return nil
	}

	return new(strings.TrimSpace(*texto))
}

// guardar guarda el producto y, si vinieron, sus grupos de modificadores. Un producto que ya va
// dentro de un combo no puede volverse combo: no se meten combos en combos.
func guardar(r *web.Request, producto *models.Producto, form ProductoForm) *web.Response {
	if producto.EsCombo() && producto.ID != 0 {
		enCombo, err := model.Query[models.ComboComponente]().WhereEq("producto_id", producto.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if enCombo {
			return web.Invalid("tipo", "Este producto va dentro de un combo: no puede ser un combo.")
		}
	}

	err := db.Transaction(r, func(ctx context.Context) error {
		guardar := model.Save[models.Producto]
		if producto.ID == 0 {
			guardar = model.Create[models.Producto]
		}
		if err := guardar(ctx, producto); err != nil {
			return err
		}
		if form.Modificadores == nil {
			return nil
		}
		_, err := model.Sync(ctx, producto, "modificadores", form.Modificadores)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// Validar valida el formulario de un producto nuevo (actual nil) o existente de la sucursal: su
// categoría y su estación deben ser de la misma sucursal.
func Validar(r *web.Request, sucursalID int64, actual *models.Producto) (ProductoForm, error) {
	form := ProductoForm{sucursalID: sucursalID, actual: actual}
	err := r.ValidateInto(&form)

	return form, err
}

// DelUsuario trae el producto de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Producto, *web.Response) {
	producto, err := model.FromRoute[models.Producto](r, "producto")
	if err != nil {
		return producto, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(producto.SucursalID) {
		return producto, web.Abort(http.StatusNotFound)
	}

	return producto, nil
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Producto, error) {
	return model.Query[models.Producto]().WhereEq("sucursal_id", sucursalID).
		With("categoria", "estacion", "modificadores").WithQuery("componentes", enOrden).OrderBy("nombre").Get(ctx)
}

// enOrden trae los platos de un combo por grupo, en su orden, con su producto.
func enOrden(q *model.Builder[models.ComboComponente]) *model.Builder[models.ComboComponente] {
	return q.OrderBy("orden").OrderBy("id").With("producto")
}

// Completo trae el producto con sus grupos de modificadores y los platos del combo, como lo devuelve la API.
func Completo(ctx context.Context, id int64) (models.Producto, error) {
	return model.Query[models.Producto]().WhereEq("id", id).With("categoria", "estacion", "modificadores").
		WithQuery("componentes", enOrden).First(ctx)
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Producto, *web.Response) {
	var producto models.Producto
	if err := auth.Authorize(r, models.Can("producto.create")); err != nil {
		return producto, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return producto, fail
	}

	form, err := Validar(r, sucursal.ID, nil)
	if err != nil {
		return producto, web.Fail(err)
	}

	producto.SucursalID = sucursal.ID
	form.Fill(&producto)

	return producto, guardar(r, &producto, form)
}

func Actualizar(r *web.Request) (models.Producto, *web.Response) {
	if err := auth.Authorize(r, models.Can("producto.edit")); err != nil {
		return models.Producto{}, web.Fail(err)
	}

	producto, fail := DelUsuario(r)
	if fail != nil {
		return producto, fail
	}

	form, err := Validar(r, producto.SucursalID, &producto)
	if err != nil {
		return producto, web.Fail(err)
	}

	form.Fill(&producto)

	return producto, guardar(r, &producto, form)
}

// Eliminar borra el producto si nunca se pidió.
func Eliminar(r *web.Request) (models.Producto, *web.Response) {
	if err := auth.Authorize(r, models.Can("producto.delete")); err != nil {
		return models.Producto{}, web.Fail(err)
	}

	producto, fail := DelUsuario(r)
	if fail != nil {
		return producto, fail
	}

	vendido, err := model.Query[models.PedidoItem]().WhereEq("producto_id", producto.ID).Exists(r)
	if err != nil {
		return producto, web.Fail(err)
	}
	if vendido {
		return producto, web.Invalid("producto", "Este producto ya se pidió; desactívalo en lugar de eliminarlo.")
	}
	enCombo, err := model.Query[models.ComboComponente]().WhereEq("producto_id", producto.ID).Exists(r)
	if err != nil {
		return producto, web.Fail(err)
	}
	if enCombo {
		return producto, web.Invalid("producto", "Este producto va dentro de un combo; quítalo del combo antes de eliminarlo.")
	}

	if err := model.Delete(r, &producto); err != nil {
		return producto, web.Fail(err)
	}

	return producto, nil
}

// Index lleva a la carta de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "productos.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("producto.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		productos  []models.Producto
		categorias []models.Categoria
		estaciones []models.Estacion
		insumos    []models.Insumo
		sucursales []models.Sucursal
		grupos     []models.ModificadorGrupo
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			productos, err = model.Query[models.Producto]().WhereEq("sucursal_id", sucursal.ID).
				With("recetas.insumo", "modificadores").WithQuery("componentes", enOrden).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			grupos, err = modificadores.Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			insumos, err = model.Query[models.Insumo]().WhereIn("id", catalogo.Insumos.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			categorias, err = model.Query[models.Categoria]().WhereEq("sucursal_id", sucursal.ID).
				WithCount("productos").OrderBy("orden").OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			estaciones, err = model.Query[models.Estacion]().WhereEq("sucursal_id", sucursal.ID).OrderBy("nombre").Get(ctx)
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

	return inertia.Render("Productos/Index", inertia.Props{
		"sucursal":      sucursal,
		"sucursales":    sucursales,
		"productos":     productos,
		"categorias":    categorias,
		"estaciones":    estaciones,
		"insumos":       insumos,
		"modificadores": grupos,
		"costos":        foodcost.Costos(productos, sucursal),
	})
}

func Store(r *web.Request) *web.Response {
	producto, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Producto creado")

	return web.RedirectRoute("productos.show", "sucursal", producto.SucursalID)
}

func Update(r *web.Request) *web.Response {
	producto, fail := Actualizar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Producto actualizado")

	return web.RedirectRoute("productos.show", "sucursal", producto.SucursalID)
}

func Destroy(r *web.Request) *web.Response {
	producto, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Producto eliminado")

	return web.RedirectRoute("productos.show", "sucursal", producto.SucursalID)
}
