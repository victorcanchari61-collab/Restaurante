package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_07_023809_create_sucursales_table", Run: createSucursalesTable},
	{Name: "2026_12_07_023814_add_sucursal_to_users_table", Run: addSucursalToUsersTable},
	{Name: "2026_12_07_023818_create_roles_table", Run: createRolesTable},
	{Name: "2026_12_07_023823_create_permissions_table", Run: createPermissionsTable},
	{Name: "2026_12_07_023828_create_permission_role_table", Run: createPermissionRoleTable},
	{Name: "2026_12_07_023833_create_role_user_table", Run: createRoleUserTable},
	{Name: "2026_12_08_052131_add_pin_to_users_table", Run: addPinToUsersTable},
	{Name: "2026_12_08_053248_create_api_tokens_table", Run: createApiTokensTable},
}
