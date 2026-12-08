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
	{Name: "2026_12_08_143935_create_areas_table", Run: createAreasTable},
	{Name: "2026_12_08_143941_create_mesas_table", Run: createMesasTable},
	{Name: "2026_12_08_152318_create_estaciones_table", Run: createEstacionesTable},
	{Name: "2026_12_08_152324_create_categorias_table", Run: createCategoriasTable},
	{Name: "2026_12_08_152329_create_productos_table", Run: createProductosTable},
	{Name: "2026_12_08_154607_create_pedidos_table", Run: createPedidosTable},
	{Name: "2026_12_08_154612_create_pedido_items_table", Run: createPedidoItemsTable},
	{Name: "2026_12_08_161843_add_unida_a_to_mesas_table", Run: addUnidaAToMesasTable},
	{Name: "2026_12_08_162544_add_comensales_to_pedidos_table", Run: addComensalesToPedidosTable},
	{Name: "2026_12_08_183544_create_cajas_table", Run: createCajasTable},
	{Name: "2026_12_08_183552_create_caja_movimientos_table", Run: createCajaMovimientosTable},
	{Name: "2026_12_08_183559_create_pagos_table", Run: createPagosTable},
	{Name: "2026_12_08_183607_add_cobro_to_pedidos_table", Run: addCobroToPedidosTable},
	{Name: "2026_12_08_195914_create_emisores_table", Run: createEmisoresTable},
	{Name: "2026_12_08_195918_create_series_table", Run: createSeriesTable},
	{Name: "2026_12_08_195923_create_comprobantes_table", Run: createComprobantesTable},
	{Name: "2026_12_08_195928_create_comprobante_lineas_table", Run: createComprobanteLineasTable},
}
