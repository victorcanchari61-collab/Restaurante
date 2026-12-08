// Package accesos edita qué permisos tiene cada rol, con la matriz pantalla × acción del catálogo.
package accesos

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/roles"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("acceso.list")); err != nil {
		return web.Fail(err)
	}

	props, err := Datos(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Accesos/Index", props)
}

// Datos es todo lo que muestran las cuatro pestañas: la matriz por rol, los permisos sueltos
// de cada persona, los horarios y la bandeja de solicitudes.
func Datos(r *web.Request) (map[string]any, error) {
	lista, err := roles.Listado(r)
	if err != nil {
		return nil, err
	}

	ids := make([]int64, len(lista))
	for i, role := range lista {
		ids[i] = role.ID
	}
	horarios, err := models.PermisosDeRoles(r, ids...)
	if err != nil {
		return nil, err
	}
	horarios = slices.DeleteFunc(horarios, func(p models.PermisoDeRol) bool { return p.HoraDesde == nil && p.HoraHasta == nil })

	usuarios, err := model.Query[models.User]().With("roles").OrderBy("name").Get(r)
	if err != nil {
		return nil, err
	}

	sueltos, err := model.Query[models.PermisoUsuario]().With("otorgante").OrderByDesc("id").Limit(500).Get(r)
	if err != nil {
		return nil, err
	}

	// Lo pendiente arriba aunque sea lo más viejo: es lo único sobre lo que hay algo que hacer.
	solicitudes, err := model.Query[models.SolicitudPermiso]().With("user").
		OrderByRaw("estado = 'pendiente' desc").OrderByDesc("id").Limit(200).Get(r)
	if err != nil {
		return nil, err
	}

	ahora := time.Now()
	vigentes := map[int64]bool{}
	for _, p := range sueltos {
		vigentes[p.ID] = p.Vigente(ahora)
	}

	return map[string]any{
		"roles":       lista,
		"catalogo":    models.Catalogo,
		"acciones":    models.Acciones,
		"horarios":    horarios,
		"usuarios":    usuarios,
		"sueltos":     sueltos,
		"vigentes":    vigentes,
		"solicitudes": solicitudes,
	}, nil
}

func Update(r *web.Request) *web.Response {
	if fail := Guardar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Permisos guardados")

	return web.Back()
}

func Guardar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("acceso.edit")); err != nil {
		return web.Fail(err)
	}

	role, err := model.Query[models.Role]().With("permissions").Find(r, r.PathValue("role"))
	if err != nil {
		return web.Fail(err)
	}

	// Super Admin ya tiene todo sin necesitar cada permiso: guardarle una lista no cambiaría nada.
	if role.Name == models.RoleSuperAdmin {
		return web.Invalid("permisos", "Super Admin tiene todos los permisos; no se configura.")
	}

	var form struct {
		Permisos []string `json:"permisos"`
	}
	err = r.ValidateInto(&form, rule.Field(&form.Permisos, rule.Max(500)))
	if err != nil {
		return web.Fail(err)
	}

	for _, nombre := range form.Permisos {
		if !models.PermisoValido(nombre) {
			return web.Invalid("permisos", "El permiso "+nombre+" no existe.")
		}
	}

	if fail := soloLoQueTiene(r, role, form.Permisos); fail != nil {
		return fail
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		ids := make([]int64, 0, len(form.Permisos))
		for _, nombre := range form.Permisos {
			permiso, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": nombre}, nil)
			if err != nil {
				return err
			}
			ids = append(ids, permiso.ID)
		}

		_, err := model.Sync(ctx, &role, "permissions", ids)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return nil
}

// Nadie reparte lo que no tiene: si no, quien edita Accesos podría darse a sí mismo
// (a través de su rol) cualquier permiso del sistema.
func soloLoQueTiene(r *web.Request, role models.Role, permisos []string) *web.Response {
	propios, err := models.CurrentUser(r).PermissionNames(r)
	if err != nil {
		return web.Fail(err)
	}

	for _, nombre := range permisos {
		yaLoTenia := slices.ContainsFunc(role.Permissions, func(p models.Permission) bool { return p.Name == nombre })
		if !yaLoTenia && !slices.Contains(propios, nombre) {
			return web.Invalid("permisos", "No puedes dar el permiso "+nombre+" porque tú no lo tienes.")
		}
	}

	return nil
}
