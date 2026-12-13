// Package promociones guarda los descuentos que se aplican solos al cobrar: un porcentaje a toda la
// carta, a una categoría o a un producto, en ciertos días, horas (happy hour) y fechas.
package promociones

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

const formatoHora = `^([01]\d|2[0-3]):[0-5]\d$`

type PromocionForm struct {
	SucursalID  *int64           `json:"sucursal_id"`
	Nombre      string           `json:"nombre"`
	Tipo        string           `json:"tipo"`
	Porcentaje  numeric.Decimal  `json:"porcentaje"`
	Precio      *numeric.Decimal `json:"precio"`
	Alcance     string           `json:"alcance"`
	Canales     []string         `json:"canales"`
	CategoriaID *int64           `json:"categoria_id"`
	ProductoID  *int64           `json:"producto_id"`
	Dias        []int            `json:"dias"`
	HoraDesde   *string          `json:"hora_desde"`
	HoraHasta   *string          `json:"hora_hasta"`
	Desde       *date.Date       `json:"desde"`
	Hasta       *date.Date       `json:"hasta"`
	Activo      bool             `json:"activo"`
}

func (f *PromocionForm) Rules() validation.Rules {
	// Las categorías y los productos son de la carta de una sucursal: la promoción también.
	deCarta := f.Alcance == models.AlcanceCategoria || f.Alcance == models.AlcanceProducto
	var sucursal any
	if f.SucursalID != nil {
		sucursal = *f.SucursalID
	}
	// Sin tipo, porcentaje: como eran todas antes de haber tipos.
	if f.Tipo == "" {
		f.Tipo = models.PromocionPorcentaje
	}

	return validation.For(f,
		rule.Field(&f.SucursalID,
			rule.When(deCarta, rule.Required.Message("Elige la sucursal de la carta a la que aplica.")),
			model.Exists[models.Sucursal]().Message("Esa sucursal no existe."),
		).Label("sucursal").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(100)).Label("nombre"),
		rule.Field(&f.Tipo, reglas.Opcion(models.TiposPromocion...)).Label("tipo"),
		rule.Field(&f.Porcentaje,
			rule.When(f.Tipo == models.PromocionPorcentaje, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(100)),
		).Label("porcentaje").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Precio,
			rule.When(f.Tipo == models.PromocionPrecioFijo, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(99999999)),
		).Label("precio").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Canales, rule.Each(reglas.Opcion(models.Canales...))).
			Label("canales").Invalid("Los canales van como una lista: mesa, llevar, delivery, qr."),
		rule.Field(&f.Alcance, reglas.Requerido, reglas.Opcion(models.AlcancesPromocion...)).Label("alcance"),
		rule.Field(&f.CategoriaID,
			rule.When(f.Alcance == models.AlcanceCategoria, reglas.Requerido,
				model.Exists[models.Categoria]().Where("sucursal_id", sucursal).
					Message("Esa categoría no es de la carta de la sucursal elegida.")),
		).Label("categoría").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ProductoID,
			rule.When(f.Alcance == models.AlcanceProducto, reglas.Requerido,
				model.Exists[models.Producto]().Where("sucursal_id", sucursal).
					Message("Ese producto no es de la carta de la sucursal elegida.")),
		).Label("producto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.HoraDesde, reglas.Formato(formatoHora, "Escribe la hora como 17:00.")).Label("hora desde"),
		rule.Field(&f.HoraHasta, reglas.Formato(formatoHora, "Escribe la hora como 19:00.")).Label("hora hasta"),
		rule.Field(&f.Desde).Label("desde").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Hasta).Label("hasta").Invalid("Escribe una fecha válida."),
	)
}

// revisar valida lo que las reglas no alcanzan: los días, que las fechas y horas no estén al revés
// o iguales y que un precio fijo sea para una categoría o un producto.
func (f *PromocionForm) revisar() *web.Response {
	if f.Tipo == models.PromocionPrecioFijo && f.Alcance == models.AlcanceTodo {
		return web.Invalid("alcance", "Un precio fijo es para una categoría o un producto, no para toda la carta.")
	}
	if f.Tipo == models.PromocionPrecioFijo && (f.Precio == nil || f.Precio.Sign() <= 0) {
		return web.Invalid("precio", "El precio fijo debe ser mayor que 0.")
	}
	if f.HoraDesde != nil && f.HoraHasta != nil && *f.HoraDesde != "" && *f.HoraDesde == *f.HoraHasta {
		return web.Invalid("hora_hasta", "La hora final es igual a la inicial.")
	}
	for _, d := range f.Dias {
		if d < 1 || d > 7 {
			return web.Invalid("dias", "Los días van del 1 (lunes) al 7 (domingo).")
		}
	}
	if f.Desde != nil && f.Hasta != nil && f.Hasta.Before(*f.Desde) {
		return web.Invalid("hasta", "La fecha final es antes de la inicial.")
	}

	return nil
}

func (f *PromocionForm) Fill(p *models.Promocion) {
	p.SucursalID = f.SucursalID
	p.Nombre = strings.TrimSpace(f.Nombre)
	p.Tipo = f.Tipo
	p.Porcentaje, p.Precio = numeric.Decimal{}, nil
	switch f.Tipo {
	case models.PromocionPorcentaje:
		p.Porcentaje = f.Porcentaje.Round(2)
	case models.PromocionPrecioFijo:
		p.Precio = new(f.Precio.Round(2))
	}
	p.Alcance = f.Alcance
	p.Canales = models.ListaCanales(f.Canales)
	p.CategoriaID, p.ProductoID = nil, nil
	switch f.Alcance {
	case models.AlcanceCategoria:
		p.CategoriaID = f.CategoriaID
	case models.AlcanceProducto:
		p.ProductoID = f.ProductoID
	}
	p.Dias = nil
	if len(f.Dias) > 0 && len(f.Dias) < 7 {
		dias := slices.Clone(f.Dias)
		slices.Sort(dias)
		texto := make([]string, 0, len(dias))
		for _, d := range slices.Compact(dias) {
			texto = append(texto, strconv.Itoa(d))
		}
		lista := strings.Join(texto, ",")
		p.Dias = &lista
	}
	p.HoraDesde = activos.Limpio(f.HoraDesde)
	p.HoraHasta = activos.Limpio(f.HoraHasta)
	p.Desde, p.Hasta = f.Desde, f.Hasta
	p.Activo = f.Activo
}

func Listado(ctx context.Context) ([]models.Promocion, error) {
	return model.Query[models.Promocion]().OrderByDesc("activo").OrderBy("nombre").Get(ctx)
}

func guardar(r *web.Request, promocion *models.Promocion, crear bool) *web.Response {
	form, err := r.Validate[PromocionForm]()
	if err != nil {
		return web.Fail(err)
	}
	if fail := form.revisar(); fail != nil {
		return fail
	}
	if form.SucursalID != nil && !models.CurrentUser(r).EnSucursal(*form.SucursalID) {
		return web.Invalid("sucursal_id", "No puedes crear promociones para esa sucursal.")
	}

	form.Fill(promocion)
	if crear {
		err = model.Create(r, promocion)
	} else {
		err = model.Save(r, promocion)
	}
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Promocion, *web.Response) {
	var promocion models.Promocion
	if err := auth.Authorize(r, models.Can("promocion.create")); err != nil {
		return promocion, web.Fail(err)
	}

	return promocion, guardar(r, &promocion, true)
}

func Actualizar(r *web.Request) (models.Promocion, *web.Response) {
	if err := auth.Authorize(r, models.Can("promocion.edit")); err != nil {
		return models.Promocion{}, web.Fail(err)
	}

	promocion, err := model.FromRoute[models.Promocion](r, "promocion")
	if err != nil {
		return promocion, web.Fail(err)
	}

	return promocion, guardar(r, &promocion, false)
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("promocion.delete")); err != nil {
		return web.Fail(err)
	}

	promocion, err := model.FromRoute[models.Promocion](r, "promocion")
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &promocion); err != nil {
		return web.Fail(err)
	}

	return nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("promocion.list")); err != nil {
		return web.Fail(err)
	}

	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}
	ids := make([]any, len(sucursales))
	for i, s := range sucursales {
		ids[i] = s.ID
	}

	var (
		promociones []models.Promocion
		categorias  []models.Categoria
		productos   []models.Producto
	)
	err = task.Run(r,
		func(ctx context.Context) (err error) {
			promociones, err = Listado(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			categorias, err = model.Query[models.Categoria]().WhereIn("sucursal_id", ids).OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			productos, err = model.Query[models.Producto]().WhereIn("sucursal_id", ids).OrderBy("nombre").Get(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	ahora := models.Ahora()

	return inertia.Render("Promociones/Index", inertia.Props{
		"promociones": promociones,
		"categorias":  categorias,
		"productos":   productos,
		"sucursales":  sucursales,
		"hoy":         date.Of(ahora),
		"hora":        ahora.Format("15:04"),
		"dia":         (int(ahora.Weekday())+6)%7 + 1,
	})
}

func Store(r *web.Request) *web.Response {
	promocion, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Promoción "+promocion.Nombre+" creada")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Promoción actualizada")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Promoción eliminada")

	return web.Back()
}
