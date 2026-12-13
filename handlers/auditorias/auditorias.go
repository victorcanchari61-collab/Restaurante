// Package auditorias es el llenado de los checklists en cada sucursal: quién lo llenó, cuándo y
// cuánto cumplió (el % de ítems evaluados que cumplen), con los números fuera de rango marcados.
package auditorias

import (
	"context"
	"fmt"
	"strings"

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
	"app/handlers/checklists"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type Respuesta struct {
	ItemID    int64            `json:"item_id"`
	Si        *bool            `json:"si"`
	Numero    *numeric.Decimal `json:"numero"`
	Respuesta *string          `json:"respuesta"`
}

func (r *Respuesta) Rules() validation.Rules {
	return validation.For(r,
		rule.Field(&r.ItemID, reglas.Requerido).Label("ítem").Invalid(reglas.NoEsNumero),
		rule.Field(&r.Numero, reglas.MinNumero(-99999), reglas.MaxNumero(99999)).Label("valor").Invalid(reglas.NoEsNumero),
		rule.Field(&r.Respuesta, reglas.MaxTexto(500)).Label("respuesta"),
	)
}

type RegistroForm struct {
	ChecklistID int64       `json:"checklist_id"`
	Fecha       *date.Date  `json:"fecha"`
	Observacion *string     `json:"observacion"`
	Respuestas  []Respuesta `json:"respuestas"`
}

func (f *RegistroForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ChecklistID, reglas.Requerido).Label("checklist").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Observacion, reglas.MaxTexto(500)).Label("observación"),
		rule.Field(&f.Respuestas, rule.Max(100)).Label("respuestas"),
	)
}

// Registrar lo comparten la web y la API: califica las respuestas y guarda el checklist llenado.
func Registrar(r *web.Request) (models.ChecklistRegistro, *web.Response) {
	var registro models.ChecklistRegistro
	if err := auth.Authorize(r, models.Can("auditoria.registrar")); err != nil {
		return registro, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return registro, fail
	}

	form, err := r.Validate[RegistroForm]()
	if err != nil {
		return registro, web.Fail(err)
	}
	hoy := date.Of(models.Ahora())
	fecha := hoy
	if form.Fecha != nil {
		fecha = *form.Fecha
	}
	if fecha.After(hoy) {
		return registro, web.Invalid("fecha", "La fecha no puede ser futura.")
	}

	checklist, fail := delChecklist(r, form.ChecklistID, sucursal.ID)
	if fail != nil {
		return registro, fail
	}
	respuestas, fail := responder(checklist.Items, form.Respuestas)
	if fail != nil {
		return registro, fail
	}

	userID := models.CurrentUser(r).ID
	registro = models.ChecklistRegistro{
		ChecklistID: checklist.ID, SucursalID: sucursal.ID, UserID: &userID, Nombre: checklist.Nombre,
		Tipo: checklist.Tipo, Fecha: fecha, Observacion: activos.Limpio(form.Observacion),
	}
	registro.Calificar(respuestas)

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &registro); err != nil {
			return err
		}
		for i := range respuestas {
			respuestas[i].RegistroID = registro.ID
			if err := model.Create(ctx, &respuestas[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return registro, web.Fail(err)
	}
	registro.Respuestas = respuestas

	return registro, nil
}

// delChecklist trae el checklist con sus ítems, si está activo y asignado a la sucursal.
func delChecklist(ctx context.Context, id, sucursalID int64) (models.Checklist, *web.Response) {
	lista, err := checklists.ConItems(model.Query[models.Checklist]()).WhereEq("id", id).Limit(1).Get(ctx)
	if err != nil {
		return models.Checklist{}, web.Fail(err)
	}
	if len(lista) == 0 {
		return models.Checklist{}, web.Invalid("checklist_id", "Ese checklist no existe.")
	}
	if fail := catalogo.Checklists.Revisar(ctx, sucursalID, &id, "checklist_id"); fail != nil {
		return lista[0], fail
	}
	if !lista[0].Activo {
		return lista[0], web.Invalid("checklist_id", "Ese checklist está desactivado.")
	}

	return lista[0], nil
}

// responder arma una respuesta por ítem, en el orden del checklist, con copia del ítem. Los ítems
// requeridos deben venir respondidos según su tipo.
func responder(items []models.ChecklistItem, enviadas []Respuesta) ([]models.ChecklistRespuesta, *web.Response) {
	var invalid validation.Errors
	posicion := map[int64]int{}
	delChecklist := map[int64]bool{}
	for _, it := range items {
		delChecklist[it.ID] = true
	}
	for i, e := range enviadas {
		if !delChecklist[e.ItemID] {
			invalid.Add(fmt.Sprintf("respuestas.%d.item_id", i), "Ese ítem no es de este checklist.")
			continue
		}
		posicion[e.ItemID] = i
	}

	respuestas := make([]models.ChecklistRespuesta, 0, len(items))
	for _, it := range items {
		id := it.ID
		r := models.ChecklistRespuesta{
			ItemID: &id, Orden: it.Orden, Texto: it.Texto, Tipo: it.Tipo, Minimo: it.Minimo, Maximo: it.Maximo, Unidad: it.Unidad,
		}
		i, enviada := posicion[it.ID]
		if enviada {
			e := enviadas[i]
			switch it.Tipo {
			case models.ItemSiNo:
				r.Si = e.Si
			case models.ItemNumero:
				if e.Numero != nil {
					n := e.Numero.Round(2)
					r.Numero = &n
				}
			default:
				r.Respuesta = activos.Limpio(e.Respuesta)
			}
		}
		if it.Requerido && sinResponder(r) {
			campo := "respuestas"
			if enviada {
				campo = fmt.Sprintf("respuestas.%d.%s", i, campoDe(it.Tipo))
			}
			invalid.Add(campo, "Responde: "+strings.TrimSuffix(it.Texto, "?")+".")
		}
		respuestas = append(respuestas, r)
	}

	if len(invalid) > 0 {
		return nil, web.InvalidErrors(invalid)
	}

	return respuestas, nil
}

func sinResponder(r models.ChecklistRespuesta) bool {
	return r.Si == nil && r.Numero == nil && r.Respuesta == nil
}

func campoDe(tipo string) string {
	switch tipo {
	case models.ItemSiNo:
		return "si"
	case models.ItemNumero:
		return "numero"
	default:
		return "respuesta"
	}
}

// DelDia es un checklist asignado a la sucursal con su último llenado y si hoy toca llenarlo: el
// diario, si no se llenó hoy; el semanal, si no se llenó esta semana; el libre, nunca.
type DelDia struct {
	models.Checklist
	Ultimo    *models.ChecklistRegistro `json:"ultimo"`
	Pendiente bool                      `json:"pendiente"`
}

// DeHoy trae los checklists activos de la sucursal, con sus ítems, y lo que falta llenar.
func DeHoy(ctx context.Context, sucursalID int64) ([]DelDia, error) {
	lista, err := checklists.ConItems(model.Query[models.Checklist]()).
		WhereIn("id", catalogo.Checklists.De(sucursalID)).WhereEq("activo", true).OrderBy("nombre").Get(ctx)
	if err != nil {
		return nil, err
	}

	hoy := date.Of(models.Ahora())
	dias := make([]DelDia, 0, len(lista))
	for _, c := range lista {
		d := DelDia{Checklist: c}
		ultimos, err := model.Query[models.ChecklistRegistro]().WhereEq("sucursal_id", sucursalID).
			WhereEq("checklist_id", c.ID).With("user").OrderByDesc("fecha").OrderByDesc("id").Limit(1).Get(ctx)
		if err != nil {
			return nil, err
		}
		if len(ultimos) > 0 {
			d.Ultimo = &ultimos[0]
		}
		d.Pendiente = pendiente(c.Frecuencia, d.Ultimo, hoy)
		dias = append(dias, d)
	}

	return dias, nil
}

func pendiente(frecuencia string, ultimo *models.ChecklistRegistro, hoy date.Date) bool {
	switch frecuencia {
	case models.FrecuenciaDiaria:
		return ultimo == nil || ultimo.Fecha.Before(hoy)
	case models.FrecuenciaSemanal:
		return ultimo == nil || ultimo.Fecha.Before(models.Lunes(hoy))
	default:
		return false
	}
}

// Cumplimiento resume los checklists de una sucursal: cuántos se llenaron en el periodo, su puntaje
// promedio y cuántos de los asignados faltan llenar hoy.
type Cumplimiento struct {
	Registros  int              `json:"registros"`
	Promedio   *numeric.Decimal `json:"promedio"`
	Pendientes int              `json:"pendientes"`
}

// PorSucursal saca el cumplimiento de cada una de esas sucursales entre esas fechas (inclusive), con
// lo pendiente al día hoy, en tres consultas para todas.
func PorSucursal(ctx context.Context, ids []int64, desde, hasta string, hoy date.Date) (map[int64]Cumplimiento, error) {
	type promedio struct {
		SucursalID int64
		Registros  int
		Promedio   numeric.Decimal
	}
	type asignado struct {
		SucursalID  int64
		ChecklistID int64
		Frecuencia  string
	}
	type ultimo struct {
		SucursalID  int64
		ChecklistID int64
		Fecha       date.Date
	}
	var (
		promedios []promedio
		asignados []asignado
		ultimos   []ultimo
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			promedios, err = db.Table("checklist_registros").Select("sucursal_id").
				SelectRaw("count(*) as registros, avg(puntaje) as promedio").
				WhereIn("sucursal_id", ids).WhereGe("fecha", desde).WhereLe("fecha", hasta).
				GroupBy("sucursal_id").Get[promedio](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			asignados, err = db.Table("checklist_sucursal as cs").Join("checklists as c", "c.id", "=", "cs.checklist_id").
				Select("cs.sucursal_id", "cs.checklist_id", "c.frecuencia").
				WhereIn("cs.sucursal_id", ids).WhereEq("c.activo", true).Get[asignado](ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			ultimos, err = db.Table("checklist_registros").Select("sucursal_id", "checklist_id").SelectRaw("max(fecha) as fecha").
				WhereIn("sucursal_id", ids).GroupBy("sucursal_id", "checklist_id").Get[ultimo](ctx)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	cumplimientos := map[int64]Cumplimiento{}
	for _, p := range promedios {
		cumplimientos[p.SucursalID] = Cumplimiento{Registros: p.Registros, Promedio: new(p.Promedio.Round(2))}
	}
	type clave struct{ sucursal, checklist int64 }
	ultimoDe := map[clave]*models.ChecklistRegistro{}
	for _, u := range ultimos {
		ultimoDe[clave{u.SucursalID, u.ChecklistID}] = &models.ChecklistRegistro{Fecha: u.Fecha}
	}
	for _, a := range asignados {
		if pendiente(a.Frecuencia, ultimoDe[clave{a.SucursalID, a.ChecklistID}], hoy) {
			c := cumplimientos[a.SucursalID]
			c.Pendientes++
			cumplimientos[a.SucursalID] = c
		}
	}

	return cumplimientos, nil
}

const (
	dia    = "2006-01-02"
	Limite = 500
)

// Filtros del historial: periodo, checklist y solo los que no cumplieron todo.
type Filtros struct {
	Desde       string `json:"desde"`
	Hasta       string `json:"hasta"`
	ChecklistID int64  `json:"checklist_id"`
	Incumplidos bool   `json:"incumplidos"`
}

func (f *Filtros) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Desde, rule.DateFormat(dia)),
		rule.Field(&f.Hasta, rule.DateFormat(dia)),
		rule.Field(&f.ChecklistID).Invalid(reglas.NoEsNumero),
	)
}

// Buscar trae los últimos checklists llenados en la sucursal, con los filtros de la URL.
func Buscar(r *web.Request, sucursalID int64) (Filtros, []models.ChecklistRegistro, *web.Response) {
	var filtros Filtros
	if err := r.QueryInto(&filtros); err != nil {
		return filtros, nil, web.Fail(err)
	}

	q := model.Query[models.ChecklistRegistro]().WhereEq("sucursal_id", sucursalID).With("user").
		OrderByDesc("fecha").OrderByDesc("id").Limit(Limite)
	if filtros.Desde != "" {
		q = q.WhereGe("fecha", filtros.Desde)
	}
	if filtros.Hasta != "" {
		q = q.WhereLe("fecha", filtros.Hasta)
	}
	if filtros.ChecklistID != 0 {
		q = q.WhereEq("checklist_id", filtros.ChecklistID)
	}
	if filtros.Incumplidos {
		q = q.WhereLt("puntaje", 100)
	}

	lista, err := q.Get(r)
	if err != nil {
		return filtros, nil, web.Fail(err)
	}

	return filtros, lista, nil
}

// Historial autoriza y busca lo llenado en la sucursal de la ruta; lo usa la API.
func Historial(r *web.Request) ([]models.ChecklistRegistro, *web.Response) {
	if err := auth.Authorize(r, models.Can("auditoria.list")); err != nil {
		return nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return nil, fail
	}
	_, lista, fail := Buscar(r, sucursal.ID)

	return lista, fail
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("auditoria.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "auditorias.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("auditoria.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	filtros, historial, fail := Buscar(r, sucursal.ID)
	if fail != nil {
		return fail
	}
	deHoy, err := DeHoy(r, sucursal.ID)
	if err != nil {
		return web.Fail(err)
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Auditorias/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"checklists": deHoy,
		"registros":  historial,
		"filtros":    filtros,
		"hoy":        date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	registro, fail := Registrar(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("%s registrado · %s%%", registro.Nombre, registro.Puntaje.Round(0)))

	return web.Back()
}
