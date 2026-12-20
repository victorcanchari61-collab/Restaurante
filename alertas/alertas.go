// Package alertas junta lo que necesita atención en las sucursales del usuario: stock bajo,
// lotes vencidos, cajas sin cerrar, deudas vencidas, comprobantes y guías sin enviar, etc. Cada
// alerta solo cuenta (consultas baratas sobre columnas indexadas) porque se calcula en cada
// página, y solo aparece si el usuario puede entrar a la pantalla que la resuelve.
package alertas

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/task"
	"go.laravel.com/web"

	"app/handlers/sucursalactiva"
	"app/models"
)

const (
	Critica     = "critica"
	Advertencia = "advertencia"
	Info        = "info"
)

const (
	StockBajo              = "stock_bajo"
	LotesVencidos          = "lotes_vencidos"
	LotesPorVencer         = "lotes_por_vencer"
	CajaSinCerrar          = "caja_sin_cerrar"
	PorCobrarVencidas      = "por_cobrar_vencidas"
	PorPagarVencidas       = "por_pagar_vencidas"
	PorPagarPorVencer      = "por_pagar_por_vencer"
	Requerimientos         = "requerimientos"
	TomaEnCurso            = "toma_en_curso"
	ComprobantesPendientes = "comprobantes_pendientes"
	ComprobantesRechazados = "comprobantes_rechazados"
	Certificado            = "certificado"
	MantenimientoVencido   = "mantenimiento_vencido"
	MantenimientoPorVencer = "mantenimiento_por_vencer"
	PedidosQR              = "pedidos_qr"
	GuiasPendientes        = "guias_pendientes"
	GuiasRechazadas        = "guias_rechazadas"
	EncuestasBajas         = "encuestas_bajas"
)

const (
	// Días antes de su vencimiento en que una compra al crédito empieza a avisar.
	DiasPorPagar = 3
	// Días antes de su vencimiento en que el certificado digital empieza a avisar.
	DiasCertificado = 30
	// Un rechazo de SUNAT no se "resuelve" en el sistema (se emite otro comprobante): avisa solo unos días.
	DiasRechazados = 7
	// Una mala calificación no se "resuelve": avisa unos días para que alguien la lea.
	DiasEncuestasBajas = 3
)

// Alerta es algo que espera al usuario en una sucursal (o en toda la empresa, sin sucursal).
type Alerta struct {
	Tipo       string  `json:"tipo"`
	Severidad  string  `json:"severidad"`
	Titulo     string  `json:"titulo"`
	Detalle    string  `json:"detalle"`
	Cantidad   int     `json:"cantidad"`
	Link       string  `json:"link"`
	SucursalID *int64  `json:"sucursal_id"`
	Sucursal   *string `json:"sucursal"`
}

// Para calcula las alertas que el usuario con esos permisos ve en esas sucursales: las críticas
// primero.
func Para(ctx context.Context, permisos []string, sucursales []models.Sucursal) ([]Alerta, error) {
	c := nuevaConsulta(sucursales)
	puede := func(p string) bool { return slices.Contains(permisos, p) }

	var reglas []func(context.Context) ([]Alerta, error)
	if puede("stock.list") {
		reglas = append(reglas, c.stockBajo, c.lotes)
	}
	if puede("caja.list") {
		reglas = append(reglas, c.cajasSinCerrar)
	}
	if puede("porcobrar.list") {
		reglas = append(reglas, c.porCobrar)
	}
	if puede("porpagar.list") {
		reglas = append(reglas, c.porPagar)
	}
	if estados := pasosQueResuelve(permisos); len(estados) > 0 {
		reglas = append(reglas, func(ctx context.Context) ([]Alerta, error) { return c.requerimientos(ctx, estados) })
	}
	if puede("toma.list") {
		reglas = append(reglas, c.tomas)
	}
	if puede("comprobante.list") {
		reglas = append(reglas, c.comprobantes)
	}
	if puede("guia.list") {
		reglas = append(reglas, c.guias)
	}
	if puede("facturacion.config") {
		reglas = append(reglas, c.certificado)
	}
	if puede("mantenimiento.list") {
		reglas = append(reglas, c.mantenimiento)
	}
	if puede("pedido.create") {
		reglas = append(reglas, c.pedidosQR)
	}
	if puede("encuesta.list") {
		reglas = append(reglas, c.encuestasBajas)
	}

	resultados := make([][]Alerta, len(reglas))
	tareas := make([]func(context.Context) error, len(reglas))
	for i, regla := range reglas {
		tareas[i] = func(ctx context.Context) (err error) {
			resultados[i], err = regla(ctx)
			return err
		}
	}
	if err := task.Run(ctx, tareas...); err != nil {
		return nil, err
	}

	lista := slices.Concat(resultados...)
	slices.SortStableFunc(lista, func(a, b Alerta) int {
		return cmp.Or(
			cmp.Compare(orden[a.Severidad], orden[b.Severidad]),
			cmp.Compare(deref(a.Sucursal), deref(b.Sucursal)),
		)
	})
	if lista == nil {
		lista = []Alerta{}
	}

	return lista, nil
}

// DelUsuario calcula las alertas de quien hace la petición; la usa la API.
func DelUsuario(r *web.Request) ([]Alerta, *web.Response) {
	permisos, err := models.CurrentUser(r).PermissionNames(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	sucursales, err := sucursalactiva.Disponibles(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	lista, err := Para(r, permisos, sucursales)
	if err != nil {
		return nil, web.Fail(err)
	}

	return lista, nil
}

// Avisos son los números rojos del menú: lo que espera en cada vista, sumado de sus alertas.
func Avisos(lista []Alerta) map[string]int {
	avisos := map[string]int{}
	for _, a := range lista {
		if vista, ok := vistaDelMenu[a.Tipo]; ok {
			avisos[vista] += a.Cantidad
		}
	}

	return avisos
}

var vistaDelMenu = map[string]string{
	Requerimientos: "/requerimientos",
	LotesVencidos:  "/lotes",
	LotesPorVencer: "/lotes",

	MantenimientoVencido:   "/mantenimiento",
	MantenimientoPorVencer: "/mantenimiento",

	PedidosQR: "/pos",

	EncuestasBajas: "/encuestas",

	GuiasPendientes: "/guias",
	GuiasRechazadas: "/guias",
}

var orden = map[string]int{Critica: 0, Advertencia: 1, Info: 2}

// pasosQueResuelve son los estados de requerimiento que esperan a quien tiene esos permisos.
func pasosQueResuelve(permisos []string) []string {
	var estados []string
	for _, paso := range []struct{ permiso, estado string }{
		{"requerimiento.revisar", models.RequerimientoPendiente},
		{"requerimiento.aprobar", models.RequerimientoPorAprobar},
		{"requerimiento.atender", models.RequerimientoAprobado},
	} {
		if slices.Contains(permisos, paso.permiso) {
			estados = append(estados, paso.estado)
		}
	}

	return estados
}

// consulta guarda lo que comparten las reglas: las sucursales y "ahora" en Lima.
type consulta struct {
	ids     []int64
	nombres map[int64]string
	ahora   time.Time
	hoy     string
}

func nuevaConsulta(sucursales []models.Sucursal) consulta {
	c := consulta{nombres: map[int64]string{}, ahora: models.Ahora()}
	for _, s := range sucursales {
		c.ids = append(c.ids, s.ID)
		c.nombres[s.ID] = s.Nombre
	}
	c.hoy = c.ahora.Format(dia)

	return c
}

const dia = "2006-01-02"

func (c consulta) enDias(n int) string {
	return c.ahora.AddDate(0, 0, n).Format(dia)
}

func (c consulta) inicioDeHoy() time.Time {
	return time.Date(c.ahora.Year(), c.ahora.Month(), c.ahora.Day(), 0, 0, 0, 0, models.Lima)
}

type conteo struct {
	SucursalID int64
	Cantidad   int
}

// porSucursal cuenta las filas de la consulta en cada sucursal del usuario.
func (c consulta) porSucursal(ctx context.Context, q *db.Query, columna string) ([]conteo, error) {
	if len(c.ids) == 0 {
		return nil, nil
	}

	return q.WhereIn(columna, c.ids).
		Select(columna + " as sucursal_id").SelectRaw("count(*) as cantidad").
		GroupBy(columna).
		Get[conteo](ctx)
}

// alertas arma una alerta por sucursal con algo que contar. El link lleva %d si es de la
// sucursal; detalle recibe la cantidad.
func (c consulta) alertas(conteos []conteo, base Alerta, link string, detalle func(n int) string) []Alerta {
	lista := make([]Alerta, 0, len(conteos))
	for _, n := range conteos {
		if n.Cantidad == 0 {
			continue
		}
		a := base
		a.Cantidad = n.Cantidad
		a.Detalle = detalle(n.Cantidad)
		a.Link = link
		if strings.Contains(link, "%d") {
			a.Link = fmt.Sprintf(link, n.SucursalID)
		}
		a.SucursalID = &n.SucursalID
		if nombre, ok := c.nombres[n.SucursalID]; ok {
			a.Sucursal = &nombre
		}
		lista = append(lista, a)
	}

	return lista
}

// stockBajo: insumos activos con mínimo, asignados a la sucursal, cuyo saldo en ella llegó a él (o no
// tienen stock).
func (c consulta) stockBajo(ctx context.Context) ([]Alerta, error) {
	q := db.Table("sucursales as s").
		JoinOn("insumo_sucursal as a", func(q *db.Query) *db.Query {
			return q.WhereColumn("a.sucursal_id", "=", "s.id")
		}).
		JoinOn("insumos as i", func(q *db.Query) *db.Query {
			return q.WhereColumn("i.id", "=", "a.insumo_id").WhereEq("i.activo", true).WhereGt("i.stock_minimo", 0)
		}).
		LeftJoinOn("insumo_stocks as st", func(q *db.Query) *db.Query {
			return q.WhereColumn("st.insumo_id", "=", "i.id").WhereColumn("st.sucursal_id", "=", "s.id")
		}).
		WhereRaw("coalesce(st.cantidad, 0) <= i.stock_minimo")
	conteos, err := c.porSucursal(ctx, q, "s.id")

	return c.alertas(conteos,
		Alerta{Tipo: StockBajo, Severidad: Advertencia, Titulo: "Stock bajo el mínimo"},
		"/sucursales/%d/stock",
		func(n int) string { return plural(n, "insumo llegó", "insumos llegaron") + " a su stock mínimo" },
	), err
}

func (c consulta) lotes(ctx context.Context) ([]Alerta, error) {
	conLote := func() *db.Query {
		return db.Table("insumo_lotes").WhereGt("cantidad", 0).WhereNotNull("vence_en")
	}
	var vencidos, porVencer []conteo
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			vencidos, err = c.porSucursal(ctx, conLote().WhereLt("vence_en", c.hoy), "sucursal_id")
			return err
		},
		func(ctx context.Context) (err error) {
			q := conLote().WhereGe("vence_en", c.hoy).WhereLe("vence_en", c.enDias(models.DiasPorVencer))
			porVencer, err = c.porSucursal(ctx, q, "sucursal_id")
			return err
		},
	)

	return append(
		c.alertas(vencidos, Alerta{Tipo: LotesVencidos, Severidad: Critica, Titulo: "Lotes vencidos"},
			"/sucursales/%d/lotes",
			func(n int) string { return plural(n, "lote vencido", "lotes vencidos") + " con stock" }),
		c.alertas(porVencer, Alerta{Tipo: LotesPorVencer, Severidad: Advertencia, Titulo: "Lotes por vencer"},
			"/sucursales/%d/lotes",
			func(n int) string {
				return fmt.Sprintf("%s en %d días o menos", plural(n, "lote vence", "lotes vencen"), models.DiasPorVencer)
			})...,
	), err
}

// cajasSinCerrar: la caja se cierra cada día; una abierta desde ayer descuadra el arqueo.
func (c consulta) cajasSinCerrar(ctx context.Context) ([]Alerta, error) {
	q := db.Table("cajas").WhereEq("estado", models.CajaAbierta).WhereLt("created_at", c.inicioDeHoy())
	conteos, err := c.porSucursal(ctx, q, "sucursal_id")

	return c.alertas(conteos,
		Alerta{Tipo: CajaSinCerrar, Severidad: Critica, Titulo: "Caja sin cerrar"},
		"/sucursales/%d/caja",
		func(int) string { return "Sigue abierta desde un día anterior" },
	), err
}

func (c consulta) porCobrar(ctx context.Context) ([]Alerta, error) {
	q := db.Table("cuentas_por_cobrar").WhereEq("estado", models.PorCobrarPendiente).WhereLt("vence_en", c.hoy)
	conteos, err := c.porSucursal(ctx, q, "sucursal_id")

	return c.alertas(conteos,
		Alerta{Tipo: PorCobrarVencidas, Severidad: Advertencia, Titulo: "Cuentas por cobrar vencidas"},
		"/cuentas-por-cobrar",
		func(n int) string { return plural(n, "cuenta pasó", "cuentas pasaron") + " su fecha de pago" },
	), err
}

func (c consulta) porPagar(ctx context.Context) ([]Alerta, error) {
	deudas := func() *db.Query {
		return db.Table("compras").WhereEq("estado", models.CompraRegistrada).WhereRaw(models.CompraDebeSQL).
			WhereNotNull("vence_en")
	}
	var vencidas, porVencer []conteo
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			vencidas, err = c.porSucursal(ctx, deudas().WhereLt("vence_en", c.hoy), "sucursal_id")
			return err
		},
		func(ctx context.Context) (err error) {
			q := deudas().WhereGe("vence_en", c.hoy).WhereLe("vence_en", c.enDias(DiasPorPagar))
			porVencer, err = c.porSucursal(ctx, q, "sucursal_id")
			return err
		},
	)

	return append(
		c.alertas(vencidas, Alerta{Tipo: PorPagarVencidas, Severidad: Critica, Titulo: "Cuentas por pagar vencidas"},
			"/cuentas-por-pagar",
			func(n int) string { return plural(n, "compra al crédito vencida", "compras al crédito vencidas") }),
		c.alertas(porVencer, Alerta{Tipo: PorPagarPorVencer, Severidad: Advertencia, Titulo: "Cuentas por pagar por vencer"},
			"/cuentas-por-pagar",
			func(n int) string {
				return fmt.Sprintf("%s en %d días o menos", plural(n, "compra vence", "compras vencen"), DiasPorPagar)
			})...,
	), err
}

func (c consulta) requerimientos(ctx context.Context, estados []string) ([]Alerta, error) {
	q := db.Table("requerimientos").WhereIn("estado", estados)
	conteos, err := c.porSucursal(ctx, q, "sucursal_id")

	return c.alertas(conteos,
		Alerta{Tipo: Requerimientos, Severidad: Info, Titulo: "Requerimientos por resolver"},
		"/sucursales/%d/requerimientos",
		func(n int) string { return plural(n, "requerimiento espera", "requerimientos esperan") + " tu paso" },
	), err
}

// tomas: una toma en curso congela el conteo; si pasa de un día, el stock ya se movió.
func (c consulta) tomas(ctx context.Context) ([]Alerta, error) {
	q := db.Table("tomas_inventario").WhereEq("estado", models.TomaEnCurso).WhereLt("created_at", c.ahora.Add(-24*time.Hour))
	conteos, err := c.porSucursal(ctx, q, "sucursal_id")

	return c.alertas(conteos,
		Alerta{Tipo: TomaEnCurso, Severidad: Advertencia, Titulo: "Toma de inventario sin cerrar"},
		"/sucursales/%d/tomas-inventario",
		func(n int) string { return plural(n, "toma", "tomas") + " en curso hace más de un día" },
	), err
}

// comprobantes: los que no llegaron a SUNAT (un envío colgado se retoma a los dos minutos) y
// los rechazados recientes.
func (c consulta) comprobantes(ctx context.Context) ([]Alerta, error) {
	var pendientes, rechazados []conteo
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			q := db.Table("comprobantes").WhereRaw("(estado in (?, ?) or (estado = ? and updated_at < ?))",
				models.ComprobantePendiente, models.ComprobanteError, models.ComprobanteEnviando, c.ahora.Add(-2*time.Minute))
			pendientes, err = c.porSucursal(ctx, q, "sucursal_id")
			return err
		},
		func(ctx context.Context) (err error) {
			q := db.Table("comprobantes").WhereEq("estado", models.ComprobanteRechazado).
				WhereGe("emitido_en", c.ahora.AddDate(0, 0, -DiasRechazados))
			rechazados, err = c.porSucursal(ctx, q, "sucursal_id")
			return err
		},
	)

	return append(
		c.alertas(rechazados, Alerta{Tipo: ComprobantesRechazados, Severidad: Critica, Titulo: "Comprobantes rechazados"},
			"/sucursales/%d/comprobantes",
			func(n int) string {
				return fmt.Sprintf("%s por SUNAT en los últimos %d días", plural(n, "rechazado", "rechazados"), DiasRechazados)
			}),
		c.alertas(pendientes, Alerta{Tipo: ComprobantesPendientes, Severidad: Advertencia, Titulo: "Comprobantes sin enviar a SUNAT"},
			"/sucursales/%d/comprobantes",
			func(n int) string { return plural(n, "pendiente", "pendientes") + " o con error de envío" })...,
	), err
}

// guias: las emitidas que SUNAT aún no acepta (por enviar, con error o esperando la respuesta del
// ticket) y las rechazadas recientes, que hay que corregir con otra guía.
func (c consulta) guias(ctx context.Context) ([]Alerta, error) {
	var pendientes, rechazadas []conteo
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			q := db.Table("guias").WhereRaw("(estado in (?, ?, ?) or (estado = ? and updated_at < ?))",
				models.GuiaPendiente, models.GuiaError, models.GuiaEnviada, models.GuiaEnviando, c.ahora.Add(-2*time.Minute))
			pendientes, err = c.porSucursal(ctx, q, "sucursal_id")
			return err
		},
		func(ctx context.Context) (err error) {
			q := db.Table("guias").WhereEq("estado", models.GuiaRechazada).
				WhereGe("emitida_en", c.ahora.AddDate(0, 0, -DiasRechazados))
			rechazadas, err = c.porSucursal(ctx, q, "sucursal_id")
			return err
		},
	)

	return append(
		c.alertas(rechazadas, Alerta{Tipo: GuiasRechazadas, Severidad: Critica, Titulo: "Guías de remisión rechazadas"},
			"/sucursales/%d/guias",
			func(n int) string {
				return fmt.Sprintf("%s por SUNAT en los últimos %d días", plural(n, "rechazada", "rechazadas"), DiasRechazados)
			}),
		c.alertas(pendientes, Alerta{Tipo: GuiasPendientes, Severidad: Advertencia, Titulo: "Guías de remisión sin respuesta de SUNAT"},
			"/sucursales/%d/guias",
			func(n int) string {
				return plural(n, "guía emitida espera", "guías emitidas esperan") + " envío o respuesta"
			})...,
	), err
}

func (c consulta) certificado(ctx context.Context) ([]Alerta, error) {
	// Solo la fecha: cargar el emisor entero descifra la clave SOL y el certificado, y si el APP_KEY no es el
	// que los cifró, una alerta tumbaría todas las páginas (la campana va en todas).
	type emisor struct{ CertificadoVence *time.Time }
	filas, err := db.Table("emisores").Select("certificado_vence").OrderBy("id").Limit(1).Get[emisor](ctx)
	if err != nil || len(filas) == 0 || filas[0].CertificadoVence == nil {
		return nil, err
	}

	vence := filas[0].CertificadoVence.In(models.Lima)
	dias := int(math.Ceil(vence.Sub(c.ahora).Hours() / 24))
	a := Alerta{Tipo: Certificado, Cantidad: 1, Link: "/facturacion"}
	switch {
	case dias <= 0:
		a.Severidad, a.Titulo = Critica, "Certificado digital vencido"
		a.Detalle = "Venció el " + vence.Format("02/01/2006") + ": no se pueden firmar comprobantes"
	case dias <= DiasCertificado:
		a.Severidad, a.Titulo = Advertencia, "Certificado digital por vencer"
		a.Detalle = fmt.Sprintf("Vence el %s (en %s)", vence.Format("02/01/2006"), plural(dias, "día", "días"))
	default:
		return nil, nil
	}

	return []Alerta{a}, nil
}

// mantenimiento: planes activos de bienes vigentes cuya fecha pasó o llega en unos días.
func (c consulta) mantenimiento(ctx context.Context) ([]Alerta, error) {
	planes := func() *db.Query {
		return db.Table("mantenimiento_planes as p").Join("activos as a", "a.id", "=", "p.activo_id").
			WhereEq("p.activo", true).WhereNe("a.estado", models.ActivoBaja)
	}
	var vencidos, porVencer []conteo
	err := task.Run(ctx,
		func(ctx context.Context) (err error) {
			vencidos, err = c.porSucursal(ctx, planes().WhereLt("p.proxima_en", c.hoy), "a.sucursal_id")
			return err
		},
		func(ctx context.Context) (err error) {
			q := planes().WhereGe("p.proxima_en", c.hoy).WhereLe("p.proxima_en", c.enDias(models.DiasMantenimiento))
			porVencer, err = c.porSucursal(ctx, q, "a.sucursal_id")
			return err
		},
	)

	return append(
		c.alertas(vencidos, Alerta{Tipo: MantenimientoVencido, Severidad: Critica, Titulo: "Mantenimiento vencido"},
			"/sucursales/%d/mantenimiento",
			func(n int) string { return plural(n, "mantenimiento pasó", "mantenimientos pasaron") + " su fecha" }),
		c.alertas(porVencer, Alerta{Tipo: MantenimientoPorVencer, Severidad: Advertencia, Titulo: "Mantenimiento por vencer"},
			"/sucursales/%d/mantenimiento",
			func(n int) string {
				return fmt.Sprintf("%s en %d días o menos", plural(n, "mantenimiento toca", "mantenimientos tocan"), models.DiasMantenimiento)
			})...,
	), err
}

// pedidosQR: lo que los clientes pidieron desde la carta QR de su mesa y nadie confirmó aún.
func (c consulta) pedidosQR(ctx context.Context) ([]Alerta, error) {
	q := db.Table("pedidos_qr").WhereEq("estado", models.PedidoQrPendiente)
	conteos, err := c.porSucursal(ctx, q, "sucursal_id")

	return c.alertas(conteos,
		Alerta{Tipo: PedidosQR, Severidad: Advertencia, Titulo: "Pedidos QR por confirmar"},
		"/sucursales/%d/pedidos",
		func(n int) string { return plural(n, "pedido espera", "pedidos esperan") + " confirmación del mozo" },
	), err
}

// encuestasBajas: clientes que calificaron mal su visita (PuntajeBajo o menos) en los últimos días.
func (c consulta) encuestasBajas(ctx context.Context) ([]Alerta, error) {
	q := db.Table("encuestas").WhereLe("puntaje", models.PuntajeBajo).
		WhereGe("created_at", c.ahora.AddDate(0, 0, -DiasEncuestasBajas))
	conteos, err := c.porSucursal(ctx, q, "sucursal_id")

	return c.alertas(conteos,
		Alerta{Tipo: EncuestasBajas, Severidad: Advertencia, Titulo: "Clientes insatisfechos"},
		fmt.Sprintf("/sucursales/%%d/encuestas?puntaje=bajas&desde=%s", c.enDias(-DiasEncuestasBajas)),
		func(n int) string {
			return fmt.Sprintf("%s en los últimos %d días", plural(n, "visita mal calificada", "visitas mal calificadas"), DiasEncuestasBajas)
		},
	), err
}

// plural: "1 lote vencido", "3 lotes vencidos".
func plural(n int, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}

	return fmt.Sprintf("%d %s", n, varios)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
