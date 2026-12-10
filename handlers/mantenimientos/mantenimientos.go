// Package mantenimientos registra lo que se le hace a un bien: el preventivo de un plan (que pasa
// su próxima fecha) o una reparación. Su costo puede salir como gasto de mantenimiento, de la caja
// o de una cuenta.
package mantenimientos

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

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
	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/gastos"
	"app/handlers/mantenimientoplanes"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type RegistroForm struct {
	PlanID      *int64          `json:"plan_id"`
	ActivoID    *int64          `json:"activo_id"`
	Fecha       *date.Date      `json:"fecha"`
	Descripcion string          `json:"descripcion"`
	Costo       numeric.Decimal `json:"costo"`
	ProveedorID *int64          `json:"proveedor_id"`
	TipoDoc     *string         `json:"tipo_doc"`
	Numero      *string         `json:"numero"`
	// Cómo queda el bien después; sin estado, no cambia.
	Estado *string `json:"estado"`
	// Con gasto, el costo se paga como un gasto de mantenimiento (en partes si hay pagos).
	Gasto     bool           `json:"gasto"`
	Metodo    string         `json:"metodo"`
	DesdeCaja bool           `json:"desde_caja"`
	CuentaID  *int64         `json:"cuenta_id"`
	Operacion *string        `json:"operacion"`
	Pagos     []bancos.Parte `json:"pagos"`
}

func (f *RegistroForm) Rules() validation.Rules {
	correctivo := f.PlanID == nil
	return validation.For(f,
		rule.Field(&f.PlanID).Label("plan").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ActivoID, rule.When(correctivo, reglas.Requerido)).Label("bien").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Fecha).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Descripcion, rule.When(correctivo, reglas.Requerido), reglas.MaxTexto(255)).Label("descripción"),
		rule.Field(&f.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.ProveedorID, model.Exists[models.Proveedor]().Message("Ese proveedor no existe.")).
			Label("proveedor").Invalid(reglas.NoEsNumero),
		rule.Field(&f.TipoDoc, reglas.Opcion(models.DocsCompra...)).Label("comprobante"),
		rule.Field(&f.Numero, reglas.MaxTexto(30)).Label("número"),
		rule.Field(&f.Estado, reglas.Opcion(models.EstadosActivo...)).Label("estado"),
		rule.Field(&f.Metodo, rule.When(f.Gasto && len(f.Pagos) == 0, reglas.Requerido), reglas.Opcion(models.MetodosPago...)).
			Label("método de pago"),
		rule.Field(&f.CuentaID).Label("cuenta").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Operacion, reglas.MaxTexto(40)).Label("N° de operación"),
	)
}

// Registrar lo comparten la web y la API.
func Registrar(r *web.Request) (models.Mantenimiento, *web.Response) {
	var m models.Mantenimiento
	if err := auth.Authorize(r, models.Can("mantenimiento.registrar")); err != nil {
		return m, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return m, fail
	}

	form, err := r.Validate[RegistroForm]()
	if err != nil {
		return m, web.Fail(err)
	}
	hoy := date.Of(models.Ahora())
	fecha := hoy
	if form.Fecha != nil {
		fecha = *form.Fecha
	}
	if hoy.Before(fecha) {
		return m, web.Invalid("fecha", "La fecha no puede ser futura.")
	}

	plan, bien, fail := queSeMantiene(r, form, sucursal.ID)
	if fail != nil {
		return m, fail
	}
	if fail := catalogo.Proveedores.Revisar(r, sucursal.ID, form.ProveedorID, "proveedor_id"); fail != nil {
		return m, fail
	}

	var partes []bancos.Parte
	if form.Gasto {
		if form.Costo.Sign() <= 0 {
			return m, web.Invalid("costo", "Para registrarlo como gasto, el costo debe ser mayor que 0.")
		}
		partes, fail = bancos.Partes(r, form.Pagos, bancos.Parte{
			Metodo: form.Metodo, DesdeCaja: form.DesdeCaja, CuentaID: form.CuentaID, Operacion: form.Operacion,
		})
		if fail != nil {
			return m, fail
		}
	}

	userID := models.CurrentUser(r).ID
	m = models.Mantenimiento{
		SucursalID:  sucursal.ID,
		ActivoID:    bien.ID,
		UserID:      &userID,
		Tipo:        models.MantenimientoCorrectivo,
		Fecha:       fecha,
		Descripcion: strings.TrimSpace(form.Descripcion),
		Costo:       form.Costo.Round(2),
		ProveedorID: form.ProveedorID,
		TipoDoc:     "ninguno",
		Numero:      activos.Limpio(form.Numero),
	}
	if form.TipoDoc != nil {
		m.TipoDoc = *form.TipoDoc
	}
	if plan != nil {
		m.PlanID, m.Tipo = &plan.ID, models.MantenimientoPreventivo
		if m.Descripcion == "" {
			m.Descripcion = plan.Tarea
		}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if form.Gasto {
			gasto := models.Gasto{
				SucursalID: sucursal.ID, UserID: &userID, ProveedorID: m.ProveedorID, Categoria: "mantenimiento",
				Concepto: recortar(bien.Codigo+" · "+m.Descripcion, 150), Monto: m.Costo, Fecha: fecha,
				TipoDoc: m.TipoDoc, Numero: m.Numero, Estado: models.GastoRegistrado,
			}
			if err := gastos.Registrar(ctx, &gasto, partes, userID); err != nil {
				return err
			}
			m.GastoID = &gasto.ID
		}
		if err := model.Create(ctx, &m); err != nil {
			return err
		}
		if plan != nil {
			if err := avanzar(ctx, plan, fecha); err != nil {
				return err
			}
		}

		return anotar(ctx, &bien, m, form.Estado, userID)
	})
	if fail := bancos.ErrorDeFuente(err); fail != nil {
		return m, fail
	}
	if err != nil {
		return m, web.Fail(err)
	}

	return m, nil
}

// queSeMantiene trae el plan (si es preventivo) y el bien, que debe ser de la sucursal y estar
// vigente.
func queSeMantiene(ctx context.Context, form RegistroForm, sucursalID int64) (*models.MantenimientoPlan, models.Activo, *web.Response) {
	if form.PlanID == nil {
		bien, fail := mantenimientoplanes.BienDeLaSucursal(ctx, *form.ActivoID, sucursalID, "activo_id")
		return nil, bien, fail
	}

	planes, err := model.Query[models.MantenimientoPlan]().WhereEq("id", *form.PlanID).Limit(1).Get(ctx)
	if err != nil {
		return nil, models.Activo{}, web.Fail(err)
	}
	if len(planes) == 0 {
		return nil, models.Activo{}, web.Invalid("plan_id", "Ese plan no existe.")
	}
	plan := planes[0]
	bien, fail := mantenimientoplanes.BienDeLaSucursal(ctx, plan.ActivoID, sucursalID, "plan_id")
	if fail != nil {
		return nil, bien, fail
	}
	if !plan.Activo {
		return nil, bien, web.Invalid("plan_id", "Ese plan está desactivado.")
	}

	return &plan, bien, nil
}

// avanzar deja el plan hecho en esa fecha y pasa su próxima fecha; un mantenimiento anotado tarde
// (antes del último) no la hace retroceder.
func avanzar(ctx context.Context, plan *models.MantenimientoPlan, fecha date.Date) error {
	if plan.UltimoEn != nil && !fecha.After(*plan.UltimoEn) {
		return nil
	}
	hecho := *plan
	hecho.UltimoEn = &fecha

	return model.Update(ctx, plan, db.Values{"ultimo_en": fecha, "proxima_en": hecho.Siguiente()})
}

var nombresEstado = map[string]string{
	models.ActivoBueno: "bueno", models.ActivoRegular: "regular", models.ActivoMalogrado: "malogrado",
}

// anotar deja el mantenimiento en la hoja de vida del bien y, si cambia, su nuevo estado.
func anotar(ctx context.Context, bien *models.Activo, m models.Mantenimiento, estado *string, userID int64) error {
	detalle := fmt.Sprintf("%s: %s", strings.ToUpper(m.Tipo[:1])+m.Tipo[1:], m.Descripcion)
	if m.Costo.Sign() > 0 {
		detalle += fmt.Sprintf(" (S/ %s)", m.Costo.Round(2))
	}
	if estado != nil && *estado != bien.Estado {
		detalle += fmt.Sprintf("; Estado: %s → %s", nombresEstado[bien.Estado], nombresEstado[*estado])
		if err := model.Update(ctx, bien, db.Values{"estado": *estado}); err != nil {
			return err
		}
	}

	return activos.Registrar(ctx, bien.ID, &userID, models.ActivoMovMantenimiento, recortar(detalle, 255))
}

func recortar(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	return string([]rune(s)[:n-1]) + "…"
}

type Filtros struct {
	Desde    string `json:"desde"`
	Hasta    string `json:"hasta"`
	ActivoID int64  `json:"activo_id"`
	Tipo     string `json:"tipo"`
}

func (f *Filtros) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Desde, rule.DateFormat(dia)),
		rule.Field(&f.Hasta, rule.DateFormat(dia)),
		rule.Field(&f.ActivoID).Invalid(reglas.NoEsNumero),
		rule.Field(&f.Tipo, reglas.Opcion(models.TiposMantenimiento...)),
	)
}

const dia = "2006-01-02"

// Buscar lee los filtros (sin fechas, todo) y trae los últimos mantenimientos hechos en la
// sucursal.
func Buscar(r *web.Request, sucursalID int64) (Filtros, []models.Mantenimiento, *web.Response) {
	var filtros Filtros
	if err := r.QueryInto(&filtros); err != nil {
		return filtros, nil, web.Fail(err)
	}

	q := model.Query[models.Mantenimiento]().
		WhereEq("sucursal_id", sucursalID).
		With("bien", "plan", "user", "proveedor", "gasto").
		OrderByDesc("fecha").OrderByDesc("id").
		Limit(1000)
	if filtros.Desde != "" {
		q = q.WhereGe("fecha", filtros.Desde)
	}
	if filtros.Hasta != "" {
		q = q.WhereLe("fecha", filtros.Hasta)
	}
	if filtros.ActivoID != 0 {
		q = q.WhereEq("activo_id", filtros.ActivoID)
	}
	if filtros.Tipo != "" {
		q = q.WhereEq("tipo", filtros.Tipo)
	}

	lista, err := q.Get(r)
	if err != nil {
		return filtros, nil, web.Fail(err)
	}

	return filtros, lista, nil
}

// Historial autoriza y busca los mantenimientos de la sucursal de la ruta; lo usa la API.
func Historial(r *web.Request) ([]models.Mantenimiento, *web.Response) {
	if err := auth.Authorize(r, models.Can("mantenimiento.list")); err != nil {
		return nil, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return nil, fail
	}
	_, lista, fail := Buscar(r, sucursal.ID)

	return lista, fail
}

// Index lleva al mantenimiento de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mantenimiento.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "mantenimiento.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("mantenimiento.list")); err != nil {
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

	var (
		planes      []models.MantenimientoPlan
		bienes      []models.Activo
		sucursales  []models.Sucursal
		usuarios    []models.User
		proveedores []models.Proveedor
		caja        *models.Caja
		cuentas     []models.Cuenta
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			planes, err = mantenimientoplanes.Planes(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			bienes, err = model.Query[models.Activo]().
				WhereEq("sucursal_id", sucursal.ID).WhereNe("estado", models.ActivoBaja).OrderBy("codigo").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			usuarios, err = activos.Usuarios(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			proveedores, err = model.Query[models.Proveedor]().WhereIn("id", catalogo.Proveedores.De(sucursal.ID)).
				WhereEq("activo", true).OrderBy("razon_social").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			caja, err = cajas.Abierta(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			cuentas, err = bancos.Activas(ctx)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Mantenimiento/Index", inertia.Props{
		"sucursal":       sucursal,
		"sucursales":     sucursales,
		"planes":         planes,
		"mantenimientos": historial,
		"filtros":        filtros,
		"bienes":         bienes,
		"usuarios":       usuarios,
		"proveedores":    proveedores,
		"caja_abierta":   caja != nil,
		"cuentas":        cuentas,
		"metodos":        models.MetodosPago,
		"hoy":            date.Of(models.Ahora()),
	})
}

func Store(r *web.Request) *web.Response {
	m, fail := Registrar(r)
	if fail != nil {
		return fail
	}

	toast := "Mantenimiento registrado"
	if m.GastoID != nil {
		toast += " como gasto"
	}
	inertia.Flash(r, "toast", toast)

	return web.Back()
}
