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
}

var permissions = []string{
	"user.list", "user.create", "user.edit", "user.delete",
	"role.list", "role.create", "role.edit", "role.delete",
	"permission.list", "permission.create", "permission.edit", "permission.delete",
	"sucursal.list", "sucursal.create", "sucursal.edit", "sucursal.delete",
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
