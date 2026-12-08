package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func rolLlamado(t *testing.T, client *laraveltest.Client, nombre string) models.Role {
	t.Helper()
	role, _, err := model.FirstOrCreate[models.Role](client.Context(), db.Values{"name": nombre}, nil)
	if err != nil {
		t.Fatal(err)
	}

	return role
}

func nuevoUsuario(roles ...int64) map[string]any {
	return map[string]any{
		"name": "Rosa Quispe", "email": "Rosa@Restaurante.pe", "username": "rquispe",
		"password": "secreto1", "pin": "4321", "activo": true, "roles": roles,
	}
}

func TestUsuariosRequirePermission(t *testing.T) {
	client := tests.New(t)
	mesero := userWithRole(t, client, models.RoleMesero)

	client.ActingAs(&mesero).Get("/usuarios").AssertForbidden()
	client.ActingAs(&mesero).Get("/roles").AssertForbidden()
	client.ActingAs(&mesero).Get("/accesos").AssertForbidden()
	client.ActingAs(&mesero).GetJSON("/api/usuarios").AssertForbidden()
}

func TestUsuariosSeCreanYEditan(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "user.list", "user.create", "user.edit")
	mesero := rolLlamado(t, client, models.RoleMesero)
	api := client.ActingAs(&admin)

	client.ActingAs(&admin).Get("/usuarios").AssertOK().AssertInertia("Usuarios/Index")

	api.PostJSON("/api/usuarios", map[string]any{"activo": true}).
		AssertUnprocessable().
		AssertInvalid("name", "email", "password", "roles")

	api.PostJSON("/api/usuarios", nuevoUsuario(mesero.ID)).
		AssertCreated().
		AssertJSONPath("data.email", "rosa@restaurante.pe").
		AssertJSONPath("data.tiene_pin", true).
		AssertJSONPath("data.roles.0.name", models.RoleMesero)

	creado, err := model.Query[models.User]().WhereEq("email", "rosa@restaurante.pe").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("secreto1", creado.Password) {
		t.Fatal("la contraseña no quedó guardada con hash")
	}

	api.PostJSON("/api/usuarios", nuevoUsuario(mesero.ID)).AssertUnprocessable().AssertInvalid("email", "username")

	mismoPin := nuevoUsuario(mesero.ID)
	mismoPin["email"], mismoPin["username"] = "otra@restaurante.pe", nil
	api.PostJSON("/api/usuarios", mismoPin).AssertUnprocessable().AssertInvalid("pin")

	// Sin contraseña ni PIN nuevos se conservan los de antes.
	editado := nuevoUsuario(mesero.ID)
	delete(editado, "password")
	delete(editado, "pin")
	editado["name"] = "Rosa Q."
	api.PutJSON("/api/usuarios/"+itoa(creado.ID), editado).AssertOK().AssertJSONPath("data.tiene_pin", true)
	client.AssertDatabaseHas("users", db.Values{"id": creado.ID, "name": "Rosa Q.", "password": creado.Password})

	editado["quitar_pin"] = true
	api.PutJSON("/api/usuarios/"+itoa(creado.ID), editado).AssertOK().AssertJSONPath("data.tiene_pin", false)
}

func TestSoloSuperAdminManejaSuperAdmins(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "user.list", "user.create", "user.edit", "user.delete")
	jefe := userWithRole(t, client, models.RoleSuperAdmin)
	super := rolLlamado(t, client, models.RoleSuperAdmin)
	api := client.ActingAs(&admin)

	api.PostJSON("/api/usuarios", nuevoUsuario(super.ID)).AssertUnprocessable().AssertInvalid("roles")
	api.PutJSON("/api/usuarios/"+itoa(jefe.ID), nuevoUsuario(super.ID)).AssertForbidden()
	api.DeleteJSON("/api/usuarios/" + itoa(jefe.ID)).AssertForbidden()

	client.ActingAs(&jefe).PostJSON("/api/usuarios", nuevoUsuario(super.ID)).AssertCreated()
}

func TestUsuariosNoSeEliminanASiMismosNiConHistorial(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "user.delete", "user.edit")
	otro := client.Create(factories.User)
	api := client.ActingAs(&admin)

	api.DeleteJSON("/api/usuarios/" + itoa(admin.ID)).AssertUnprocessable().AssertInvalid("usuario")

	propio := map[string]any{
		"name": admin.Name, "email": admin.Email, "activo": false,
		"roles": []int64{rolLlamado(t, client, models.RoleAdmin).ID},
	}
	api.PutJSON("/api/usuarios/"+itoa(admin.ID), propio).AssertUnprocessable().AssertInvalid("activo")

	sucursal := client.Create(factories.Sucursal)
	if err := db.Table("cajas").Insert(client.Context(), db.Values{
		"sucursal_id": sucursal.ID, "user_id": otro.ID, "estado": "abierta", "monto_inicial": 0,
	}); err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON("/api/usuarios/" + itoa(otro.ID)).AssertUnprocessable().AssertInvalid("usuario")

	libre := client.Create(factories.User)
	api.DeleteJSON("/api/usuarios/" + itoa(libre.ID)).AssertNoContent()
	client.AssertDatabaseMissing("users", db.Values{"id": libre.ID})
}

func TestRolesDelSistemaSeProtegen(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "role.list", "role.create", "role.edit", "role.delete")
	api := client.ActingAs(&admin)

	client.ActingAs(&admin).Get("/roles").AssertOK().AssertInertia("Roles/Index")

	api.PostJSON("/api/roles", map[string]any{"name": "admin"}).AssertUnprocessable().AssertInvalid("name")
	api.PostJSON("/api/roles", map[string]any{"name": "Supervisor", "descripcion": "Revisa el salón"}).
		AssertCreated().
		AssertJSONPath("data.name", "Supervisor")

	sistema := rolLlamado(t, client, models.RoleAdmin)
	api.PutJSON("/api/roles/"+itoa(sistema.ID), map[string]any{"name": "Jefe"}).AssertUnprocessable().AssertInvalid("name")
	api.PutJSON("/api/roles/"+itoa(sistema.ID), map[string]any{"name": models.RoleAdmin, "descripcion": "Todo"}).AssertOK()
	api.DeleteJSON("/api/roles/" + itoa(sistema.ID)).AssertUnprocessable().AssertInvalid("role")

	supervisor := rolLlamado(t, client, "Supervisor")
	usuario := client.Create(factories.User)
	if err := model.Attach(client.Context(), &usuario, "roles", supervisor.ID); err != nil {
		t.Fatal(err)
	}
	api.DeleteJSON("/api/roles/" + itoa(supervisor.ID)).AssertUnprocessable().AssertInvalid("role")

	vacio := rolLlamado(t, client, "Temporal")
	api.DeleteJSON("/api/roles/" + itoa(vacio.ID)).AssertNoContent()
	client.AssertDatabaseMissing("roles", db.Values{"id": vacio.ID})
}

func TestAccesosGuardanLosPermisosDelRol(t *testing.T) {
	client := tests.New(t)
	admin := userWithRole(t, client, models.RoleAdmin, "acceso.list", "acceso.edit", "mesa.list", "mesa.edit")
	mesero := rolLlamado(t, client, models.RoleMesero)
	super := rolLlamado(t, client, models.RoleSuperAdmin)
	api := client.ActingAs(&admin)

	client.ActingAs(&admin).Get("/accesos").AssertOK().AssertInertia("Accesos/Index")
	api.GetJSON("/api/accesos").AssertOK().AssertJSONPath("catalogo.0.clave", "pedido")

	api.PutJSON("/api/accesos/"+itoa(mesero.ID), map[string]any{"permisos": []string{"mesa.volar"}}).
		AssertUnprocessable().
		AssertInvalid("permisos")
	api.PutJSON("/api/accesos/"+itoa(mesero.ID), map[string]any{"permisos": []string{"sucursal.delete"}}).
		AssertUnprocessable().
		AssertInvalid("permisos")
	api.PutJSON("/api/accesos/"+itoa(super.ID), map[string]any{"permisos": []string{"mesa.list"}}).
		AssertUnprocessable()

	api.PutJSON("/api/accesos/"+itoa(mesero.ID), map[string]any{"permisos": []string{"mesa.list", "mesa.edit"}}).
		AssertOK().
		AssertJSONCount("data.permissions", 2)

	usuario := client.Create(factories.User)
	if err := model.Attach(client.Context(), &usuario, "roles", mesero.ID); err != nil {
		t.Fatal(err)
	}
	if err := models.Can("mesa.edit")(client.Context(), &usuario); err != nil {
		t.Fatalf("el mesero debió recibir mesa.edit: %v", err)
	}
}
