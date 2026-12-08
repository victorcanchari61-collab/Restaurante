package roles

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type RoleForm struct {
	Name        string  `json:"name"`
	Descripcion *string `json:"descripcion"`

	role *models.Role
}

func (f *RoleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, reglas.Requerido, reglas.MaxTexto(60),
			model.Unique[models.Role]().Ignore(f.role).IgnoreCase().Message("Ya existe un rol con ese nombre.")).
			Label("nombre"),
		rule.Field(&f.Descripcion, reglas.MaxTexto(255)).Label("descripción"),
	)
}

func Listado(r *web.Request) ([]models.Role, error) {
	return model.Query[models.Role]().With("permissions").WithCount("users").OrderBy("name").Get(r)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("role.list")); err != nil {
		return web.Fail(err)
	}

	roles, err := Listado(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Roles/Index", inertia.Props{
		"roles":   roles,
		"sistema": models.RolesDelSistema,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Rol creado; ahora define sus permisos en Accesos")

	return web.RedirectRoute("roles.index")
}

func Update(r *web.Request) *web.Response {
	if _, fail := Editar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Rol actualizado")

	return web.RedirectRoute("roles.index")
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Rol eliminado")

	return web.RedirectRoute("roles.index")
}

func Crear(r *web.Request) (models.Role, *web.Response) {
	var role models.Role
	if err := auth.Authorize(r, models.Can("role.create")); err != nil {
		return role, web.Fail(err)
	}

	var form RoleForm
	if err := r.ValidateInto(&form); err != nil {
		return role, web.Fail(err)
	}

	role.Name = form.Name
	role.Descripcion = form.Descripcion
	if err := model.Create(r, &role); err != nil {
		return role, web.Fail(err)
	}

	return role, nil
}

func Editar(r *web.Request) (models.Role, *web.Response) {
	if err := auth.Authorize(r, models.Can("role.edit")); err != nil {
		return models.Role{}, web.Fail(err)
	}

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return role, web.Fail(err)
	}

	form := RoleForm{role: &role}
	if err := r.ValidateInto(&form); err != nil {
		return role, web.Fail(err)
	}

	if DelSistema(role) && form.Name != role.Name {
		return role, web.Invalid("name", "Es un rol del sistema: no se puede renombrar.")
	}

	role.Name = form.Name
	role.Descripcion = form.Descripcion
	if err := model.Save(r, &role); err != nil {
		return role, web.Fail(err)
	}

	return role, nil
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("role.delete")); err != nil {
		return web.Fail(err)
	}

	role, err := model.FromRoute[models.Role](r, "role")
	if err != nil {
		return web.Fail(err)
	}

	if DelSistema(role) {
		return web.Invalid("role", "Es un rol del sistema: no se elimina.")
	}

	conUsuarios, err := model.Query[models.User]().WhereRelationEq("roles", "id", role.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if conUsuarios {
		return web.Invalid("role", "Este rol tiene usuarios: cámbialos de rol primero.")
	}

	if err := model.Delete(r, &role); err != nil {
		return web.Fail(err)
	}

	return nil
}

func DelSistema(role models.Role) bool {
	return slices.Contains(models.RolesDelSistema, role.Name)
}
