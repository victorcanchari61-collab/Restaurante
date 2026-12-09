package models

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

// Perú no cambia de hora en el año: una zona fija evita depender de la base de zonas del sistema.
var Lima = time.FixedZone("PET", -5*60*60)

func Ahora() time.Time {
	return time.Now().In(Lima)
}

// EnHorario dice si a la hora "HH:MM" vale un permiso con ese horario. Sin desde ni hasta, siempre;
// solo hasta, desde que empieza el día; solo desde, hasta medianoche; desde > hasta cruza la medianoche.
func EnHorario(desde, hasta *string, hora string) bool {
	switch {
	case desde == nil && hasta == nil:
		return true
	case desde == nil:
		return hora < *hasta
	case hasta == nil:
		return hora >= *desde
	case *desde <= *hasta:
		return hora >= *desde && hora < *hasta
	default:
		return hora >= *desde || hora < *hasta
	}
}

type PermisoDeRol struct {
	Name      string  `json:"permiso"`
	RoleID    int64   `json:"role_id"`
	HoraDesde *string `json:"desde"`
	HoraHasta *string `json:"hasta"`
}

func (p PermisoDeRol) Vale(ahora time.Time) bool {
	return EnHorario(p.HoraDesde, p.HoraHasta, ahora.Format("15:04"))
}

// PermisosDeRoles trae los permisos de esos roles con su horario.
func PermisosDeRoles(ctx context.Context, roleIDs ...int64) ([]PermisoDeRol, error) {
	return db.Table("permission_role as pr").
		Join("permissions as p", "p.id", "=", "pr.permission_id").
		WhereIn("pr.role_id", roleIDs).
		Select("p.name", "pr.role_id", "pr.hora_desde", "pr.hora_hasta").
		Get[PermisoDeRol](ctx)
}

func (u *User) delRol(ctx context.Context) ([]PermisoDeRol, error) {
	ids, err := db.Table("role_user").WhereEq("user_id", u.ID).Pluck[int64](ctx, "role_id")
	if err != nil {
		return nil, err
	}

	return PermisosDeRoles(ctx, ids...)
}

// Los permisos sueltos que hoy sirven. No se cachean: uno de un solo uso seguiría
// pareciendo válido después de gastarse.
func (u *User) Sueltos(ctx context.Context) ([]PermisoUsuario, error) {
	todos, err := model.Query[PermisoUsuario]().WhereEq("user_id", u.ID).WhereEq("revocado", false).Get(ctx)
	if err != nil {
		return nil, err
	}

	ahora := time.Now()
	return slices.DeleteFunc(todos, func(p PermisoUsuario) bool { return !p.Vigente(ahora) }), nil
}

// Resolver dice si el usuario puede y, si es gracias a un permiso de un solo uso, cuál hay que
// gastar. El rol va primero: así no se gasta un permiso suelto en algo que ya podía hacer.
func (u *User) Resolver(ctx context.Context, permiso string) (bool, *PermisoUsuario, error) {
	if super, err := u.HasRole(ctx, RoleSuperAdmin); err != nil || super {
		return super, nil, err
	}

	delRol, err := u.delRol(ctx)
	if err != nil {
		return false, nil, err
	}
	ahora := Ahora()
	if slices.ContainsFunc(delRol, func(p PermisoDeRol) bool { return p.Name == permiso && p.Vale(ahora) }) {
		return true, nil, nil
	}

	sueltos, err := u.Sueltos(ctx)
	if err != nil {
		return false, nil, err
	}
	sueltos = slices.DeleteFunc(sueltos, func(p PermisoUsuario) bool { return p.Permiso != permiso })
	if len(sueltos) == 0 {
		return false, nil, nil
	}

	// Entre varios vale el que no se gasta: quemar el de un solo uso teniendo uno duradero sería tirarlo.
	if slices.ContainsFunc(sueltos, func(p PermisoUsuario) bool { return p.Alcance != AlcanceUnaVez }) {
		return true, nil, nil
	}

	return true, &sueltos[0], nil
}

func (u *User) HasPermission(ctx context.Context, permiso string) (bool, error) {
	ok, _, err := u.Resolver(ctx, permiso)

	return ok, err
}

// PermissionNames es lo que puede hacer ahora: lo del rol dentro de su horario más lo suelto vigente.
func (u *User) PermissionNames(ctx context.Context) ([]string, error) {
	if super, err := u.HasRole(ctx, RoleSuperAdmin); err != nil || super {
		return Permisos(), err
	}

	delRol, err := u.delRol(ctx)
	if err != nil {
		return nil, err
	}
	sueltos, err := u.Sueltos(ctx)
	if err != nil {
		return nil, err
	}

	ahora := Ahora()
	nombres := []string{}
	for _, p := range delRol {
		if p.Vale(ahora) {
			nombres = append(nombres, p.Name)
		}
	}
	for _, p := range sueltos {
		nombres = append(nombres, p.Permiso)
	}
	slices.Sort(nombres)

	return slices.Compact(nombres), nil
}

func Can(permiso string) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if !user.Activo {
			return Negado(permiso, "Tu usuario está desactivado.")
		}

		ok, unaVez, err := user.Resolver(ctx, permiso)
		if err != nil {
			return err
		}
		if !ok {
			return negadoA(ctx, user, permiso)
		}
		if unaVez != nil {
			return gastar(ctx, unaVez.ID)
		}

		return nil
	}
}

// Si su rol lo tiene pero está fuera de horario, se lo dice: si no, parece que el sistema falló.
func negadoA(ctx context.Context, user *User, permiso string) error {
	delRol, err := user.delRol(ctx)
	if err != nil {
		return err
	}

	for _, p := range delRol {
		if p.Name == permiso && p.HoraHasta != nil {
			return Negado(permiso, "Tu rol solo permite "+DescribirPermiso(permiso)+" hasta las "+*p.HoraHasta+". Puedes solicitar un permiso.")
		}
		if p.Name == permiso && p.HoraDesde != nil {
			return Negado(permiso, "Tu rol permite "+DescribirPermiso(permiso)+" recién desde las "+*p.HoraDesde+". Puedes solicitar un permiso.")
		}
	}

	return Negado(permiso, "Tu rol no te deja "+DescribirPermiso(permiso)+". Puedes solicitar el permiso.")
}

// DescribirPermiso: "mesa.edit" → "editar en Mesas".
func DescribirPermiso(permiso string) string {
	for _, p := range Catalogo {
		for _, a := range p.Acciones {
			if p.Clave+"."+a == permiso {
				return verbos[a] + " " + p.Nombre
			}
		}
	}

	return permiso
}

var verbos = map[string]string{
	"list": "entrar a", "create": "crear en", "edit": "editar en", "delete": "eliminar en",
	"estado": "cambiar el estado en", "cuenta": "pedir la cuenta en", "cobrar": "cobrar en",
	"abrir": "abrir", "cerrar": "cerrar", "movimiento": "registrar movimientos en",
	"enviar": "enviar a SUNAT en", "nota": "emitir notas en", "config": "configurar",
	"preparar": "preparar platos en",
	"revisar":  "revisar", "aprobar": "aprobar", "atender": "atender",
	"trasladar": "trasladar en", "baja": "dar de baja en",
	"pagar": "pagar en", "anular": "anular en", "marcar": "marcar en",
	"contar": "contar en", "registrar": "registrar en", "export": "exportar",
}

// PermisoNegado es un 403 que dice qué permiso faltó, para que la pantalla ofrezca pedirlo.
type PermisoNegado struct {
	Permiso string
	denial  *auth.Denial
}

func Negado(permiso, mensaje string) *PermisoNegado {
	return &PermisoNegado{Permiso: permiso, denial: &auth.Denial{Status: http.StatusForbidden, Message: mensaje}}
}

func (e *PermisoNegado) Error() string { return e.denial.Message }
func (e *PermisoNegado) Unwrap() error { return e.denial }

// Al enviar un formulario sin permiso se vuelve a la misma pantalla con el aviso para pedirlo;
// al abrir una pantalla sin permiso se muestra la página de error de siempre.
func (e *PermisoNegado) Respond(r *web.Request) *web.Response {
	if r.ExpectsJSON() {
		return web.JSON(map[string]any{"message": e.denial.Message, "permiso": e.Permiso}).WithStatus(http.StatusForbidden)
	}
	if r.Method == http.MethodGet || !r.HasSession() {
		return nil
	}

	inertia.Flash(r, "permiso_negado", map[string]string{"permiso": e.Permiso, "mensaje": e.denial.Message})

	return web.Back()
}

type gastosKey struct{}

// Gastos junta los permisos de un solo uso que autorizaron esta petición: se gastan solo
// si la operación termina bien, para que un error no se lleve el permiso.
type Gastos struct {
	mu  sync.Mutex
	ids []int64
}

func gastar(ctx context.Context, id int64) error {
	if g, ok := ctx.Value(gastosKey{}).(*Gastos); ok {
		g.mu.Lock()
		defer g.mu.Unlock()
		if !slices.Contains(g.ids, id) {
			g.ids = append(g.ids, id)
		}

		return nil
	}

	return GastarPermisos(ctx, id)
}

// El WHERE lleva usos = 0: dos peticiones con el mismo permiso no lo gastan dos veces.
func GastarPermisos(ctx context.Context, ids ...int64) error {
	if len(ids) == 0 {
		return nil
	}

	_, err := db.Table("permisos_usuario").WhereIn("id", ids).WhereEq("usos", 0).
		Update(ctx, db.Values{"usos": 1, "updated_at": time.Now()})

	return err
}

// GastarAlTerminar es el middleware que gasta los permisos de un solo uso cuando la petición sale bien.
type GastarAlTerminar struct{}

func (GastarAlTerminar) Handle(r *web.Request, next web.Next) *web.Response {
	gastos := &Gastos{}
	res := next(r.WithContext(context.WithValue(r.Context(), gastosKey{}, gastos)))

	if res.Cause() == nil && res.Status < http.StatusBadRequest && len(gastos.ids) > 0 {
		if err := GastarPermisos(r, gastos.ids...); err != nil {
			return web.Fail(err)
		}
	}

	return res
}
