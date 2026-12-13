// Package cadena pone lado a lado a las sucursales de la empresa en un periodo: ventas, food cost,
// mermas, caja, metas, encuestas, compras, checklists y asistencia, con el total de la cadena, el
// puesto de cada una y lo que se sale de lo esperado. Cada cifra sale de la función de su módulo.
//
// Quien tiene una sucursal fija solo ve la suya (como en el resto de pantallas de la empresa).
package cadena

import (
	"cmp"
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/auditorias"
	"app/handlers/cierrescaja"
	"app/handlers/compras"
	"app/handlers/encuestas"
	"app/handlers/foodcost"
	"app/handlers/mermas"
	"app/handlers/metas"
	"app/handlers/ordenescompra"
	"app/handlers/reportes"
	"app/handlers/sucursalactiva"
	"app/handlers/traslados"
	"app/handlers/turnos"
	"app/models"
)

// Periodos que se pueden elegir; el rango pide desde y hasta.
const (
	PeriodoHoy         = "hoy"
	PeriodoAyer        = "ayer"
	PeriodoSemana      = "semana"
	PeriodoMes         = "mes"
	PeriodoMesAnterior = "mes_anterior"
	PeriodoRango       = "rango"
)

var Periodos = []string{PeriodoHoy, PeriodoAyer, PeriodoSemana, PeriodoMes, PeriodoMesAnterior, PeriodoRango}

// Un rango cubre como mucho un año, como los reportes.
const maxDias = 366

// Alertas de una sucursal: food cost de la carta sobre su objetivo, faltantes de caja, puntaje de
// encuestas bajo, checklists mal cumplidos y una meta que no se va a alcanzar.
const (
	AlertaFoodCost  = "food_cost"
	AlertaFaltante  = "faltante"
	AlertaEncuesta  = "encuesta"
	AlertaChecklist = "checklist"
	AlertaMeta      = "meta"
)

var (
	// PuntajeMinimo es el promedio de encuestas (de 5) por debajo del cual se avisa.
	PuntajeMinimo = numeric.FromInt(4)
	// ChecklistMinimo es el % de cumplimiento promedio de checklists por debajo del cual se avisa.
	ChecklistMinimo = numeric.FromInt(80)
	// MetaMinima es el % de la meta del mes que se proyecta alcanzar por debajo del cual se avisa.
	MetaMinima = numeric.FromInt(90)

	cien = numeric.FromInt(100)
)

type Filtros struct {
	Periodo  string `json:"periodo"`
	Desde    string `json:"desde"`
	Hasta    string `json:"hasta"`
	Comparar bool   `json:"comparar"`
}

// Cifras son lo que hizo una sucursal en el periodo.
type Cifras struct {
	reportes.Ventas
	Mermas      numeric.Decimal  `json:"mermas"`
	TurnosCaja  int              `json:"turnos_caja"`
	Faltantes   numeric.Decimal  `json:"faltantes"`
	Sobrantes   numeric.Decimal  `json:"sobrantes"`
	Encuestas   int              `json:"encuestas"`
	Puntaje     *numeric.Decimal `json:"puntaje"`
	Satisfechos *numeric.Decimal `json:"satisfechos"`
	Compras     numeric.Decimal  `json:"compras"`
	Checklists  int              `json:"checklists"`
	// ChecklistPuntaje es el % de cumplimiento promedio de los checklists llenados.
	ChecklistPuntaje *numeric.Decimal `json:"checklist_puntaje"`
	Turnos           int              `json:"turnos"`
	Faltas           int              `json:"faltas"`
	Tardanzas        int              `json:"tardanzas"`

	pendientes int
}

// Estado es cómo está la sucursal hoy, sin importar el periodo; la meta es la del mes en que termina
// el periodo. El food cost es el teórico de su carta (sus recetas al costo de hoy).
type Estado struct {
	FoodCost             *numeric.Decimal `json:"food_cost"`
	FoodCostObjetivo     *numeric.Decimal `json:"food_cost_objetivo"`
	PlatosSinReceta      int              `json:"platos_sin_receta"`
	Meta                 *numeric.Decimal `json:"meta"`
	VendidoMes           numeric.Decimal  `json:"vendido_mes"`
	MetaCumplimiento     *numeric.Decimal `json:"meta_cumplimiento"`
	MetaProyeccion       *numeric.Decimal `json:"meta_proyeccion"`
	TrasladosEnviados    int              `json:"traslados_enviados"`
	TrasladosPorRecibir  int              `json:"traslados_por_recibir"`
	OrdenesPorRecibir    int              `json:"ordenes_por_recibir"`
	ChecklistsPendientes int              `json:"checklists_pendientes"`
}

// Fila es una sucursal (o la cadena entera) con su puesto por ventas; Anterior son sus cifras del
// periodo anterior equivalente, si se pidió comparar.
type Fila struct {
	SucursalID int64  `json:"sucursal_id"`
	Sucursal   string `json:"sucursal"`
	Puesto     int    `json:"puesto"`
	Cifras
	Estado
	Anterior *Cifras  `json:"anterior"`
	Alertas  []string `json:"alertas"`
}

type Panel struct {
	Filtros    Filtros           `json:"filtros"`
	Anterior   *reportes.Periodo `json:"anterior"`
	Mes        string            `json:"mes"`
	Hoy        string            `json:"hoy"`
	Sucursales []Fila            `json:"sucursales"`
	Cadena     Fila              `json:"cadena"`
}

// Leer toma el periodo de la consulta (por defecto, este mes) y lo convierte en fechas.
func Leer(r *web.Request, hoy date.Date) (Filtros, *web.Response) {
	f := Filtros{Periodo: PeriodoMes}
	if err := r.QueryInto(&f); err != nil {
		return f, web.Fail(err)
	}
	if !slices.Contains(Periodos, f.Periodo) {
		f.Periodo = PeriodoMes
	}

	desde, hasta, fail := fechas(f, hoy)
	if fail != nil {
		return f, fail
	}
	f.Desde, f.Hasta = desde.String(), hasta.String()

	return f, nil
}

func fechas(f Filtros, hoy date.Date) (date.Date, date.Date, *web.Response) {
	inicioMes := date.Date{Year: hoy.Year, Month: hoy.Month, Day: 1}
	switch f.Periodo {
	case PeriodoHoy:
		return hoy, hoy, nil
	case PeriodoAyer:
		return hoy.AddDays(-1), hoy.AddDays(-1), nil
	case PeriodoSemana:
		return models.Lunes(hoy), hoy, nil
	case PeriodoMesAnterior:
		return inicioMes.AddMonths(-1), inicioMes.AddDays(-1), nil
	case PeriodoRango:
		return rango(f)
	default:
		return inicioMes, hoy, nil
	}
}

func rango(f Filtros) (date.Date, date.Date, *web.Response) {
	desde, err := date.Parse(f.Desde)
	if err != nil {
		return desde, desde, web.Invalid("desde", "Elige desde qué día.")
	}
	hasta, err := date.Parse(f.Hasta)
	if err != nil {
		return desde, hasta, web.Invalid("hasta", "Elige hasta qué día.")
	}
	if hasta.Before(desde) {
		return desde, hasta, web.Invalid("hasta", "El fin no puede ser antes del inicio.")
	}
	if desde.DaysUntil(hasta) >= maxDias {
		return desde, hasta, web.Invalid("hasta", "Elige un periodo de hasta un año.")
	}

	return desde, hasta, nil
}

// Anterior es el periodo con el que se compara: el mismo tramo del mes o de la semana anterior, el
// mes completo anterior, o los mismos días justo antes.
func (f Filtros) Anterior() reportes.Periodo {
	desde, _ := date.Parse(f.Desde)
	hasta, _ := date.Parse(f.Hasta)
	switch f.Periodo {
	case PeriodoMes:
		desde, hasta = desde.AddMonths(-1), hasta.AddMonths(-1)
	case PeriodoMesAnterior:
		desde, hasta = desde.AddMonths(-1), desde.AddDays(-1)
	case PeriodoSemana:
		desde, hasta = desde.AddDays(-7), hasta.AddDays(-7)
	default:
		dias := desde.DaysUntil(hasta) + 1
		desde, hasta = desde.AddDays(-dias), desde.AddDays(-1)
	}

	return reportes.Periodo{Desde: desde.String(), Hasta: hasta.String()}
}

func (f Filtros) periodo() reportes.Periodo {
	return reportes.Periodo{Desde: f.Desde, Hasta: f.Hasta}
}

// Consolidar arma el panel de esas sucursales con los filtros, a la hora ahora (en Lima).
func Consolidar(ctx context.Context, sucursales []models.Sucursal, f Filtros, ahora time.Time) (Panel, error) {
	ids := make([]int64, len(sucursales))
	for i, s := range sucursales {
		ids[i] = s.ID
	}
	hasta, _ := date.Parse(f.Hasta)
	inicioMes := time.Date(hasta.Year, hasta.Month, 1, 0, 0, 0, 0, models.Lima)
	panel := Panel{Filtros: f, Mes: inicioMes.Format("2006-01"), Hoy: date.Of(ahora).String()}

	var (
		actuales, previas map[int64]Cifras
		estados           map[int64]Estado
	)
	tareas := []func(context.Context) error{
		func(ctx context.Context) (err error) {
			actuales, err = cifras(ctx, ids, f.periodo(), ahora)
			return err
		},
		func(ctx context.Context) (err error) {
			estados, err = estado(ctx, sucursales, inicioMes, ahora)
			return err
		},
	}
	if f.Comparar {
		anterior := f.Anterior()
		panel.Anterior = &anterior
		tareas = append(tareas, func(ctx context.Context) (err error) {
			previas, err = cifras(ctx, ids, anterior, ahora)
			return err
		})
	}
	if err := task.Run(ctx, tareas...); err != nil {
		return panel, err
	}

	panel.Sucursales = make([]Fila, len(sucursales))
	for i, s := range sucursales {
		fila := Fila{SucursalID: s.ID, Sucursal: s.Nombre, Cifras: actuales[s.ID], Estado: estados[s.ID]}
		fila.ChecklistsPendientes = fila.pendientes
		if f.Comparar {
			fila.Anterior = new(previas[s.ID])
		}
		fila.Alertas = alertas(fila)
		panel.Sucursales[i] = fila
	}
	slices.SortStableFunc(panel.Sucursales, func(a, b Fila) int {
		return cmp.Or(b.Vendido.Cmp(a.Vendido), cmp.Compare(a.Sucursal, b.Sucursal))
	})
	for i := range panel.Sucursales {
		panel.Sucursales[i].Puesto = i + 1
	}
	panel.Cadena = total(panel.Sucursales, inicioMes, ahora, f.Comparar)

	return panel, nil
}

// cifras junta lo que hizo cada sucursal en el periodo, con una pasada por módulo para todas.
func cifras(ctx context.Context, ids []int64, p reportes.Periodo, ahora time.Time) (map[int64]Cifras, error) {
	var (
		ventas     map[int64]reportes.Ventas
		perdido    mermas.Reporte
		cajas      map[int64]cierrescaja.Totales
		opiniones  map[int64]encuestas.Resumen
		comprado   map[int64]numeric.Decimal
		controles  map[int64]auditorias.Cumplimiento
		asistencia map[int64]turnos.Cumplimiento
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			ventas, err = reportes.PorSucursal(ctx, ids, p)
			return err
		},
		func(ctx context.Context) (err error) {
			perdido, err = mermas.Reportar(ctx, ids, mermas.Filtros{Desde: p.Desde, Hasta: p.Hasta})
			return err
		},
		func(ctx context.Context) (err error) {
			cajas, err = cierrescaja.PorSucursal(ctx, ids, p.Desde, p.Hasta)
			return err
		},
		func(ctx context.Context) (err error) {
			opiniones, err = encuestas.PorSucursal(ctx, ids, p)
			return err
		},
		func(ctx context.Context) (err error) {
			comprado, err = compras.Totales(ctx, ids, p.Desde, p.Hasta)
			return err
		},
		func(ctx context.Context) (err error) {
			controles, err = auditorias.PorSucursal(ctx, ids, p.Desde, p.Hasta, date.Of(ahora))
			return err
		},
		func(ctx context.Context) (err error) {
			asistencia, err = turnos.PorSucursal(ctx, ids, p.Desde, p.Hasta, ahora)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	merma := map[int64]numeric.Decimal{}
	for _, m := range perdido.PorSucursal {
		merma[m.SucursalID] = m.Costo
	}
	todas := make(map[int64]Cifras, len(ids))
	for _, id := range ids {
		caja, opinion, control, marcas := cajas[id], opiniones[id], controles[id], asistencia[id]
		c := Cifras{
			Ventas: ventas[id], Mermas: merma[id], Compras: comprado[id],
			TurnosCaja: caja.Turnos, Faltantes: caja.Faltantes, Sobrantes: caja.Sobrantes,
			Encuestas: opinion.Respuestas, Puntaje: opinion.Promedio, Satisfechos: opinion.Satisfechos,
			Checklists: control.Registros, ChecklistPuntaje: control.Promedio, pendientes: control.Pendientes,
			Turnos: marcas.Turnos, Faltas: marcas.Faltas, Tardanzas: marcas.Tardanzas,
		}
		c.redondear()
		todas[id] = c
	}

	return todas, nil
}

// redondear deja los montos a 2 decimales, también los que quedaron en cero.
func (c *Cifras) redondear() {
	for _, d := range []*numeric.Decimal{&c.Vendido, &c.Promedio, &c.EnMesa, &c.Descuentos, &c.Promociones,
		&c.Cupones, &c.Mermas, &c.Faltantes, &c.Sobrantes, &c.Compras} {
		*d = d.Round(2)
	}
}

// estado junta cómo está cada sucursal hoy y cómo va su meta del mes que empieza en inicioMes.
func estado(ctx context.Context, sucursales []models.Sucursal, inicioMes, ahora time.Time) (map[int64]Estado, error) {
	ids := make([]int64, len(sucursales))
	for i, s := range sucursales {
		ids[i] = s.ID
	}
	mes := reportes.Periodo{Desde: inicioMes.Format(time.DateOnly), Hasta: inicioMes.AddDate(0, 1, -1).Format(time.DateOnly)}

	var (
		costos     map[int64]foodcost.Resumen
		metasMes   map[int64]models.MetaVenta
		delMes     map[int64]reportes.Ventas
		enCamino   map[int64]traslados.Pendientes
		porRecibir map[int64]int
	)
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			costos, err = foodcost.Resumenes(ctx, sucursales)
			return err
		},
		func(ctx context.Context) (err error) {
			metasMes, err = metas.DelMes(ctx, ids, inicioMes)
			return err
		},
		func(ctx context.Context) (err error) {
			delMes, err = reportes.PorSucursal(ctx, ids, mes)
			return err
		},
		func(ctx context.Context) (err error) {
			enCamino, err = traslados.PendientesDe(ctx, ids)
			return err
		},
		func(ctx context.Context) (err error) {
			porRecibir, err = ordenescompra.PorRecibir(ctx, ids)
			return err
		},
	)
	if err != nil {
		return nil, err
	}

	estados := make(map[int64]Estado, len(sucursales))
	for _, s := range sucursales {
		costo := costos[s.ID]
		e := Estado{
			FoodCost: costo.FoodCost, FoodCostObjetivo: new(s.FoodCostObjetivo), PlatosSinReceta: costo.SinReceta,
			TrasladosEnviados: enCamino[s.ID].Enviados, TrasladosPorRecibir: enCamino[s.ID].PorRecibir,
			OrdenesPorRecibir: porRecibir[s.ID],
		}
		var meta *models.MetaVenta
		if m, ok := metasMes[s.ID]; ok {
			meta = &m
		}
		avanzar(&e, meta, delMes[s.ID], inicioMes, ahora)
		estados[s.ID] = e
	}

	return estados, nil
}

// avanzar pone en el estado cómo va la meta del mes con lo vendido en él, con metas.Calcular.
func avanzar(e *Estado, meta *models.MetaVenta, vendido reportes.Ventas, inicioMes, ahora time.Time) {
	rep := reportes.Reporte{Vendido: vendido.Vendido, Pedidos: vendido.Pedidos, Promedio: vendido.Promedio}
	avance := metas.Calcular(meta, rep, inicioMes, ahora)
	e.VendidoMes = avance.Vendido
	e.MetaCumplimiento = avance.Cumplimiento
	e.MetaProyeccion = avance.ProyeccionCumplimiento
	if meta != nil {
		e.Meta = new(meta.Monto)
	}
}

func alertas(f Fila) []string {
	lista := []string{}
	if f.FoodCost != nil && f.FoodCostObjetivo != nil && f.FoodCost.Cmp(*f.FoodCostObjetivo) > 0 {
		lista = append(lista, AlertaFoodCost)
	}
	if f.Faltantes.Sign() > 0 {
		lista = append(lista, AlertaFaltante)
	}
	if f.Puntaje != nil && f.Puntaje.Cmp(PuntajeMinimo) < 0 {
		lista = append(lista, AlertaEncuesta)
	}
	if f.ChecklistPuntaje != nil && f.ChecklistPuntaje.Cmp(ChecklistMinimo) < 0 {
		lista = append(lista, AlertaChecklist)
	}
	if f.MetaProyeccion != nil && f.MetaProyeccion.Cmp(MetaMinima) < 0 {
		lista = append(lista, AlertaMeta)
	}

	return lista
}

// total suma las sucursales en la fila de la cadena. Los promedios se ponderan (el ticket con las
// cuentas, el puntaje con las respuestas, los checklists con los llenados); el food cost no se suma
// porque cada carta tiene su IGV y su objetivo. La meta de la cadena es la suma de las metas frente a
// lo vendido por las sucursales que tienen una.
func total(filas []Fila, inicioMes, ahora time.Time, comparar bool) Fila {
	cadena := Fila{Sucursal: "Cadena", Alertas: []string{}}
	actuales := make([]Cifras, len(filas))
	previas := make([]Cifras, len(filas))
	var (
		meta       numeric.Decimal
		conMeta    reportes.Ventas
		vendidoMes numeric.Decimal
	)
	for i, f := range filas {
		actuales[i] = f.Cifras
		if f.Anterior != nil {
			previas[i] = *f.Anterior
		}
		vendidoMes = vendidoMes.Add(f.VendidoMes)
		if f.Meta != nil {
			meta = meta.Add(*f.Meta)
			conMeta.Vendido = conMeta.Vendido.Add(f.VendidoMes)
		}
		cadena.PlatosSinReceta += f.PlatosSinReceta
		cadena.TrasladosEnviados += f.TrasladosEnviados
		cadena.TrasladosPorRecibir += f.TrasladosPorRecibir
		cadena.OrdenesPorRecibir += f.OrdenesPorRecibir
		cadena.ChecklistsPendientes += f.ChecklistsPendientes
	}

	cadena.Cifras = sumar(actuales)
	if comparar {
		cadena.Anterior = new(sumar(previas))
	}
	if meta.Sign() > 0 {
		avanzar(&cadena.Estado, &models.MetaVenta{Monto: meta}, conMeta, inicioMes, ahora)
	}
	cadena.VendidoMes = vendidoMes.Round(2)

	return cadena
}

// sumar junta las cifras de varias sucursales, ponderando los promedios.
func sumar(lista []Cifras) Cifras {
	var (
		suma                       Cifras
		puntos, contentos, puntaje numeric.Decimal
	)
	for _, c := range lista {
		suma.Vendido = suma.Vendido.Add(c.Vendido)
		suma.Pedidos += c.Pedidos
		suma.EnMesa = suma.EnMesa.Add(c.EnMesa)
		suma.Comensales += c.Comensales
		suma.Descuentos = suma.Descuentos.Add(c.Descuentos)
		suma.Promociones = suma.Promociones.Add(c.Promociones)
		suma.Cupones = suma.Cupones.Add(c.Cupones)
		for canal, monto := range c.Canales {
			if suma.Canales == nil {
				suma.Canales = map[string]numeric.Decimal{}
			}
			suma.Canales[canal] = suma.Canales[canal].Add(monto)
		}
		suma.Mermas = suma.Mermas.Add(c.Mermas)
		suma.TurnosCaja += c.TurnosCaja
		suma.Faltantes = suma.Faltantes.Add(c.Faltantes)
		suma.Sobrantes = suma.Sobrantes.Add(c.Sobrantes)
		suma.Compras = suma.Compras.Add(c.Compras)
		suma.Turnos += c.Turnos
		suma.Faltas += c.Faltas
		suma.Tardanzas += c.Tardanzas

		suma.Encuestas += c.Encuestas
		n := numeric.FromInt(int64(c.Encuestas))
		if c.Puntaje != nil {
			puntos = puntos.Add(c.Puntaje.Mul(n))
		}
		if c.Satisfechos != nil {
			contentos = contentos.Add(c.Satisfechos.Mul(n))
		}
		suma.Checklists += c.Checklists
		if c.ChecklistPuntaje != nil {
			puntaje = puntaje.Add(c.ChecklistPuntaje.Mul(numeric.FromInt(int64(c.Checklists))))
		}
	}

	suma.redondear()
	suma.Promedio = dividir(suma.Vendido, suma.Pedidos)
	if suma.Comensales > 0 {
		suma.PorPersona = new(dividir(suma.EnMesa, suma.Comensales))
	}
	if suma.Encuestas > 0 {
		suma.Puntaje = new(dividir(puntos, suma.Encuestas))
		suma.Satisfechos = new(dividir(contentos, suma.Encuestas))
	}
	if suma.Checklists > 0 {
		suma.ChecklistPuntaje = new(dividir(puntaje, suma.Checklists))
	}

	return suma
}

func dividir(d numeric.Decimal, n int) numeric.Decimal {
	if n == 0 {
		return numeric.Decimal{}.Round(2)
	}

	return d.Div(numeric.FromInt(int64(n)), 2)
}

// Armar autoriza, lee el periodo y consolida las sucursales que el usuario puede ver; lo comparten la
// web y la API.
func Armar(r *web.Request) (Panel, *web.Response) {
	if err := auth.Authorize(r, models.Can("cadena.list")); err != nil {
		return Panel{}, web.Fail(err)
	}
	ahora := metas.Hoy(r)
	filtros, fail := Leer(r, date.Of(ahora))
	if fail != nil {
		return Panel{}, fail
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return Panel{}, web.Fail(err)
	}

	panel, err := Consolidar(r, sucursales, filtros, ahora)
	if err != nil {
		return panel, web.Fail(err)
	}

	return panel, nil
}

func Index(r *web.Request) *web.Response {
	panel, fail := Armar(r)
	if fail != nil {
		return fail
	}

	return inertia.Render("Cadena/Index", inertia.Props{"panel": panel, "periodos": Periodos})
}
