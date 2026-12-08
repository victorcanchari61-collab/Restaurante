package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func userWithRole(t *testing.T, client *laraveltest.Client, role string, permissions ...string) models.User {
	t.Helper()
	ctx := client.Context()

	r, _, err := model.FirstOrCreate[models.Role](ctx, db.Values{"name": role}, nil)
	if err != nil {
		t.Fatal(err)
	}

	ids := []int64{}
	for _, name := range permissions {
		p, _, err := model.FirstOrCreate[models.Permission](ctx, db.Values{"name": name}, nil)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, p.ID)
	}
	if _, err := model.Sync(ctx, &r, "permissions", ids); err != nil {
		t.Fatal(err)
	}

	user := client.Create(factories.User)
	if err := model.Attach(ctx, &user, "roles", r.ID); err != nil {
		t.Fatal(err)
	}

	return user
}

func TestSuperAdminHasEveryPermission(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, models.RoleSuperAdmin)

	if err := models.Can("sucursal.delete")(client.Context(), &user); err != nil {
		t.Fatalf("super admin denied: %v", err)
	}
}

func TestRolesOnlyGrantTheirPermissions(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, models.RoleAdmin, "sucursal.list")

	if err := models.Can("sucursal.list")(client.Context(), &user); err != nil {
		t.Fatalf("expected sucursal.list to be allowed: %v", err)
	}
	if err := models.Can("sucursal.delete")(client.Context(), &user); err == nil {
		t.Fatal("expected sucursal.delete to be denied")
	}
}

func TestInactiveUsersAreDenied(t *testing.T) {
	client := tests.New(t)
	user := userWithRole(t, client, models.RoleSuperAdmin)
	user.Activo = false

	if err := models.Can("sucursal.list")(client.Context(), &user); err == nil {
		t.Fatal("expected inactive user to be denied")
	}
}

func itoa(id int64) string {
	return strconv.FormatInt(id, 10)
}
