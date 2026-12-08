package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database},
	{Name: "salon", Run: salon},
	{Name: "facturacion", Run: facturacion},
}

var permissions = []string{
	"user.list", "user.create", "user.edit", "user.delete",
	"role.list", "role.create", "role.edit", "role.delete",
	"permission.list", "permission.create", "permission.edit", "permission.delete",
	"sucursal.list", "sucursal.create", "sucursal.edit", "sucursal.delete",
	"area.create", "area.edit", "area.delete",
	"mesa.list", "mesa.create", "mesa.edit", "mesa.delete", "mesa.estado",
	"estacion.list", "estacion.create", "estacion.edit", "estacion.delete",
	"categoria.create", "categoria.edit", "categoria.delete",
	"producto.list", "producto.create", "producto.edit", "producto.delete",
	"pedido.list", "pedido.create", "pedido.cuenta", "pedido.cobrar",
	"caja.list", "caja.abrir", "caja.cerrar", "caja.movimiento",
	"comprobante.list", "comprobante.enviar", "comprobante.nota", "facturacion.config",
}

// Permisos de partida de cada rol operativo; el Admin recibe todos.
var permisosPorRol = map[string][]string{
	models.RoleMesero: {"mesa.list", "mesa.estado", "producto.list", "pedido.list", "pedido.create", "pedido.cuenta"},
	models.RoleCajero: {
		"mesa.list", "producto.list", "pedido.list", "pedido.cuenta", "pedido.cobrar",
		"caja.list", "caja.abrir", "caja.cerrar", "caja.movimiento",
		"comprobante.list", "comprobante.enviar",
	},
}

var roles = []string{
	models.RoleSuperAdmin,
	models.RoleAdmin,
	models.RoleCajero,
	models.RoleCocinero,
	models.RoleMesero,
}

func database(ctx context.Context) error {
	if err := rolesAndPermissions(ctx); err != nil {
		return err
	}

	if err := superAdmin(ctx); err != nil {
		return err
	}

	return cajeroDemo(ctx)
}

func rolesAndPermissions(ctx context.Context) error {
	ids := make([]int64, 0, len(permissions))
	for _, name := range permissions {
		permission, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return err
		}
		ids = append(ids, permission.ID)
	}

	for _, name := range roles {
		role, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return err
		}

		if name == models.RoleAdmin {
			if _, err := model.Sync(ctx, &role, "permissions", ids); err != nil {
				return err
			}
		}

		if nombres, ok := permisosPorRol[name]; ok {
			delRol, err := model.Query[models.Permission]().WhereIn("name", nombres).Pluck[int64](ctx, "id")
			if err != nil {
				return err
			}
			if _, err := model.Sync(ctx, &role, "permissions", delRol); err != nil {
				return err
			}
		}
	}

	return nil
}

// Usuario local de desarrollo: admin@restaurante.com / 123456
func superAdmin(ctx context.Context) error {
	password, err := hash.Make(ctx, "123456")
	if err != nil {
		return err
	}

	user, _, err := model.UpdateOrCreate[models.User](ctx,
		db.Values{"email": "admin@restaurante.com"},
		db.Values{"name": "Super Admin", "username": "admin", "password": password, "activo": true},
	)
	if err != nil {
		return err
	}

	role, err := model.Query[models.Role]().WhereEq("name", models.RoleSuperAdmin).First(ctx)
	if err != nil {
		return err
	}

	_, err = model.Sync(ctx, &user, "roles", []int64{role.ID})
	return err
}

// Usuario local de desarrollo para el acceso por PIN: cajero@restaurante.com / 123456 / PIN 2026
func cajeroDemo(ctx context.Context) error {
	password, err := hash.Make(ctx, "123456")
	if err != nil {
		return err
	}

	user, _, err := model.UpdateOrCreate[models.User](ctx,
		db.Values{"email": "cajero@restaurante.com"},
		db.Values{"name": "Lucía Paredes", "username": "cajero", "password": password, "activo": true},
	)
	if err != nil {
		return err
	}

	if err := model.Update(ctx, &user, db.Values{"pin_hash": models.HashPin(ctx, "2026")}); err != nil {
		return err
	}

	role, err := model.Query[models.Role]().WhereEq("name", models.RoleCajero).First(ctx)
	if err != nil {
		return err
	}

	_, err = model.Sync(ctx, &user, "roles", []int64{role.ID})
	return err
}
