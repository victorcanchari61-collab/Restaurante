// Package metas guarda lo que cada sucursal se propone vender en el mes y lo compara con lo que va
// vendiendo: cuánto lleva, a qué ritmo, cómo cerraría el mes y cuánto le falta por día.
package metas

import (
	"cmp"
	"context"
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

	"app/handlers/areas"
	"app/handlers/foodcost"
	"app/handlers/reportes"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

const (
	dia      = "2006-01-02"
	formaMes = "2006-01"
)

var (
	cien      = numeric.FromInt(100)
	patronMes = `^\d{4}-(0[1-9]|1[0-2])$`
)

type MetaForm struct {
	Mes            string           `json:"mes"`
	Monto          numeric.Decimal  `json:"monto"`
	TicketObjetivo *numeric.Decimal `json:"ticket_objetivo"`
	// Pesos de lunes a domingo para repartir la meta por día; vacío, todos los días pesan igual.
	Pesos []int `json:"pesos"`
}

func (f *MetaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Mes, reglas.Requerido, reglas.Formato(patronMes, "Elige un mes válido.")).Label("mes"),
		rule.Field(&f.Monto, reglas.Requerido, reglas.MinNumero(0), reglas.MaxNumero(999999999)).
			Label("meta").Invalid(reglas.NoEsNumero),
		rule.Field(&f.TicketObjetivo, reglas.MinNumero(0), reglas.MaxNumero(999999)).
			Label("ticket promedio").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Pesos).Label("pesos").Invalid("Los pesos van como una lista de números."),
	)
}

// revisar pide una meta mayor que 0 y, si reparte por día de la semana, un peso de 0 a 100 por día
// con alguno mayor que 0.
func (f *MetaForm) revisar() *web.Response {
	if f.Monto.Sign() <= 0 {
		return web.Invalid("monto", "La meta debe ser mayor que 0.")
	}
	if f.TicketObjetivo != nil && f.TicketObjetivo.Sign() <= 0 {
		f.TicketObjetivo = nil
	}
	if len(f.Pesos) == 0 {
		return nil
	}
	if len(f.Pesos) != 7 {
		return web.Invalid("pesos", "Pon un peso por cada día de la semana.")
	}
	suma := 0
	for _, p := range f.Pesos {
		if p < 0 || p > 100 {
			return web.Invalid("pesos", "Cada peso va de 0 a 100.")
		}
		suma += p
	}
	if suma == 0 {
		return web.Invalid("pesos", "Algún día de la semana tiene que pesar.")
	}

	return nil
}

func (f *MetaForm) pesos() *db.JSON[[]int] {
	if len(f.Pesos) == 0 {
		return nil
	}

	return &db.JSON[[]int]{V: f.Pesos}
}

// pesosColumna es el valor para la columna: NULL sin pesos.
func (f *MetaForm) pesosColumna() any {
	if pesos := f.pesos(); pesos != nil {
		return pesos
	}

	return nil
}

// DiaMeta es lo que tocaba vender un día del mes y lo que se vendió.
type DiaMeta struct {
	Fecha   string           `json:"fecha"`
	Meta    *numeric.Decimal `json:"meta"`
	Vendido numeric.Decimal  `json:"vendido"`
	Pedidos int              `json:"pedidos"`
}

// Avance es cómo va una sucursal en el mes frente a su meta. Los porcentajes y montos que dependen de
// la meta son nil si la sucursal no tiene meta ese mes. La meta a la fecha y la proyección reparten el
// mes según los pesos de cada día de la semana: la proyección supone que se sigue vendiendo al ritmo
// que se lleva frente a esa meta (con pesos iguales, el promedio diario por los días del mes).
type Avance struct {
	SucursalID             int64             `json:"sucursal_id"`
	Sucursal               string            `json:"sucursal"`
	Mes                    string            `json:"mes"`
	Meta                   *models.MetaVenta `json:"meta"`
	Vendido                numeric.Decimal   `json:"vendido"`
	Pedidos                int               `json:"pedidos"`
	Ticket                 numeric.Decimal   `json:"ticket"`
	Cumplimiento           *numeric.Decimal  `json:"cumplimiento"`
	MetaALaFecha           *numeric.Decimal  `json:"meta_a_la_fecha"`
	Ritmo                  *numeric.Decimal  `json:"ritmo"`
	Proyeccion             *numeric.Decimal  `json:"proyeccion"`
	ProyeccionCumplimiento *numeric.Decimal  `json:"proyeccion_cumplimiento"`
	Faltante               *numeric.Decimal  `json:"faltante"`
	NecesarioPorDia        *numeric.Decimal  `json:"necesario_por_dia"`
	DiasMes                int               `json:"dias_mes"`
	DiasTranscurridos      int               `json:"dias_transcurridos"`
	DiasRestantes          int               `json:"dias_restantes"`
	Dias                   []DiaMeta         `json:"dias"`
}

// Calcular compara lo vendido en el mes (que empieza en inicio, en hora de Perú) con su meta, a la
// hora hoy. Hoy cuenta como día transcurrido para el ritmo y como día restante para lo que falta:
// todavía se puede vender.
func Calcular(meta *models.MetaVenta, rep reportes.Reporte, inicio, hoy time.Time) Avance {
	hoy = hoy.In(models.Lima)
	fin := inicio.AddDate(0, 1, 0)
	diasMes := fin.AddDate(0, 0, -1).Day()
	avance := Avance{
		Mes: inicio.Format(formaMes), Meta: meta, Vendido: rep.Vendido.Round(2), Pedidos: rep.Pedidos,
		Ticket: rep.Promedio.Round(2), DiasMes: diasMes,
	}
	switch {
	case !hoy.Before(fin):
		avance.DiasTranscurridos = diasMes
	case !hoy.Before(inicio):
		avance.DiasTranscurridos = hoy.Day()
		avance.DiasRestantes = diasMes - hoy.Day() + 1
	default:
		avance.DiasRestantes = diasMes
	}

	semana := [7]int{1, 1, 1, 1, 1, 1, 1}
	if meta != nil {
		semana = meta.PesosSemana()
	}
	pesos := make([]int, diasMes)
	total, hechos := 0, 0
	for i := range pesos {
		pesos[i] = semana[(int(inicio.AddDate(0, 0, i).Weekday())+6)%7]
		total += pesos[i]
		if i < avance.DiasTranscurridos {
			hechos += pesos[i]
		}
	}
	parte := func(peso int) numeric.Decimal {
		return meta.Monto.Mul(numeric.FromInt(int64(peso))).Div(numeric.FromInt(int64(total)), 2)
	}

	vendidos := map[string]reportes.Dia{}
	for _, d := range rep.PorDia {
		vendidos[d.Fecha] = d
	}
	avance.Dias = make([]DiaMeta, diasMes)
	for i := range avance.Dias {
		fecha := inicio.AddDate(0, 0, i).Format(dia)
		d := DiaMeta{Fecha: fecha, Vendido: vendidos[fecha].Vendido.Round(2), Pedidos: vendidos[fecha].Pedidos}
		if meta != nil {
			d.Meta = new(parte(pesos[i]))
		}
		avance.Dias[i] = d
	}

	if hechos > 0 {
		avance.Proyeccion = new(avance.Vendido.Mul(numeric.FromInt(int64(total))).Div(numeric.FromInt(int64(hechos)), 2))
	}
	if meta == nil || meta.Monto.Sign() <= 0 {
		return avance
	}

	avance.Cumplimiento = new(avance.Vendido.Mul(cien).Div(meta.Monto, 2))
	avance.MetaALaFecha = new(parte(hechos))
	if avance.MetaALaFecha.Sign() > 0 {
		avance.Ritmo = new(avance.Vendido.Mul(cien).Div(*avance.MetaALaFecha, 2))
	}
	if avance.Proyeccion != nil {
		avance.ProyeccionCumplimiento = new(avance.Proyeccion.Mul(cien).Div(meta.Monto, 2))
	}
	faltante := meta.Monto.Sub(avance.Vendido).Round(2)
	if faltante.Sign() < 0 {
		faltante = numeric.Decimal{}.Round(2)
	}
	avance.Faltante = &faltante
	if avance.DiasRestantes > 0 {
		avance.NecesarioPorDia = new(faltante.Div(numeric.FromInt(int64(avance.DiasRestantes)), 2))
	}

	return avance
}

// LeerMes toma el mes de la consulta ("2026-12"); por defecto, el de hoy en hora de Perú.
func LeerMes(r *web.Request) (time.Time, *web.Response) {
	consulta := struct {
		Mes string `json:"mes"`
	}{}
	if err := r.QueryInto(&consulta); err != nil {
		return time.Time{}, web.Fail(err)
	}
	if consulta.Mes == "" {
		consulta.Mes = Hoy(r).Format(formaMes)
	}
	inicio, err := time.ParseInLocation(formaMes, consulta.Mes, models.Lima)
	if err != nil {
		return inicio, web.Invalid("mes", "Elige un mes válido.")
	}

	return inicio, nil
}

// Hoy es ahora en hora de Perú, con el reloj de la aplicación (los tests lo mueven).
func Hoy(ctx context.Context) time.Time {
	return date.Now(ctx).In(models.Lima)
}

// Avanzar trae la meta y lo vendido de la sucursal en el mes y calcula cómo va.
func Avanzar(ctx context.Context, sucursal models.Sucursal, inicio time.Time) (Avance, error) {
	var (
		meta *models.MetaVenta
		rep  reportes.Reporte
	)
	err := task.Run(ctx,
		func(ctx context.Context) error {
			metas, err := model.Query[models.MetaVenta]().
				WhereEq("sucursal_id", sucursal.ID).WhereEq("mes", inicio.Format(formaMes)).Limit(1).Get(ctx)
			if len(metas) > 0 {
				meta = &metas[0]
			}
			return err
		},
		func(ctx context.Context) (err error) {
			periodo := reportes.Periodo{Desde: inicio.Format(dia), Hasta: inicio.AddDate(0, 1, -1).Format(dia)}
			rep, err = reportes.Generar(ctx, sucursal.ID, periodo)
			return err
		},
	)
	if err != nil {
		return Avance{}, err
	}

	avance := Calcular(meta, rep, inicio, Hoy(ctx))
	avance.SucursalID, avance.Sucursal = sucursal.ID, sucursal.Nombre

	return avance, nil
}

// Ranking es el avance del mes de esas sucursales, de la que más cumple a la que menos; las que no
// tienen meta van al final.
func Ranking(ctx context.Context, sucursales []models.Sucursal, inicio time.Time) ([]Avance, error) {
	lista := make([]Avance, len(sucursales))
	tareas := make([]func(context.Context) error, len(sucursales))
	for i, s := range sucursales {
		tareas[i] = func(ctx context.Context) (err error) {
			lista[i], err = Avanzar(ctx, s, inicio)
			return err
		}
	}
	if err := task.Run(ctx, tareas...); err != nil {
		return nil, err
	}

	slices.SortStableFunc(lista, func(a, b Avance) int {
		switch {
		case a.Cumplimiento == nil && b.Cumplimiento == nil:
			return cmp.Compare(a.Sucursal, b.Sucursal)
		case a.Cumplimiento == nil:
			return 1
		case b.Cumplimiento == nil:
			return -1
		}
		return cmp.Or(b.Cumplimiento.Cmp(*a.Cumplimiento), cmp.Compare(a.Sucursal, b.Sucursal))
	})

	return lista, nil
}

// DeLaSucursal autoriza y calcula el avance del mes pedido en la sucursal de la ruta; lo comparten
// la web y la API.
func DeLaSucursal(r *web.Request) (models.Sucursal, Avance, *web.Response) {
	if err := auth.Authorize(r, models.Can("meta.list")); err != nil {
		return models.Sucursal{}, Avance{}, web.Fail(err)
	}
	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return sucursal, Avance{}, fail
	}
	inicio, fail := LeerMes(r)
	if fail != nil {
		return sucursal, Avance{}, fail
	}

	avance, err := Avanzar(r, sucursal, inicio)
	if err != nil {
		return sucursal, avance, web.Fail(err)
	}

	return sucursal, avance, nil
}

// DeLaEmpresa autoriza y arma el ranking del mes pedido con las sucursales del usuario.
func DeLaEmpresa(r *web.Request) ([]Avance, *web.Response) {
	if err := auth.Authorize(r, models.Can("meta.list")); err != nil {
		return nil, web.Fail(err)
	}
	inicio, fail := LeerMes(r)
	if fail != nil {
		return nil, fail
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return nil, web.Fail(err)
	}

	ranking, err := Ranking(r, sucursales, inicio)
	if err != nil {
		return nil, web.Fail(err)
	}

	return ranking, nil
}

// DelMes son las metas que esas sucursales tienen en el mes que empieza en inicio, por sucursal.
func DelMes(ctx context.Context, ids []int64, inicio time.Time) (map[int64]models.MetaVenta, error) {
	lista, err := model.Query[models.MetaVenta]().WhereIn("sucursal_id", ids).WhereEq("mes", inicio.Format(formaMes)).Get(ctx)
	metas := make(map[int64]models.MetaVenta, len(lista))
	for _, m := range lista {
		metas[m.SucursalID] = m
	}

	return metas, err
}

// Historial son las metas de la sucursal, la más reciente primero.
func Historial(ctx context.Context, sucursalID int64) ([]models.MetaVenta, error) {
	return model.Query[models.MetaVenta]().WhereEq("sucursal_id", sucursalID).OrderByDesc("mes").Limit(120).Get(ctx)
}

// Listado autoriza y trae las metas de la sucursal de la ruta; lo usa la API.
func Listado(r *web.Request) ([]models.MetaVenta, *web.Response) {
	if err := auth.Authorize(r, models.Can("meta.list")); err != nil {
		return nil, web.Fail(err)
	}
	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return nil, fail
	}

	metas, err := Historial(r, sucursal.ID)
	if err != nil {
		return nil, web.Fail(err)
	}

	return metas, nil
}

// DelUsuario trae la meta de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.MetaVenta, *web.Response) {
	meta, err := model.FromRoute[models.MetaVenta](r, "meta")
	if err != nil {
		return meta, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(meta.SucursalID) {
		return meta, web.Abort(http.StatusNotFound)
	}

	return meta, nil
}

// Crear pone la meta del mes a la sucursal de la ruta: una por mes.
func Crear(r *web.Request) (models.MetaVenta, *web.Response) {
	var meta models.MetaVenta
	if err := auth.Authorize(r, models.Can("meta.create")); err != nil {
		return meta, web.Fail(err)
	}
	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return meta, fail
	}
	form, fail := leerForm(r)
	if fail != nil {
		return meta, fail
	}
	if fail := mesLibre(r, sucursal.ID, form.Mes, 0); fail != nil {
		return meta, fail
	}

	userID := models.CurrentUser(r).ID
	meta = models.MetaVenta{
		SucursalID: sucursal.ID, Mes: form.Mes, Monto: form.Monto.Round(2), TicketObjetivo: redondeado(form.TicketObjetivo),
		Pesos: form.pesos(), UserID: &userID,
	}
	if err := model.Create(r, &meta); err != nil {
		return meta, web.Fail(err)
	}

	return meta, nil
}

// Editar cambia la meta de la ruta.
func Editar(r *web.Request) (models.MetaVenta, *web.Response) {
	if err := auth.Authorize(r, models.Can("meta.edit")); err != nil {
		return models.MetaVenta{}, web.Fail(err)
	}
	meta, fail := DelUsuario(r)
	if fail != nil {
		return meta, fail
	}
	form, fail := leerForm(r)
	if fail != nil {
		return meta, fail
	}
	if fail := mesLibre(r, meta.SucursalID, form.Mes, meta.ID); fail != nil {
		return meta, fail
	}

	err := model.Update(r, &meta, db.Values{
		"mes": form.Mes, "monto": form.Monto.Round(2), "ticket_objetivo": redondeado(form.TicketObjetivo),
		"pesos": form.pesosColumna(),
	})
	if err != nil {
		return meta, web.Fail(err)
	}

	return meta, nil
}

// Eliminar borra la meta de la ruta; lo vendido no cambia.
func Eliminar(r *web.Request) (models.MetaVenta, *web.Response) {
	if err := auth.Authorize(r, models.Can("meta.delete")); err != nil {
		return models.MetaVenta{}, web.Fail(err)
	}
	meta, fail := DelUsuario(r)
	if fail != nil {
		return meta, fail
	}
	if err := model.Delete(r, &meta); err != nil {
		return meta, web.Fail(err)
	}

	return meta, nil
}

func leerForm(r *web.Request) (*MetaForm, *web.Response) {
	form, err := r.Validate[MetaForm]()
	if err != nil {
		return nil, web.Fail(err)
	}
	if fail := form.revisar(); fail != nil {
		return nil, fail
	}

	return &form, nil
}

func mesLibre(ctx context.Context, sucursalID int64, mes string, salvo int64) *web.Response {
	existe, err := model.Query[models.MetaVenta]().
		WhereEq("sucursal_id", sucursalID).WhereEq("mes", mes).WhereNe("id", salvo).Exists(ctx)
	if err != nil {
		return web.Fail(err)
	}
	if existe {
		return web.Invalid("mes", "Esta sucursal ya tiene meta para ese mes.")
	}

	return nil
}

func redondeado(n *numeric.Decimal) *numeric.Decimal {
	if n == nil {
		return nil
	}

	return new(n.Round(2))
}

// FoodCost es el food cost de la carta de la sucursal frente a su objetivo (el de Costo por plato).
type FoodCost struct {
	Objetivo numeric.Decimal  `json:"objetivo"`
	Carta    *numeric.Decimal `json:"carta"`
}

func foodCostDe(ctx context.Context, sucursal models.Sucursal) (FoodCost, error) {
	platos, err := foodcost.Platos(ctx, sucursal)
	if err != nil {
		return FoodCost{}, err
	}
	resumen := foodcost.Resumir(platos, sucursal)

	return FoodCost{Objetivo: resumen.Objetivo, Carta: resumen.FoodCost}, nil
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("meta.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "metas.show")
}

func Show(r *web.Request) *web.Response {
	sucursal, avance, fail := DeLaSucursal(r)
	if fail != nil {
		return fail
	}
	inicio, _ := LeerMes(r)

	var (
		sucursales []models.Sucursal
		ranking    []Avance
		historial  []models.MetaVenta
		costo      FoodCost
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			if err != nil {
				return err
			}
			ranking, err = Ranking(ctx, sucursales, inicio)
			return err
		},
		func(ctx context.Context) (err error) {
			historial, err = Historial(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			costo, err = foodCostDe(ctx, sucursal)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}
	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Metas/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"mes":        avance.Mes,
		"mes_actual": Hoy(r).Format(formaMes),
		"avance":     avance,
		"ranking":    ranking,
		"metas":      historial,
		"food_cost":  costo,
	})
}

func Store(r *web.Request) *web.Response {
	meta, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Meta de %s guardada", meta.Mes))

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	meta, fail := Editar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Meta de %s actualizada", meta.Mes))

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	meta, fail := Eliminar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Meta de %s eliminada", meta.Mes))

	return web.Back()
}
