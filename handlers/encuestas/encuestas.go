// Package encuestas muestra lo que los clientes calificaron de su visita en una sucursal: cada
// respuesta con su mozo y su cajero, el promedio, cuántos quedaron contentos y cuántos respondieron.
package encuestas

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/areas"
	"app/handlers/reportes"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

const dia = "2006-01-02"

// Filtros son las fechas de respuesta (por defecto, del primero del mes a hoy) y, para la lista,
// el puntaje (1 a 5 o "bajas") y si traen comentario.
type Filtros struct {
	Desde      string `json:"desde"`
	Hasta      string `json:"hasta"`
	Puntaje    string `json:"puntaje"`
	Comentario string `json:"comentario"`
}

type filtrosLista struct {
	Puntaje    string `json:"puntaje"`
	Comentario string `json:"comentario"`
}

func (f *filtrosLista) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Puntaje, reglas.Opcion("1", "2", "3", "4", "5", "bajas")).Label("puntaje"),
		rule.Field(&f.Comentario, reglas.Opcion("si")).Label("comentario"),
	)
}

// Respuesta es una encuesta con quién atendió y quién cobró la visita.
type Respuesta struct {
	models.Encuesta
	Mesa   *string `json:"mesa"`
	Tipo   string  `json:"tipo"`
	Mozo   *string `json:"mozo"`
	Cajero *string `json:"cajero"`
}

type Aspecto struct {
	Clave      string           `json:"clave"`
	Nombre     string           `json:"nombre"`
	Respuestas int              `json:"respuestas"`
	Promedio   *numeric.Decimal `json:"promedio"`
}

type Persona struct {
	Nombre     string           `json:"nombre"`
	Respuestas int              `json:"respuestas"`
	Promedio   *numeric.Decimal `json:"promedio"`
	Bajas      int              `json:"bajas"`
}

// Resumen son las cifras de todas las respuestas del periodo, sin los filtros de la lista. Satisfechos
// es el % que puso 4 o 5 estrellas y Tasa el % de los pedidos cobrados en el periodo que respondió.
type Resumen struct {
	Respuestas  int              `json:"respuestas"`
	Promedio    *numeric.Decimal `json:"promedio"`
	Satisfechos *numeric.Decimal `json:"satisfechos"`
	Bajas       int              `json:"bajas"`
	Cobrados    int              `json:"cobrados"`
	Tasa        *numeric.Decimal `json:"tasa"`
	Aspectos    []Aspecto        `json:"aspectos"`
	Mozos       []Persona        `json:"mozos"`
}

// Listado autoriza, lee los filtros y trae las respuestas de la sucursal de la ruta con su resumen;
// lo comparten la web y la API.
func Listado(r *web.Request) (models.Sucursal, Filtros, []Respuesta, Resumen, *web.Response) {
	var filtros Filtros
	if err := auth.Authorize(r, models.Can("encuesta.list")); err != nil {
		return models.Sucursal{}, filtros, nil, Resumen{}, web.Fail(err)
	}
	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, filtros, nil, Resumen{}, fail
	}
	periodo, fail := reportes.Leer(r)
	if fail != nil {
		return sucursal, filtros, nil, Resumen{}, fail
	}
	var lista filtrosLista
	if err := r.QueryInto(&lista); err != nil {
		return sucursal, filtros, nil, Resumen{}, web.Fail(err)
	}
	filtros = Filtros{Desde: periodo.Desde, Hasta: periodo.Hasta, Puntaje: lista.Puntaje, Comentario: lista.Comentario}

	respuestas, cobrados, err := Buscar(r, sucursal.ID, periodo)
	if err != nil {
		return sucursal, filtros, nil, Resumen{}, web.Fail(err)
	}

	return sucursal, filtros, Filtrar(respuestas, filtros), Resumir(respuestas, cobrados), nil
}

// Buscar trae las respuestas de la sucursal en el periodo (la última primero) y cuántos pedidos se
// cobraron en él.
func Buscar(ctx context.Context, sucursalID int64, p reportes.Periodo) ([]Respuesta, int, error) {
	desde, _ := time.ParseInLocation(dia, p.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, p.Hasta, models.Lima)
	fin := hasta.AddDate(0, 0, 1)

	var (
		encuestas []models.Encuesta
		cobrados  int
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			encuestas, err = model.Query[models.Encuesta]().
				WhereEq("sucursal_id", sucursalID).WhereGe("created_at", desde).WhereLt("created_at", fin).
				With("pedido.user", "pedido.mesa").OrderByDesc("id").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			cobrados, err = model.Query[models.Pedido]().
				WhereEq("sucursal_id", sucursalID).WhereEq("estado", models.PedidoPagado).
				WhereGe("cobrado_en", desde).WhereLt("cobrado_en", fin).Count(ctx)
			return err
		},
	)
	if err != nil {
		return nil, 0, err
	}

	cajeros, err := cajerosDe(ctx, encuestas)
	if err != nil {
		return nil, 0, err
	}

	respuestas := make([]Respuesta, len(encuestas))
	for i, e := range encuestas {
		respuestas[i] = Respuesta{Encuesta: e, Cajero: cajeros[e.PedidoID]}
		if p := e.Pedido; p != nil {
			respuestas[i].Tipo = p.Tipo
			if p.User != nil {
				respuestas[i].Mozo = &p.User.Name
			}
			if p.Mesa != nil {
				respuestas[i].Mesa = &p.Mesa.Numero
			}
		}
		respuestas[i].Pedido = nil
	}

	return respuestas, cobrados, nil
}

// PorSucursal resume las respuestas del periodo de cada una de esas sucursales, sin mozos ni tasa de
// respuesta: solo las encuestas, de una vez para todas.
func PorSucursal(ctx context.Context, ids []int64, p reportes.Periodo) (map[int64]Resumen, error) {
	desde, _ := time.ParseInLocation(dia, p.Desde, models.Lima)
	hasta, _ := time.ParseInLocation(dia, p.Hasta, models.Lima)
	encuestas, err := model.Query[models.Encuesta]().
		WhereIn("sucursal_id", ids).WhereGe("created_at", desde).WhereLt("created_at", hasta.AddDate(0, 0, 1)).Get(ctx)
	if err != nil {
		return nil, err
	}

	porSucursal := map[int64][]Respuesta{}
	for _, e := range encuestas {
		porSucursal[e.SucursalID] = append(porSucursal[e.SucursalID], Respuesta{Encuesta: e})
	}
	resumenes := make(map[int64]Resumen, len(porSucursal))
	for id, respuestas := range porSucursal {
		resumen := Resumir(respuestas, 0)
		resumen.Mozos = nil
		resumenes[id] = resumen
	}

	return resumenes, nil
}

// cajerosDe dice quién cobró cada pedido: quien registró su primer pago.
func cajerosDe(ctx context.Context, encuestas []models.Encuesta) (map[int64]*string, error) {
	cajeros := map[int64]*string{}
	if len(encuestas) == 0 {
		return cajeros, nil
	}
	ids := make([]any, len(encuestas))
	for i, e := range encuestas {
		ids[i] = e.PedidoID
	}

	pagos, err := model.Query[models.Pago]().WhereIn("pedido_id", ids).OrderBy("id").Get(ctx)
	if err != nil || len(pagos) == 0 {
		return cajeros, err
	}
	userIDs := make([]any, len(pagos))
	for i, p := range pagos {
		userIDs[i] = p.UserID
	}
	usuarios, err := model.Query[models.User]().WhereIn("id", userIDs).Get(ctx)
	if err != nil {
		return nil, err
	}
	nombres := map[int64]string{}
	for _, u := range usuarios {
		nombres[u.ID] = u.Name
	}
	for _, p := range pagos {
		if nombre, ok := nombres[p.UserID]; ok && cajeros[p.PedidoID] == nil {
			cajeros[p.PedidoID] = &nombre
		}
	}

	return cajeros, nil
}

// Filtrar deja las respuestas con ese puntaje y, si se pide, solo las que traen comentario.
func Filtrar(respuestas []Respuesta, f Filtros) []Respuesta {
	lista := make([]Respuesta, 0, len(respuestas))
	for _, r := range respuestas {
		switch {
		case f.Puntaje == "bajas" && !r.Baja():
			continue
		case f.Puntaje != "" && f.Puntaje != "bajas" && f.Puntaje != strconv.Itoa(r.Puntaje):
			continue
		case f.Comentario == "si" && r.Comentario == nil:
			continue
		}
		lista = append(lista, r)
	}

	return lista
}

var aspectos = []struct {
	clave, nombre string
	valor         func(models.Encuesta) *int
}{
	{"comida", "Comida", func(e models.Encuesta) *int { return e.Comida }},
	{"atencion", "Atención", func(e models.Encuesta) *int { return e.Atencion }},
	{"rapidez", "Rapidez", func(e models.Encuesta) *int { return e.Rapidez }},
	{"limpieza", "Limpieza", func(e models.Encuesta) *int { return e.Limpieza }},
}

// Resumir saca las cifras de las respuestas: promedio general y por aspecto, satisfechos, bajas,
// tasa de respuesta frente a los pedidos cobrados y cómo le fue a cada mozo (el peor primero).
func Resumir(respuestas []Respuesta, cobrados int) Resumen {
	resumen := Resumen{Respuestas: len(respuestas), Cobrados: cobrados}
	general, contentos := promedio{}, 0
	porAspecto := make([]promedio, len(aspectos))
	mozos := map[string]*Persona{}
	porMozo := map[string]*promedio{}
	for _, r := range respuestas {
		general.sumar(r.Puntaje)
		if r.Puntaje >= 4 {
			contentos++
		}
		if r.Baja() {
			resumen.Bajas++
		}
		for i, a := range aspectos {
			if v := a.valor(r.Encuesta); v != nil {
				porAspecto[i].sumar(*v)
			}
		}

		nombre := "—"
		if r.Mozo != nil {
			nombre = *r.Mozo
		}
		if mozos[nombre] == nil {
			mozos[nombre], porMozo[nombre] = &Persona{Nombre: nombre}, &promedio{}
		}
		mozos[nombre].Respuestas++
		porMozo[nombre].sumar(r.Puntaje)
		if r.Baja() {
			mozos[nombre].Bajas++
		}
	}

	resumen.Promedio = general.valor()
	resumen.Satisfechos = porcentaje(contentos, resumen.Respuestas)
	resumen.Tasa = porcentaje(resumen.Respuestas, cobrados)
	for i, a := range aspectos {
		resumen.Aspectos = append(resumen.Aspectos, Aspecto{
			Clave: a.clave, Nombre: a.nombre, Respuestas: porAspecto[i].n, Promedio: porAspecto[i].valor(),
		})
	}
	resumen.Mozos = []Persona{}
	for nombre, p := range mozos {
		p.Promedio = porMozo[nombre].valor()
		resumen.Mozos = append(resumen.Mozos, *p)
	}
	slices.SortFunc(resumen.Mozos, func(a, b Persona) int {
		return cmp.Or(a.Promedio.Cmp(*b.Promedio), cmp.Compare(a.Nombre, b.Nombre))
	})

	return resumen
}

type promedio struct {
	suma, n int
}

func (p *promedio) sumar(v int) {
	p.suma += v
	p.n++
}

func (p promedio) valor() *numeric.Decimal {
	if p.n == 0 {
		return nil
	}

	return new(numeric.FromInt(int64(p.suma)).Div(numeric.FromInt(int64(p.n)), 2))
}

func porcentaje(parte, total int) *numeric.Decimal {
	if total == 0 {
		return nil
	}

	return new(numeric.FromInt(int64(parte)*100).Div(numeric.FromInt(int64(total)), 2))
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("encuesta.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "encuestas.show")
}

func Show(r *web.Request) *web.Response {
	sucursal, filtros, respuestas, resumen, fail := Listado(r)
	if fail != nil {
		return fail
	}

	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}
	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Encuestas/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"filtros":    filtros,
		"encuestas":  respuestas,
		"resumen":    resumen,
	})
}
