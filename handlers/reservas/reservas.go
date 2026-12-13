// Package reservas agenda las mesas y los salones privados de cada sucursal: quién viene, cuántos,
// qué día, de qué hora a qué hora y si dejó un adelanto.
package reservas

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/task"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/activos"
	"app/handlers/areas"
	"app/handlers/bancos"
	"app/handlers/cajas"
	"app/handlers/clientes"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

const formatoHora = `^([01]\d|2[0-3]):[0-5]\d$`

type ReservaForm struct {
	MesaID      *int64    `json:"mesa_id"`
	AreaID      *int64    `json:"area_id"`
	CategoriaID *int64    `json:"categoria_id"`
	Nombre      string    `json:"nombre"`
	Telefono    *string   `json:"telefono"`
	Personas    int       `json:"personas"`
	Fecha       date.Date `json:"fecha"`
	Hora        string    `json:"hora"`
	HoraFin     *string   `json:"hora_fin"`
	Nota        *string   `json:"nota"`
	AdelantoForm
}

func (f *ReservaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MesaID).Label("mesa").Invalid(reglas.NoEsNumero),
		rule.Field(&f.AreaID).Label("salón").Invalid(reglas.NoEsNumero),
		rule.Field(&f.CategoriaID, model.Exists[models.ReservaCategoria]().Message("Esa categoría no existe.")).
			Label("categoría").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150)).Label("nombre"),
		rule.Field(&f.Telefono, reglas.MaxTexto(30)).Label("teléfono"),
		rule.Field(&f.Personas, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(1000)).
			Label("personas").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Fecha, reglas.Requerido).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Hora, reglas.Requerido, reglas.Formato(formatoHora, "Escribe la hora como 19:30.")).Label("hora"),
		rule.Field(&f.HoraFin,
			rule.When(f.AreaID != nil, rule.Required.Message("Indica hasta qué hora es la reserva del salón.")),
			reglas.Formato(formatoHora, "Escribe la hora como 23:00."),
		).Label("hora de fin"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
		rule.Field(&f.Adelanto, reglas.MinNumero(0), reglas.MaxNumero(9999999)).Label("adelanto").Invalid(reglas.NoEsNumero),
		rule.Field(&f.AdelantoMetodo,
			rule.When(f.Adelanto.Sign() > 0, rule.Required.Message("Indica cómo pagó el adelanto.")),
			reglas.Opcion(models.MetodosPago...),
		).Label("método del adelanto"),
		rule.Field(&f.AdelantoMedioCobroID).Label("medio de cobro").Invalid(reglas.NoEsNumero),
		rule.Field(&f.AdelantoOperacion, reglas.MaxTexto(40)).Label("N° de operación"),
	)
}

// candidata es la reserva que el formulario pide, para compararla con las que ya hay.
func (f *ReservaForm) candidata() models.Reserva {
	r := models.Reserva{Hora: f.Hora, HoraFin: f.HoraFin}
	if r.HoraFin == nil {
		fin := models.HoraDe(models.Minutos(f.Hora) + models.MinutosReserva)
		r.HoraFin = &fin
	}

	return r
}

func tramo(r models.Reserva) string {
	inicio, fin := r.Tramo()

	return models.HoraDe(inicio) + " a " + models.HoraDe(fin)
}

// revisar valida lo que depende de la base: la fecha, que la mesa o el salón sean de la sucursal,
// el aforo del salón y que no se cruce con otra reserva de la misma mesa o salón.
func revisar(ctx context.Context, f ReservaForm, sucursalID int64, actual int64) (*web.Response, error) {
	hoy := date.Of(models.Ahora())
	if f.Fecha.Before(hoy) {
		return web.Invalid("fecha", "Esa fecha ya pasó."), nil
	}
	if f.Fecha == hoy && models.Minutos(f.Hora) < models.Minutos(models.Ahora().Format("15:04"))-30 {
		return web.Invalid("hora", "Esa hora ya pasó."), nil
	}
	if f.HoraFin != nil && *f.HoraFin == f.Hora {
		return web.Invalid("hora_fin", "La hora de fin debe ser otra que la de inicio."), nil
	}
	if f.MesaID != nil && f.AreaID != nil {
		return web.Invalid("area_id", "Una reserva es de una mesa o de un salón, no de los dos."), nil
	}

	switch {
	case f.MesaID != nil:
		return revisarMesa(ctx, f, sucursalID, actual)
	case f.AreaID != nil:
		return revisarSalon(ctx, f, sucursalID, actual)
	}

	return nil, nil
}

// otras son las reservas del día que aún ocupan su mesa o salón, sin la que se edita.
func otras(f ReservaForm, actual int64) *model.Builder[models.Reserva] {
	return model.Query[models.Reserva]().
		WhereEq("fecha", f.Fecha.String()).WhereIn("estado", models.ReservasQueOcupan).
		WhereNe("id", actual).OrderBy("hora")
}

func revisarMesa(ctx context.Context, f ReservaForm, sucursalID int64, actual int64) (*web.Response, error) {
	mesa, err := model.Query[models.Mesa]().WhereEq("id", *f.MesaID).
		WhereRaw("area_id in (select id from areas where sucursal_id = ?)", sucursalID).With("area").First(ctx)
	if db.IsNotFound(err) {
		return web.Invalid("mesa_id", "Esa mesa no es de esta sucursal."), nil
	}
	if err != nil {
		return nil, err
	}

	nueva := f.candidata()
	mismas, err := otras(f, actual).WhereEq("mesa_id", mesa.ID).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range mismas {
		if nueva.SeCruza(o) {
			return web.Invalid("mesa_id", fmt.Sprintf("Esa mesa ya está reservada a las %s (%s).", o.Hora, o.Nombre)), nil
		}
	}

	if mesa.Area == nil || !mesa.Area.Privado {
		return nil, nil
	}
	delSalon, err := otras(f, actual).WhereEq("area_id", mesa.AreaID).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range delSalon {
		if nueva.SeCruza(o) {
			return web.Invalid("mesa_id", fmt.Sprintf("Esa mesa está en el salón %s, reservado de %s (%s).",
				mesa.Area.Nombre, tramo(o), o.Nombre)), nil
		}
	}

	return nil, nil
}

func revisarSalon(ctx context.Context, f ReservaForm, sucursalID int64, actual int64) (*web.Response, error) {
	salon, err := model.Query[models.Area]().WhereEq("id", *f.AreaID).WhereEq("sucursal_id", sucursalID).First(ctx)
	if db.IsNotFound(err) {
		return web.Invalid("area_id", "Ese salón no es de esta sucursal."), nil
	}
	if err != nil {
		return nil, err
	}
	switch {
	case !salon.Privado:
		return web.Invalid("area_id", "Esa área no es un salón privado."), nil
	case !salon.Activo:
		return web.Invalid("area_id", "Ese salón está desactivado."), nil
	case salon.Capacidad != nil && f.Personas > *salon.Capacidad:
		return web.Invalid("personas", fmt.Sprintf("El salón %s recibe hasta %d personas.", salon.Nombre, *salon.Capacidad)), nil
	}

	nueva := f.candidata()
	cruzan, err := otras(f, actual).
		WhereRaw("(area_id = ? or mesa_id in (select id from mesas where area_id = ?))", salon.ID, salon.ID).
		With("mesa").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range cruzan {
		if !nueva.SeCruza(o) {
			continue
		}
		if o.Mesa != nil {
			return web.Invalid("area_id", fmt.Sprintf("La mesa %s de ese salón ya está reservada de %s (%s).",
				o.Mesa.Numero, tramo(o), o.Nombre)), nil
		}
		return web.Invalid("area_id", fmt.Sprintf("El salón %s ya está reservado de %s (%s).", salon.Nombre, tramo(o), o.Nombre)), nil
	}

	return nil, nil
}

func (f *ReservaForm) Fill(r *models.Reserva) {
	r.MesaID = f.MesaID
	r.AreaID = f.AreaID
	r.CategoriaID = f.CategoriaID
	r.Nombre = strings.TrimSpace(f.Nombre)
	r.Telefono = activos.Limpio(f.Telefono)
	r.Personas = f.Personas
	r.Fecha = f.Fecha
	r.Hora = f.Hora
	r.HoraFin = f.candidata().HoraFin
	r.Nota = activos.Limpio(f.Nota)
}

// DelUsuario trae la reserva de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Reserva, *web.Response) {
	reserva, err := model.FromRoute[models.Reserva](r, "reserva")
	if err != nil {
		return reserva, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(reserva.SucursalID) {
		return reserva, web.Abort(http.StatusNotFound)
	}

	return reserva, nil
}

// validar lee el formulario y revisa lo que depende de la base, incluido a qué medio entra el adelanto.
func validar(r *web.Request, sucursalID, actual int64) (ReservaForm, *models.MedioCobro, *web.Response) {
	form, err := r.Validate[ReservaForm]()
	if err != nil {
		return form, nil, web.Fail(err)
	}
	fail, err := revisar(r, form, sucursalID, actual)
	if err != nil {
		return form, nil, web.Fail(err)
	}
	if fail != nil {
		return form, nil, fail
	}
	medio, fail := medioDelAdelanto(r, sucursalID, form.AdelantoForm)

	return form, medio, fail
}

// ErrorDeAdelanto traduce los errores al mover la plata del adelanto en un 422; nil si es otro.
func ErrorDeAdelanto(err error) *web.Response {
	switch {
	case errors.Is(err, cajas.ErrSinCaja):
		return web.Invalid("adelanto_metodo", "No hay caja abierta en esta sucursal: ábrela o recibe el adelanto por Yape, Plin…")
	case errors.Is(err, cajas.ErrBovedaSinSaldo):
		return web.Invalid("adelanto", "La cuenta no tiene ese saldo para devolverlo.")
	case errors.Is(err, bancos.ErrInactiva):
		return web.Invalid("adelanto", "La cuenta del adelanto está desactivada.")
	}

	return nil
}

// Crear, Actualizar y Eliminar los comparten la web y la API.
func Crear(r *web.Request) (models.Reserva, *web.Response) {
	var reserva models.Reserva
	if err := auth.Authorize(r, models.Can("reserva.create")); err != nil {
		return reserva, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return reserva, fail
	}

	form, medio, fail := validar(r, sucursal.ID, 0)
	if fail != nil {
		return reserva, fail
	}

	userID := models.CurrentUser(r).ID
	reserva = models.Reserva{SucursalID: sucursal.ID, UserID: &userID, Estado: models.ReservaPendiente}
	form.Fill(&reserva)
	err := db.Transaction(r, func(ctx context.Context) error {
		var err error
		if reserva.ClienteID, err = clientes.PorTelefono(ctx, reserva.Nombre, reserva.Telefono, nil); err != nil {
			return err
		}
		if err := recibirAdelanto(ctx, &reserva, form.AdelantoForm, medio, userID); err != nil {
			return err
		}

		return model.Create(ctx, &reserva)
	})
	if fail := ErrorDeAdelanto(err); fail != nil {
		return reserva, fail
	}
	if err != nil {
		return reserva, web.Fail(err)
	}

	return reserva, nil
}

// Actualizar cambia la reserva. El adelanto se puede registrar si aún no tiene; uno ya registrado
// no cambia (se devuelve o retiene al cancelar).
func Actualizar(r *web.Request) (models.Reserva, *web.Response) {
	if err := auth.Authorize(r, models.Can("reserva.edit")); err != nil {
		return models.Reserva{}, web.Fail(err)
	}

	reserva, fail := DelUsuario(r)
	if fail != nil {
		return reserva, fail
	}
	if !reserva.Activa() {
		return reserva, web.Invalid("nombre", "Esta reserva ya se cerró; no se puede cambiar.")
	}

	form, medio, fail := validar(r, reserva.SucursalID, reserva.ID)
	if fail != nil {
		return reserva, fail
	}

	form.Fill(&reserva)
	err := db.Transaction(r, func(ctx context.Context) error {
		if reserva.Adelanto.Sign() == 0 {
			if err := recibirAdelanto(ctx, &reserva, form.AdelantoForm, medio, models.CurrentUser(r).ID); err != nil {
				return err
			}
		}

		return model.Save(ctx, &reserva)
	})
	if fail := ErrorDeAdelanto(err); fail != nil {
		return reserva, fail
	}
	if err != nil {
		return reserva, web.Fail(err)
	}

	return reserva, nil
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reserva.delete")); err != nil {
		return web.Fail(err)
	}

	reserva, fail := DelUsuario(r)
	if fail != nil {
		return fail
	}
	if reserva.Adelanto.Sign() > 0 {
		return web.Invalid("adelanto", "Esta reserva tiene un adelanto registrado: no se elimina (cancélala si no viene).")
	}

	if err := model.Delete(r, &reserva); err != nil {
		return web.Fail(err)
	}

	return nil
}

type Filtro struct {
	Fecha       string `json:"fecha"`
	CategoriaID int64  `json:"categoria_id"`
	Desde       string `json:"desde"`
	Hasta       string `json:"hasta"`
}

func filtroDe(r *web.Request) Filtro {
	var filtro Filtro
	_ = r.QueryInto(&filtro)

	return filtro
}

// DelDia lista las reservas de la sucursal en esa fecha, por hora; con categoriaID, solo las de ella.
func DelDia(ctx context.Context, sucursalID int64, fecha date.Date, categoriaID int64) ([]models.Reserva, error) {
	q := model.Query[models.Reserva]().
		WhereEq("sucursal_id", sucursalID).WhereEq("fecha", fecha.String()).
		With("mesa", "area", "categoria", "user")
	if categoriaID != 0 {
		q = q.WhereEq("categoria_id", categoriaID)
	}

	return q.OrderBy("hora").OrderBy("id").Get(ctx)
}

// FechaDe lee ?fecha= o, si no viene o no es válida, hoy.
func FechaDe(r *web.Request) date.Date {
	if f, err := date.Parse(filtroDe(r).Fecha); err == nil {
		return f
	}

	return date.Of(models.Ahora())
}

// CategoriaDe lee ?categoria_id= (0 si no viene).
func CategoriaDe(r *web.Request) int64 {
	return filtroDe(r).CategoriaID
}

// PeriodoDe lee ?desde= y ?hasta=; por defecto, el mes de la fecha.
func PeriodoDe(r *web.Request, fecha date.Date) (date.Date, date.Date) {
	filtro := filtroDe(r)
	desde := date.Date{Year: fecha.Year, Month: fecha.Month, Day: 1}
	hasta := desde.AddMonths(1).AddDays(-1)
	if d, err := date.Parse(filtro.Desde); err == nil {
		desde = d
	}
	if h, err := date.Parse(filtro.Hasta); err == nil && !h.Before(desde) {
		hasta = h
	}

	return desde, hasta
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reserva.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "reservas.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("reserva.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}
	fecha := FechaDe(r)
	desde, hasta := PeriodoDe(r, fecha)
	hoy := date.Of(models.Ahora())

	var (
		reservas   []models.Reserva
		sucursales []models.Sucursal
		mesas      []models.Mesa
		proximas   []models.Reserva
		salones    []SalonDelDia
		categorias Resumen
		medios     []models.MedioCobro
		caja       *models.Caja
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			reservas, err = DelDia(ctx, sucursal.ID, fecha, 0)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			mesas, err = model.Query[models.Mesa]().
				WhereRaw("area_id in (select id from areas where sucursal_id = ? and activo = 1)", sucursal.ID).
				With("area").OrderBy("numero").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			// Para marcar en el calendario los días que ya tienen reservas.
			proximas, err = model.Query[models.Reserva]().
				WhereEq("sucursal_id", sucursal.ID).
				WhereGe("fecha", hoy.String()).WhereLe("fecha", hoy.AddDays(30).String()).
				WhereIn("estado", []string{models.ReservaPendiente, models.ReservaConfirmada}).
				Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			salones, err = Salones(ctx, sucursal.ID, fecha)
			return err
		},
		func(ctx context.Context) (err error) {
			categorias, err = PorCategoria(ctx, sucursal.ID, desde, hasta)
			return err
		},
		func(ctx context.Context) (err error) {
			medios, err = model.Query[models.MedioCobro]().
				WhereEq("sucursal_id", sucursal.ID).WhereEq("activo", true).OrderBy("metodo").OrderBy("nombre").Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			caja, err = cajas.Abierta(ctx, sucursal.ID)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	porDia := map[string]int{}
	for _, p := range proximas {
		porDia[p.Fecha.String()]++
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Reservas/Index", inertia.Props{
		"sucursal":     sucursal,
		"sucursales":   sucursales,
		"reservas":     reservas,
		"mesas":        mesas,
		"salones":      salones,
		"categorias":   categorias,
		"medios":       medios,
		"caja_abierta": caja != nil,
		"fecha":        fecha,
		"hoy":          hoy,
		"por_dia":      porDia,
	})
}

func Store(r *web.Request) *web.Response {
	reserva, fail := Crear(r)
	if fail != nil {
		return fail
	}

	mensaje := fmt.Sprintf("Reserva de %s para el %s a las %s", reserva.Nombre, reserva.Fecha.String(), reserva.Hora)
	if reserva.Adelanto.Sign() > 0 {
		mensaje += " · adelanto S/ " + reserva.Adelanto.Round(2).String()
	}
	inertia.Flash(r, "toast", mensaje)

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Reserva actualizada")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Reserva eliminada")

	return web.Back()
}
