// Package activos es el registro de bienes de cada sucursal: mobiliario, equipos, menaje y
// electrónica, con su estado, su responsable y su hoja de vida.
package activos

import (
	"context"
	"fmt"
	"net/http"
	"strings"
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
	"app/handlers/sucursalactiva"
	"app/models"
	"app/reglas"
)

type ActivoForm struct {
	Codigo        *string          `json:"codigo"`
	Nombre        string           `json:"nombre"`
	Categoria     string           `json:"categoria"`
	AreaID        *int64           `json:"area_id"`
	Marca         *string          `json:"marca"`
	Modelo        *string          `json:"modelo"`
	Serie         *string          `json:"serie"`
	Cantidad      int              `json:"cantidad"`
	Estado        string           `json:"estado"`
	Costo         *numeric.Decimal `json:"costo"`
	CompradoEn    *date.Date       `json:"comprado_en"`
	ResponsableID *int64           `json:"responsable_id"`
	Nota          *string          `json:"nota"`

	actual *models.Activo
}

func (f *ActivoForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Codigo, reglas.MaxTexto(30),
			model.Unique[models.Activo]().Ignore(f.actual).Message("Ya hay un bien con ese código."),
		).Label("código"),
		rule.Field(&f.Nombre, reglas.Requerido, reglas.MaxTexto(150)).Label("nombre"),
		rule.Field(&f.Categoria, reglas.Requerido, reglas.Opcion(models.CategoriasActivo...)).Label("categoría"),
		rule.Field(&f.AreaID).Label("área").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Marca, reglas.MaxTexto(80)).Label("marca"),
		rule.Field(&f.Modelo, reglas.MaxTexto(80)).Label("modelo"),
		rule.Field(&f.Serie, reglas.MaxTexto(80)).Label("serie"),
		rule.Field(&f.Cantidad, reglas.Requerido, reglas.MinNumero(1), reglas.MaxNumero(99999)).
			Label("cantidad").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Estado, reglas.Requerido, reglas.Opcion(models.EstadosActivo...)).Label("estado"),
		rule.Field(&f.Costo, reglas.MinNumero(0), reglas.MaxNumero(99999999)).Label("costo").Invalid(reglas.NoEsNumero),
		rule.Field(&f.CompradoEn).Label("fecha de compra").Invalid("Escribe una fecha válida."),
		rule.Field(&f.ResponsableID,
			model.Exists[models.User]().Message("Ese usuario no existe."),
		).Label("responsable").Invalid(reglas.NoEsNumero),
		rule.Field(&f.Nota, reglas.MaxTexto(255)).Label("nota"),
	)
}

func (f *ActivoForm) Fill(a *models.Activo) {
	a.Nombre = strings.TrimSpace(f.Nombre)
	a.Categoria = f.Categoria
	a.AreaID = f.AreaID
	a.Marca = Limpio(f.Marca)
	a.Modelo = Limpio(f.Modelo)
	a.Serie = Limpio(f.Serie)
	a.Cantidad = f.Cantidad
	a.Estado = f.Estado
	a.Costo = f.Costo
	a.CompradoEn = f.CompradoEn
	a.ResponsableID = f.ResponsableID
	a.Nota = Limpio(f.Nota)
	if c := Limpio(f.Codigo); c != nil {
		a.Codigo = strings.ToUpper(*c)
	}
}

func Limpio(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)

	return &t
}

// AreaDeLaSucursal confirma que el área elegida (si hay) es de esa sucursal.
func AreaDeLaSucursal(ctx context.Context, areaID *int64, sucursalID int64) (bool, error) {
	if areaID == nil {
		return true, nil
	}

	return model.Query[models.Area]().WhereEq("id", *areaID).WhereEq("sucursal_id", sucursalID).Exists(ctx)
}

// DelUsuario trae el bien de la ruta si es de una sucursal del usuario.
func DelUsuario(r *web.Request) (models.Activo, *web.Response) {
	activo, err := model.FromRoute[models.Activo](r, "activo")
	if err != nil {
		return activo, web.Fail(err)
	}
	if !models.CurrentUser(r).EnSucursal(activo.SucursalID) {
		return activo, web.Abort(http.StatusNotFound)
	}

	return activo, nil
}

// Registrar anota un hecho en la hoja de vida del bien.
func Registrar(ctx context.Context, activoID int64, userID *int64, tipo, detalle string) error {
	return model.Create(ctx, &models.ActivoMovimiento{ActivoID: activoID, UserID: userID, Tipo: tipo, Detalle: detalle})
}

// Alta crea el bien con su primer registro en la hoja de vida. Sin código, se le pone AF-00001
// según su número. Debe ir en una transacción.
func Alta(ctx context.Context, activo *models.Activo, userID *int64, detalle string) error {
	propio := activo.Codigo != ""
	if !propio {
		// Provisional y único mientras se conoce el número.
		activo.Codigo = fmt.Sprintf("tmp-%d", time.Now().UnixNano())
	}
	if err := model.Create(ctx, activo); err != nil {
		return err
	}
	if !propio {
		if err := model.Update(ctx, activo, db.Values{"codigo": fmt.Sprintf("AF-%05d", activo.ID)}); err != nil {
			return err
		}
	}

	return Registrar(ctx, activo.ID, userID, models.ActivoMovAlta, detalle)
}

// Usuarios son los que pueden tener un bien a su cargo: los activos de la sucursal y los que no
// tienen una fija.
func Usuarios(ctx context.Context, sucursalID int64) ([]models.User, error) {
	return model.Query[models.User]().
		WhereEq("activo", true).
		WhereGroup(func(q *model.Builder[models.User]) *model.Builder[models.User] {
			return q.WhereEq("sucursal_id", sucursalID).OrWhere("sucursal_id", "=", nil)
		}).
		OrderBy("name").
		Get(ctx)
}

func Listado(ctx context.Context, sucursalID int64) ([]models.Activo, error) {
	return model.Query[models.Activo]().
		WhereEq("sucursal_id", sucursalID).
		With("area", "responsable", "movimientos.user", "planes").
		OrderBy("codigo").
		Get(ctx)
}

// Crear lo comparten la web y la API.
func Crear(r *web.Request) (models.Activo, *web.Response) {
	var activo models.Activo
	if err := auth.Authorize(r, models.Can("activo.create")); err != nil {
		return activo, web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return activo, fail
	}

	form := ActivoForm{}
	if err := r.ValidateInto(&form); err != nil {
		return activo, web.Fail(err)
	}
	if ok, err := AreaDeLaSucursal(r, form.AreaID, sucursal.ID); err != nil || !ok {
		if err != nil {
			return activo, web.Fail(err)
		}
		return activo, web.Invalid("area_id", "Esa área no es de esta sucursal.")
	}

	activo.SucursalID = sucursal.ID
	form.Fill(&activo)
	userID := models.CurrentUser(r).ID
	err := db.Transaction(r, func(ctx context.Context) error {
		return Alta(ctx, &activo, &userID, "Registrado a mano")
	})
	if err != nil {
		return activo, web.Fail(err)
	}

	return activo, nil
}

// Actualizar guarda los datos del bien y deja en la hoja de vida los cambios de estado,
// de área y de responsable.
func Actualizar(r *web.Request) (models.Activo, *web.Response) {
	if err := auth.Authorize(r, models.Can("activo.edit")); err != nil {
		return models.Activo{}, web.Fail(err)
	}

	activo, fail := DelUsuario(r)
	if fail != nil {
		return activo, fail
	}
	if activo.Estado == models.ActivoBaja {
		return activo, web.Invalid("estado", "Este bien ya fue dado de baja.")
	}

	form := ActivoForm{actual: &activo}
	if err := r.ValidateInto(&form); err != nil {
		return activo, web.Fail(err)
	}
	if ok, err := AreaDeLaSucursal(r, form.AreaID, activo.SucursalID); err != nil || !ok {
		if err != nil {
			return activo, web.Fail(err)
		}
		return activo, web.Invalid("area_id", "Esa área no es de esta sucursal.")
	}

	antes := activo
	form.Fill(&activo)
	cambios, err := describirCambios(r, antes, activo)
	if err != nil {
		return activo, web.Fail(err)
	}

	userID := models.CurrentUser(r).ID
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, &activo); err != nil {
			return err
		}
		if len(cambios) == 0 {
			return nil
		}

		return Registrar(ctx, activo.ID, &userID, models.ActivoMovCambio, strings.Join(cambios, "; "))
	})
	if err != nil {
		return activo, web.Fail(err)
	}

	return activo, nil
}

var nombresEstado = map[string]string{
	models.ActivoBueno: "bueno", models.ActivoRegular: "regular", models.ActivoMalogrado: "malogrado",
}

func describirCambios(ctx context.Context, antes, ahora models.Activo) ([]string, error) {
	var cambios []string
	if antes.Estado != ahora.Estado {
		cambios = append(cambios, fmt.Sprintf("Estado: %s → %s", nombresEstado[antes.Estado], nombresEstado[ahora.Estado]))
	}
	if antes.Cantidad != ahora.Cantidad {
		cambios = append(cambios, fmt.Sprintf("Cantidad: %d → %d", antes.Cantidad, ahora.Cantidad))
	}
	if !mismo(antes.AreaID, ahora.AreaID) {
		de, err := nombreArea(ctx, antes.AreaID)
		if err != nil {
			return nil, err
		}
		a, err := nombreArea(ctx, ahora.AreaID)
		if err != nil {
			return nil, err
		}
		cambios = append(cambios, fmt.Sprintf("Área: %s → %s", de, a))
	}
	if !mismo(antes.ResponsableID, ahora.ResponsableID) {
		de, err := nombreUsuario(ctx, antes.ResponsableID)
		if err != nil {
			return nil, err
		}
		a, err := nombreUsuario(ctx, ahora.ResponsableID)
		if err != nil {
			return nil, err
		}
		cambios = append(cambios, fmt.Sprintf("Responsable: %s → %s", de, a))
	}

	return cambios, nil
}

func mismo(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func nombreArea(ctx context.Context, id *int64) (string, error) {
	if id == nil {
		return "sin área", nil
	}
	area, err := model.Query[models.Area]().WhereEq("id", *id).First(ctx)

	return area.Nombre, err
}

func nombreUsuario(ctx context.Context, id *int64) (string, error) {
	if id == nil {
		return "nadie", nil
	}
	user, err := model.Query[models.User]().WhereEq("id", *id).First(ctx)

	return user.Name, err
}

// Eliminar borra un bien registrado por error; uno que ya existió se da de baja, no se borra.
func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("activo.delete")); err != nil {
		return web.Fail(err)
	}

	activo, fail := DelUsuario(r)
	if fail != nil {
		return fail
	}
	historia, err := model.Query[models.ActivoMovimiento]().WhereEq("activo_id", activo.ID).WhereNe("tipo", models.ActivoMovAlta).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if historia {
		return web.Invalid("activo", "Este bien ya tiene historia (cambios o traslados): dalo de baja en vez de borrarlo.")
	}

	if err := model.Delete(r, &activo); err != nil {
		return web.Fail(err)
	}

	return nil
}

// Index lleva a los bienes de la sucursal con la que trabaja el usuario.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("activo.list")); err != nil {
		return web.Fail(err)
	}

	return sucursalactiva.Ir(r, "activos.show")
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("activo.list")); err != nil {
		return web.Fail(err)
	}

	sucursal, fail := areas.SucursalDelUsuario(r)
	if fail != nil {
		return fail
	}

	var (
		activos    []models.Activo
		sucursales []models.Sucursal
		lugares    []models.Area
		usuarios   []models.User
	)
	err := task.Run(r,
		func(ctx context.Context) (err error) {
			activos, err = Listado(ctx, sucursal.ID)
			return err
		},
		func(ctx context.Context) (err error) {
			sucursales, err = sucursalactiva.Disponibles(r)
			return err
		},
		func(ctx context.Context) (err error) {
			// Las de todas las sucursales del usuario, para poder trasladar.
			q := model.Query[models.Area]().WhereEq("activo", true).OrderBy("orden").OrderBy("nombre")
			if id := models.CurrentUser(r).SucursalID; id != nil {
				q = q.WhereEq("sucursal_id", *id)
			}
			lugares, err = q.Get(ctx)
			return err
		},
		func(ctx context.Context) (err error) {
			usuarios, err = Usuarios(ctx, sucursal.ID)
			return err
		},
	)
	if err != nil {
		return web.Fail(err)
	}

	sucursalactiva.Recordar(r, sucursal.ID)

	return inertia.Render("Activos/Index", inertia.Props{
		"sucursal":   sucursal,
		"sucursales": sucursales,
		"activos":    activos,
		"areas":      lugares,
		"usuarios":   usuarios,
		"categorias": models.CategoriasActivo,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Bien registrado")

	return web.Back()
}

func Update(r *web.Request) *web.Response {
	if _, fail := Actualizar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Bien actualizado")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Bien eliminado")

	return web.Back()
}
