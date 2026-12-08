package usuarios

import (
	"context"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/reglas"
)

type UsuarioForm struct {
	Name       string  `json:"name"`
	Email      string  `json:"email" transform:"lowercase"`
	Username   *string `json:"username"`
	Password   *string `json:"password"`
	Pin        *string `json:"pin"`
	QuitarPin  bool    `json:"quitar_pin"`
	SucursalID *int64  `json:"sucursal_id"`
	Activo     bool    `json:"activo"`
	Roles      []int64 `json:"roles"`

	usuario *models.User
}

func (f *UsuarioForm) Rules() validation.Rules {
	password := []validation.Rule{reglas.MinTexto(6), reglas.MaxTexto(72)}
	if f.usuario == nil {
		password = append([]validation.Rule{reglas.Requerido}, password...)
	}

	return validation.For(f,
		rule.Field(&f.Name, reglas.Requerido, reglas.MaxTexto(255)).Label("nombre"),
		rule.Field(&f.Email, reglas.Requerido, reglas.Email, reglas.MaxTexto(255),
			model.Unique[models.User]().Ignore(f.usuario).Message("Ese correo ya lo usa otro usuario.")).
			Label("correo"),
		rule.Field(&f.Username, reglas.MaxTexto(50),
			reglas.Formato(`^[a-zA-Z0-9._-]+$`, "El usuario solo admite letras, números, punto, guion y guion bajo."),
			model.Unique[models.User]().Ignore(f.usuario).IgnoreCase().Message("Ese usuario ya existe.")).
			Label("usuario"),
		rule.Field(&f.Password, password...).Label("contraseña"),
		rule.Field(&f.Pin, reglas.Formato(`^\d{4}$`, "El PIN debe tener 4 dígitos.")).Label("PIN"),
		rule.Field(&f.SucursalID,
			model.Exists[models.Sucursal]().Message("La sucursal elegida no existe.")).Label("sucursal"),
		rule.Field(&f.Roles, rule.Required.Message("Elige al menos un rol."), rule.Max(10),
			rule.Each(model.Exists[models.Role]().Message("Uno de los roles no existe."))).Label("roles"),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("user.list")); err != nil {
		return web.Fail(err)
	}

	usuarios, err := model.Query[models.User]().With("roles", "sucursal").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	roles, err := Asignables(r)
	if err != nil {
		return web.Fail(err)
	}

	sucursales, err := model.Query[models.Sucursal]().OrderBy("nombre").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Usuarios/Index", inertia.Props{
		"usuarios":   usuarios,
		"roles":      roles,
		"sucursales": sucursales,
	})
}

func Store(r *web.Request) *web.Response {
	if _, fail := Crear(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Usuario creado")

	return web.RedirectRoute("usuarios.index")
}

func Update(r *web.Request) *web.Response {
	if _, fail := Editar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Usuario actualizado")

	return web.RedirectRoute("usuarios.index")
}

func Destroy(r *web.Request) *web.Response {
	if fail := Eliminar(r); fail != nil {
		return fail
	}

	inertia.Flash(r, "toast", "Usuario eliminado")

	return web.RedirectRoute("usuarios.index")
}

// Los roles que el usuario actual puede repartir: Super Admin solo lo da otro Super Admin,
// si no cualquiera con user.create podría hacerse dueño del sistema.
func Asignables(ctx context.Context) ([]models.Role, error) {
	query := model.Query[models.Role]().OrderBy("name")

	superAdmin, err := models.CurrentUser(ctx).HasRole(ctx, models.RoleSuperAdmin)
	if err != nil {
		return nil, err
	}
	if !superAdmin {
		query = query.WhereNe("name", models.RoleSuperAdmin)
	}

	return query.Get(ctx)
}

func Crear(r *web.Request) (models.User, *web.Response) {
	var usuario models.User
	if err := auth.Authorize(r, models.Can("user.create")); err != nil {
		return usuario, web.Fail(err)
	}

	var form UsuarioForm
	if err := r.ValidateInto(&form); err != nil {
		return usuario, web.Fail(err)
	}

	return usuario, guardar(r, &form, &usuario)
}

func Editar(r *web.Request) (models.User, *web.Response) {
	if err := auth.Authorize(r, models.Can("user.edit")); err != nil {
		return models.User{}, web.Fail(err)
	}

	usuario, fail := deRuta(r)
	if fail != nil {
		return usuario, fail
	}

	form := UsuarioForm{usuario: &usuario}
	if err := r.ValidateInto(&form); err != nil {
		return usuario, web.Fail(err)
	}

	if usuario.ID == models.CurrentUser(r).ID && !form.Activo {
		return usuario, web.Invalid("activo", "No puedes desactivar tu propio usuario.")
	}

	return usuario, guardar(r, &form, &usuario)
}

func Eliminar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Can("user.delete")); err != nil {
		return web.Fail(err)
	}

	usuario, fail := deRuta(r)
	if fail != nil {
		return fail
	}

	if usuario.ID == models.CurrentUser(r).ID {
		return web.Invalid("usuario", "No puedes eliminar tu propio usuario.")
	}

	trabajo, err := conHistorial(r, usuario.ID)
	if err != nil {
		return web.Fail(err)
	}
	if trabajo {
		return web.Invalid("usuario", "Este usuario ya registró pedidos, cobros o cajas; desactívalo en lugar de eliminarlo.")
	}

	if err := model.Delete(r, &usuario); err != nil {
		return web.Fail(err)
	}

	return nil
}

// Un Super Admin solo lo toca otro Super Admin.
func deRuta(r *web.Request) (models.User, *web.Response) {
	usuario, err := model.FromRoute[models.User](r, "usuario")
	if err != nil {
		return usuario, web.Fail(err)
	}

	esSuper, err := usuario.HasRole(r, models.RoleSuperAdmin)
	if err != nil {
		return usuario, web.Fail(err)
	}
	if esSuper {
		soySuper, err := models.CurrentUser(r).HasRole(r, models.RoleSuperAdmin)
		if err != nil {
			return usuario, web.Fail(err)
		}
		if !soySuper {
			return usuario, web.Fail(auth.Deny("Solo un Super Admin puede modificar a otro Super Admin."))
		}
	}

	return usuario, nil
}

func conHistorial(ctx context.Context, id int64) (bool, error) {
	for _, tabla := range []string{"pedidos", "pagos", "cajas", "caja_movimientos", "comprobantes"} {
		existe, err := db.Table(tabla).WhereEq("user_id", id).Exists(ctx)
		if err != nil || existe {
			return existe, err
		}
	}

	return false, nil
}

func guardar(r *web.Request, form *UsuarioForm, usuario *models.User) *web.Response {
	asignables, err := Asignables(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, id := range form.Roles {
		if !slices.ContainsFunc(asignables, func(role models.Role) bool { return role.ID == id }) {
			return web.Invalid("roles", "No puedes asignar ese rol.")
		}
	}

	if form.Pin != nil {
		pin := models.HashPin(r, *form.Pin)
		usado, err := model.Query[models.User]().WhereEq("pin_hash", pin).WhereNe("id", usuario.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if usado {
			return web.Invalid("pin", "Ese PIN ya lo usa otra persona; elige otro.")
		}
		usuario.PinHash = &pin
	} else if form.QuitarPin {
		usuario.PinHash = nil
	}

	if form.Password != nil {
		password, err := hash.Make(r, *form.Password)
		if err != nil {
			return web.Fail(err)
		}
		usuario.Password = password
	}

	usuario.Name = form.Name
	usuario.Email = form.Email
	usuario.Username = form.Username
	usuario.SucursalID = form.SucursalID
	usuario.Activo = form.Activo

	err = db.Transaction(r, func(ctx context.Context) error {
		guardar := model.Save[models.User]
		if usuario.ID == 0 {
			guardar = model.Create[models.User]
		}
		if err := guardar(ctx, usuario); err != nil {
			return err
		}

		_, err := model.Sync(ctx, usuario, "roles", form.Roles)
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	return nil
}
