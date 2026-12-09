// Package reservas agenda las mesas de cada sucursal: quién viene, cuántos, qué día y a qué hora.
package reservas

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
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
	"app/handlers/clientes"
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type ReservaForm struct {
	MesaID   *int64    `json:"mesa_id"`
	Nombre   string    `json:"nombre"`
	Telefono *string   `json:"telefono"`
	Personas int       `json:"personas"`
	Fecha    date.Date `json:"fecha"`
	Hora     string    `json:"hora"`
	Nota     *string   `json:"nota"`
}

func (f *ReservaForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MesaID).Label("mesa").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150)).Label("nombre"),
		rule.Field(&f.Telefono, reglas.MaxTexto(30)).Label("teléfono"),
		rule.Field(&f.Personas, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(200)).
			Label("personas").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Fecha, reglas.Requerido).Label("fecha").Invalid("Escribe una fecha válida."),
		rule.Field(&f.Hora, reglas.Requerido, reglas.Formato(`^([01]\d|2[0-3]):[0-5]\d$`, "Escribe la hora como 19:30.")).Label("hora"),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

func minutos(hora string) int {
	h, _ := strconv.Atoi(hora[:2])
	m, _ := strconv.Atoi(hora[3:])

	return h*60 + m
}

// revisar valida lo que depende de la base: la fecha, que la mesa sea de la sucursal y que no
// esté reservada a la misma hora.
func revisar(ctx context.Context, f ReservaForm, sucursalID int64, actual int64) (*web.Response, error) {
	hoy := date.Of(models.Ahora())
	if f.Fecha.Before(hoy) {
		return web.Invalid("fecha", "Esa fecha ya pasó."), nil
	}
	if f.Fecha == hoy && minutos(f.Hora) < minutos(models.Ahora().Format("15:04"))-30 {
		return web.Invalid("hora", "Esa hora ya pasó."), nil
	}
	if f.MesaID == nil {
		return nil, nil
	}

	deAqui, err := model.Query[models.Mesa]().WhereEq("id", *f.MesaID).
		WhereRaw("area_id in (select id from areas where sucursal_id = ?)", sucursalID).Exists(ctx)
	if err != nil {
		return nil, err
	}
	if !deAqui {
		return web.Invalid("mesa_id", "Esa mesa no es de esta sucursal."), nil
	}

	otras, err := model.Query[models.Reserva]().
		WhereEq("mesa_id", *f.MesaID).WhereEq("fecha", f.Fecha.String()).
		WhereIn("estado", []string{models.ReservaPendiente, models.ReservaConfirmada}).
		WhereNe("id", actual).Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, o := range otras {
		if d := minutos(o.Hora) - minutos(f.Hora); d > -models.MinutosReserva && d < models.MinutosReserva {
			return web.Invalid("mesa_id", fmt.Sprintf("Esa mesa ya está reservada a las %s (%s).", o.Hora, o.Nombre)), nil
		}
	}

	return nil, nil
}

func (f *ReservaForm) Fill(r *models.Reserva) {
	r.MesaID = f.MesaID
	r.Nombre = strings.TrimSpace(f.Nombre)
	r.Telefono = activos.Limpio(f.Telefono)
	r.Personas = f.Personas
	r.Fecha = f.Fecha
	r.Hora = f.Hora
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

	form, err := r.Validate[ReservaForm]()
	if err != nil {
		return reserva, web.Fail(err)
	}
	if fail, err := revisar(r, form, sucursal.ID, 0); err != nil || fail != nil {
		if err != nil {
			return reserva, web.Fail(err)
		}
		return reserva, fail
	}

	userID := models.CurrentUser(r).ID
	reserva = models.Reserva{SucursalID: sucursal.ID, UserID: &userID, Estado: models.ReservaPendiente}
	form.Fill(&reserva)
	err = db.Transaction(r, func(ctx context.Context) error {
		var err error
		if reserva.ClienteID, err = clientes.PorTelefono(ctx, reserva.Nombre, reserva.Telefono, nil); err != nil {
			return err
		}

		return model.Create(ctx, &reserva)
	})
	if err != nil {
		return reserva, web.Fail(err)
	}

	return reserva, nil
}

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

	form, err := r.Validate[ReservaForm]()
	if err != nil {
		return reserva, web.Fail(err)
	}
	if fail, err := revisar(r, form, reserva.SucursalID, reserva.ID); err != nil || fail != nil {
		if err != nil {
			return reserva, web.Fail(err)
		}
		return reserva, fail
	}

	form.Fill(&reserva)
	if err := model.Save(r, &reserva); err != nil {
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

	if err := model.Delete(r, &reserva); err != nil {
		return web.Fail(err)
	}

	return nil
}

type Filtro struct {
	Fecha string `json:"fecha"`
}

// DelDia lista las reservas de la sucursal en esa fecha, por hora.
func DelDia(ctx context.Context, sucursalID int64, fecha date.Date) ([]models.Reserva, error) {
	return model.Query[models.Reserva]().
		WhereEq("sucursal_id", sucursalID).WhereEq("fecha", fecha.String()).
		With("mesa", "user").
		OrderBy("hora").OrderBy("id").
		Get(ctx)
}

// FechaDe lee ?fecha= o, si no viene o no es válida, hoy.
func FechaDe(r *web.Request) date.Date {
	var filtro Filtro
	_ = r.QueryInto(&filtro)
	if f, err := date.Parse(filtro.Fecha); err == nil {
		return f
	}

	return date.Of(models.Ahora())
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
	hoy := date.Of(models.Ahora())

	var (
		reservas   []models.Reserva
		sucursales []models.Sucursal
		mesas      []models.Mesa
		proximas   []models.Reserva
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			reservas, err = DelDia(ctx, sucursal.ID, fecha)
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
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"reservas":   reservas,
		"mesas":      mesas,
		"fecha":      fecha,
		"hoy":        hoy,
		"por_dia":    porDia,
	})
}

func Store(r *web.Request) *web.Response {
	reserva, fail := Crear(r)
	if fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", fmt.Sprintf("Reserva de %s para el %s a las %s", reserva.Nombre, reserva.Fecha.String(), reserva.Hora))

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
