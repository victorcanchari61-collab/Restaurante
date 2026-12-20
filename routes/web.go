package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	registro "app/bitacora"
	"app/handlers/abonoanulaciones"
	"app/handlers/abonos"
	"app/handlers/accesos"
	"app/handlers/activobajas"
	"app/handlers/activos"
	"app/handlers/activotraslados"
	"app/handlers/areas"
	"app/handlers/asistencias"
	"app/handlers/auditoriadetalles"
	"app/handlers/auditorias"
	"app/handlers/bancos"
	"app/handlers/bitacora"
	"app/handlers/cadena"
	"app/handlers/cajacierres"
	"app/handlers/cajamovimientos"
	"app/handlers/cajas"
	"app/handlers/calificaciones"
	"app/handlers/carta"
	"app/handlers/cartacopias"
	"app/handlers/cartapedidos"
	"app/handlers/cartaqr"
	"app/handlers/categorias"
	"app/handlers/certificados"
	"app/handlers/checklists"
	"app/handlers/cierrearchivos"
	"app/handlers/cierrescaja"
	"app/handlers/clientes"
	"app/handlers/cobros"
	"app/handlers/cocina"
	"app/handlers/combos"
	"app/handlers/comensales"
	"app/handlers/compraanulaciones"
	"app/handlers/compradetracciones"
	"app/handlers/comprapagos"
	"app/handlers/compraretenciones"
	"app/handlers/compras"
	"app/handlers/comprobantearchivos"
	"app/handlers/comprobanteenvios"
	"app/handlers/comprobantenotas"
	"app/handlers/comprobantes"
	"app/handlers/credencialesgre"
	"app/handlers/cuentaanulaciones"
	"app/handlers/cuentamovimientos"
	"app/handlers/cuentas"
	"app/handlers/cupones"
	"app/handlers/dashboard"
	"app/handlers/depositos"
	"app/handlers/descuentos"
	"app/handlers/detracciones"
	"app/handlers/empleados"
	"app/handlers/encuestas"
	"app/handlers/envios"
	"app/handlers/estaciones"
	"app/handlers/facturacion"
	"app/handlers/flujo"
	"app/handlers/foodcost"
	"app/handlers/foodcostobjetivos"
	"app/handlers/gastoanulaciones"
	"app/handlers/gastos"
	"app/handlers/guiaanulaciones"
	"app/handlers/guiaarchivos"
	"app/handlers/guiaconsultas"
	"app/handlers/guiaenvios"
	"app/handlers/guiarecepciones"
	"app/handlers/guias"
	"app/handlers/horarios"
	"app/handlers/insumos"
	"app/handlers/inventariomovimientos"
	"app/handlers/itemestados"
	"app/handlers/kardex"
	"app/handlers/libros"
	"app/handlers/llevar"
	"app/handlers/logos"
	"app/handlers/lotebajas"
	"app/handlers/lotes"
	"app/handlers/mantenimientoplanes"
	"app/handlers/mantenimientos"
	"app/handlers/medioscobro"
	"app/handlers/mermas"
	"app/handlers/mesaestados"
	"app/handlers/mesajuntas"
	"app/handlers/mesaposiciones"
	"app/handlers/mesaqr"
	"app/handlers/mesas"
	"app/handlers/metas"
	"app/handlers/modificadores"
	"app/handlers/ordencompraanulaciones"
	"app/handlers/ordencompraaprobaciones"
	"app/handlers/ordencompraarchivos"
	"app/handlers/ordencompraenvios"
	"app/handlers/ordencomprarecepciones"
	"app/handlers/ordenescompra"
	"app/handlers/pedidos"
	"app/handlers/permisosusuario"
	"app/handlers/pinsessions"
	"app/handlers/planilla"
	"app/handlers/planillaanulaciones"
	"app/handlers/porcobrar"
	"app/handlers/porcobraranulaciones"
	"app/handlers/porpagar"
	"app/handlers/pos"
	"app/handlers/preparados"
	"app/handlers/producciones"
	"app/handlers/productos"
	"app/handlers/programapuntos"
	"app/handlers/promociones"
	"app/handlers/proveedores"
	"app/handlers/puntoajustes"
	"app/handlers/puntos"
	"app/handlers/qrconfirmaciones"
	"app/handlers/qrhojas"
	"app/handlers/qrrechazos"
	"app/handlers/recetas"
	"app/handlers/repartos"
	"app/handlers/reportes"
	"app/handlers/requerimientoatenciones"
	"app/handlers/requerimientodecisiones"
	"app/handlers/requerimientos"
	"app/handlers/reservacategorias"
	"app/handlers/reservaestados"
	"app/handlers/reservas"
	"app/handlers/roles"
	"app/handlers/series"
	"app/handlers/sessions"
	"app/handlers/solicitudespermiso"
	"app/handlers/solicitudrespuestas"
	"app/handlers/stock"
	"app/handlers/sucursalactiva"
	"app/handlers/sucursales"
	"app/handlers/tomaanulaciones"
	"app/handlers/tomacierres"
	"app/handlers/tomaconteos"
	"app/handlers/tomas"
	"app/handlers/transferencias"
	"app/handlers/trasladoanulaciones"
	"app/handlers/trasladoenvios"
	"app/handlers/trasladorecepciones"
	"app/handlers/traslados"
	"app/handlers/tributos"
	"app/handlers/turnoasignaciones"
	"app/handlers/turnocoberturas"
	"app/handlers/turnocopias"
	"app/handlers/turnos"
	"app/handlers/usuarios"
	"app/handlers/ventas"
	"app/handlers/zonas"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Post("/login/pin", pinsessions.Store).Name("login.pin")
	})

	// La carta QR es pública: el token de la URL es la llave. Los pedidos llevan límite por IP.
	route.Get("/carta/{token}", carta.Show).Name("carta.show")
	route.Post("/carta/{token}/pedidos", cartapedidos.Store).Name("carta.pedidos.store").
		Middleware(middleware.ThrottlePerMinute(models.PedidosQRPorMinuto).WithBucket("carta-qr"))
	route.Get("/mi-pedido/{codigo}", cartapedidos.Show).Name("mi-pedido.show")

	// La encuesta de la visita también es pública: el token firmado del pedido es la llave.
	route.Get("/encuesta/{token}", calificaciones.Show).Name("encuesta.show")
	route.Post("/encuesta/{token}", calificaciones.Store).Name("encuesta.store").
		Middleware(middleware.ThrottlePerMinute(models.EncuestasPorMinuto).WithBucket("encuestas"))

	route.Middleware(auth.Authenticate{}, registro.Registrar{}).Group(func(route *routing.Router) {
		route.Get("/", func(*web.Request) *web.Response {
			return web.RedirectRoute("dashboard")
		})
		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/dashboard/{vista}", dashboard.Vista).Name("dashboard.vista")
		// Cerrar sesión desde una pestaña vieja (token CSRF vencido) debe funcionar igual.
		route.Post("/logout", sessions.Destroy).Name("logout").Without(middleware.ValidateCSRFToken{})
		route.Put("/sucursal-activa", sucursalactiva.Update).Name("sucursal-activa")

		route.Get("/sucursales", sucursales.Index).Name("sucursales.index")
		route.Post("/sucursales", sucursales.Store).Name("sucursales.store")
		route.Put("/sucursales/{sucursal}", sucursales.Update).Name("sucursales.update")
		route.Delete("/sucursales/{sucursal}", sucursales.Destroy).Name("sucursales.destroy")

		route.Get("/usuarios", usuarios.Index).Name("usuarios.index")
		route.Post("/usuarios", usuarios.Store).Name("usuarios.store")
		route.Put("/usuarios/{usuario}", usuarios.Update).Name("usuarios.update")
		route.Delete("/usuarios/{usuario}", usuarios.Destroy).Name("usuarios.destroy")

		route.Get("/roles", roles.Index).Name("roles.index")
		route.Post("/roles", roles.Store).Name("roles.store")
		route.Put("/roles/{role}", roles.Update).Name("roles.update")
		route.Delete("/roles/{role}", roles.Destroy).Name("roles.destroy")

		route.Get("/accesos", accesos.Index).Name("accesos.index")
		route.Put("/accesos/{role}", accesos.Update).Name("accesos.update")
		route.Get("/bitacora", bitacora.Index).Name("bitacora.index")
		route.Put("/roles/{role}/horarios", horarios.Update).Name("horarios.update")
		route.Post("/usuarios/{usuario}/permisos", permisosusuario.Store).Name("permisos-usuario.store")
		route.Delete("/permisos-usuario/{permiso}", permisosusuario.Destroy).Name("permisos-usuario.destroy")
		route.Get("/solicitudes-permiso", solicitudespermiso.Index).Name("solicitudes-permiso.index")
		route.Get("/solicitudes-permiso/create", solicitudespermiso.Create).Name("solicitudes-permiso.create")
		route.Post("/solicitudes-permiso", solicitudespermiso.Store).Name("solicitudes-permiso.store")
		route.Post("/solicitudes-permiso/{solicitud}/respuesta", solicitudrespuestas.Store).Name("solicitudes-permiso.respuesta")

		route.Get("/mesas", mesas.Index).Name("mesas")
		route.Get("/sucursales/{sucursal}/mesas", areas.Index).Name("mesas.index")
		route.Post("/sucursales/{sucursal}/areas", areas.Store).Name("areas.store")
		route.Put("/areas/{area}", areas.Update).Name("areas.update")
		route.Delete("/areas/{area}", areas.Destroy).Name("areas.destroy")
		route.Post("/areas/{area}/mesas", mesas.Store).Name("mesas.store")
		route.Put("/mesas/{mesa}", mesas.Update).Name("mesas.update")
		route.Delete("/mesas/{mesa}", mesas.Destroy).Name("mesas.destroy")
		route.Put("/mesas/{mesa}/estado", mesaestados.Update).Name("mesas.estado")
		route.Put("/mesas/{mesa}/posicion", mesaposiciones.Update).Name("mesas.posicion")
		route.Post("/mesas/{mesa}/juntas", mesajuntas.Store).Name("mesas.juntas.store")
		route.Delete("/mesas/{mesa}/juntas", mesajuntas.Destroy).Name("mesas.juntas.destroy")

		route.Get("/estaciones", estaciones.Index).Name("estaciones.index")
		route.Get("/sucursales/{sucursal}/estaciones", estaciones.Show).Name("estaciones.show")
		route.Post("/sucursales/{sucursal}/estaciones", estaciones.Store).Name("estaciones.store")
		route.Put("/estaciones/{estacion}", estaciones.Update).Name("estaciones.update")
		route.Delete("/estaciones/{estacion}", estaciones.Destroy).Name("estaciones.destroy")
		route.Put("/productos/{producto}/receta", recetas.Update).Name("recetas.update")

		route.Get("/insumos", insumos.Index).Name("insumos.index")
		route.Post("/insumos", insumos.Store).Name("insumos.store")
		route.Put("/insumos/{insumo}", insumos.Update).Name("insumos.update")
		route.Delete("/insumos/{insumo}", insumos.Destroy).Name("insumos.destroy")
		route.Get("/stock", stock.Index).Name("stock")
		route.Get("/sucursales/{sucursal}/stock", stock.Show).Name("stock.show")
		route.Get("/lotes", lotes.Index).Name("lotes")
		route.Get("/sucursales/{sucursal}/lotes", lotes.Show).Name("lotes.show")
		route.Get("/kardex", kardex.Index).Name("kardex")
		route.Get("/sucursales/{sucursal}/kardex", kardex.Show).Name("kardex.show")
		route.Post("/sucursales/{sucursal}/inventario-movimientos", inventariomovimientos.Store).Name("inventario-movimientos.store")
		route.Post("/lotes/{lote}/baja", lotebajas.Store).Name("lote-bajas.store")
		route.Get("/mermas", mermas.Index).Name("mermas")
		route.Get("/sucursales/{sucursal}/mermas", mermas.Show).Name("mermas.show")
		route.Post("/sucursales/{sucursal}/mermas", mermas.Store).Name("mermas.store")
		route.Get("/tomas-inventario", tomas.Index).Name("tomas")
		route.Get("/sucursales/{sucursal}/tomas-inventario", tomas.Show).Name("tomas.show")
		route.Post("/sucursales/{sucursal}/tomas-inventario", tomas.Store).Name("tomas.store")
		route.Get("/tomas-inventario/{toma}", tomaconteos.Show).Name("toma-conteos.show")
		route.Put("/tomas-inventario/{toma}/conteo", tomaconteos.Update).Name("toma-conteos.update")
		route.Post("/tomas-inventario/{toma}/cierre", tomacierres.Store).Name("toma-cierres.store")
		route.Post("/tomas-inventario/{toma}/anulacion", tomaanulaciones.Store).Name("toma-anulaciones.store")
		route.Get("/traslados", traslados.Index).Name("traslados")
		route.Get("/sucursales/{sucursal}/traslados", traslados.Show).Name("traslados.show")
		route.Post("/sucursales/{sucursal}/traslados", traslados.Store).Name("traslados.store")
		route.Post("/traslados/{traslado}/envio", trasladoenvios.Store).Name("traslado-envios.store")
		route.Post("/traslados/{traslado}/recepcion", trasladorecepciones.Store).Name("traslado-recepciones.store")
		route.Post("/traslados/{traslado}/anulacion", trasladoanulaciones.Store).Name("traslado-anulaciones.store")
		route.Get("/produccion", producciones.Index).Name("producciones")
		route.Get("/sucursales/{sucursal}/produccion", producciones.Show).Name("producciones.show")
		route.Post("/sucursales/{sucursal}/produccion", producciones.Store).Name("producciones.store")
		route.Post("/preparados", preparados.Store).Name("preparados.store")
		route.Put("/preparados/{preparado}", preparados.Update).Name("preparados.update")
		route.Delete("/preparados/{preparado}", preparados.Destroy).Name("preparados.destroy")
		route.Get("/guias", guias.Index).Name("guias")
		route.Get("/sucursales/{sucursal}/guias", guias.Show).Name("guias.show")
		route.Post("/sucursales/{sucursal}/guias", guias.Store).Name("guias.store")
		route.Put("/guias/{guia}", guias.Update).Name("guias.update")
		route.Delete("/guias/{guia}", guias.Destroy).Name("guias.destroy")
		route.Post("/guias/{guia}/envio", guiaenvios.Store).Name("guia-envios.store")
		route.Post("/guias/{guia}/consulta", guiaconsultas.Store).Name("guia-consultas.store")
		route.Post("/guias/{guia}/anulacion", guiaanulaciones.Store).Name("guia-anulaciones.store")
		route.Post("/guias/{guia}/recepcion", guiarecepciones.Store).Name("guia-recepciones.store")
		route.Get("/guias/{guia}/archivos/{archivo}", guiaarchivos.Show).Name("guia-archivos.show")

		route.Get("/activos", activos.Index).Name("activos")
		route.Get("/sucursales/{sucursal}/activos", activos.Show).Name("activos.show")
		route.Post("/sucursales/{sucursal}/activos", activos.Store).Name("activos.store")
		route.Put("/activos/{activo}", activos.Update).Name("activos.update")
		route.Delete("/activos/{activo}", activos.Destroy).Name("activos.destroy")
		route.Post("/activos/{activo}/traslado", activotraslados.Store).Name("activo-traslados.store")
		route.Post("/activos/{activo}/baja", activobajas.Store).Name("activo-bajas.store")
		route.Get("/mantenimiento", mantenimientos.Index).Name("mantenimiento")
		route.Get("/sucursales/{sucursal}/mantenimiento", mantenimientos.Show).Name("mantenimiento.show")
		route.Post("/sucursales/{sucursal}/mantenimientos", mantenimientos.Store).Name("mantenimientos.store")
		route.Post("/sucursales/{sucursal}/planes-mantenimiento", mantenimientoplanes.Store).Name("mantenimiento-planes.store")
		route.Put("/planes-mantenimiento/{plan}", mantenimientoplanes.Update).Name("mantenimiento-planes.update")
		route.Delete("/planes-mantenimiento/{plan}", mantenimientoplanes.Destroy).Name("mantenimiento-planes.destroy")

		route.Get("/cuentas-por-pagar", porpagar.Index).Name("por-pagar")
		route.Get("/cuentas-por-cobrar", porcobrar.Index).Name("por-cobrar")
		route.Post("/cuentas-por-cobrar/{cuenta}/abonos", abonos.Store).Name("abonos.store")
		route.Post("/cuentas-por-cobrar/{cuenta}/anulacion", porcobraranulaciones.Store).Name("por-cobrar-anulaciones.store")
		route.Post("/abonos/{abono}/anulacion", abonoanulaciones.Store).Name("abono-anulaciones.store")
		route.Get("/bancos", bancos.Index).Name("bancos.index")
		route.Post("/bancos", bancos.Store).Name("bancos.store")
		route.Put("/bancos/{cuenta}", bancos.Update).Name("bancos.update")
		route.Delete("/bancos/{cuenta}", bancos.Destroy).Name("bancos.destroy")
		route.Post("/bancos/{cuenta}/movimientos", cuentamovimientos.Store).Name("banco-movimientos.store")
		route.Post("/bancos/{cuenta}/depositos", depositos.Store).Name("depositos.store")
		route.Post("/transferencias", transferencias.Store).Name("transferencias.store")
		route.Post("/medios-cobro", medioscobro.Store).Name("medios-cobro.store")
		route.Put("/medios-cobro/{medio}", medioscobro.Update).Name("medios-cobro.update")
		route.Delete("/medios-cobro/{medio}", medioscobro.Destroy).Name("medios-cobro.destroy")
		route.Post("/banco-movimientos/{movimiento}/anulacion", cuentaanulaciones.Store).Name("banco-anulaciones.store")
		route.Get("/flujo", flujo.Index).Name("flujo")

		route.Get("/empleados", empleados.Index).Name("empleados")
		route.Get("/sucursales/{sucursal}/empleados", empleados.Show).Name("empleados.show")
		route.Post("/sucursales/{sucursal}/empleados", empleados.Store).Name("empleados.store")
		route.Put("/empleados/{empleado}", empleados.Update).Name("empleados.update")
		route.Delete("/empleados/{empleado}", empleados.Destroy).Name("empleados.destroy")

		route.Get("/asistencia", asistencias.Index).Name("asistencias")
		route.Get("/sucursales/{sucursal}/asistencia", asistencias.Show).Name("asistencias.show")
		route.Post("/sucursales/{sucursal}/asistencia", asistencias.Store).Name("asistencias.store")
		route.Put("/asistencias/{asistencia}", asistencias.Update).Name("asistencias.update")
		route.Post("/mi-asistencia", asistencias.Propia).Name("mi-asistencia.store")

		route.Get("/planilla", planilla.Index).Name("planilla")
		route.Get("/sucursales/{sucursal}/planilla", planilla.Show).Name("planilla.show")
		route.Post("/sucursales/{sucursal}/planilla", planilla.Store).Name("planilla.store")
		route.Post("/planilla/{pago}/anulacion", planillaanulaciones.Store).Name("planilla-anulaciones.store")

		route.Get("/turnos", turnos.Index).Name("turnos")
		route.Get("/sucursales/{sucursal}/turnos", turnos.Show).Name("turnos.show")
		route.Post("/sucursales/{sucursal}/turnos", turnos.Store).Name("turnos.store")
		route.Put("/turnos/{turno}", turnos.Update).Name("turnos.update")
		route.Delete("/turnos/{turno}", turnos.Destroy).Name("turnos.destroy")
		route.Put("/turnos/{turno}/coberturas", turnocoberturas.Update).Name("turno-coberturas.update")
		route.Put("/sucursales/{sucursal}/turno-asignaciones", turnoasignaciones.Update).Name("turno-asignaciones.update")
		route.Post("/sucursales/{sucursal}/turno-copias", turnocopias.Store).Name("turno-copias.store")

		route.Get("/checklists", checklists.Index).Name("checklists.index")
		route.Post("/checklists", checklists.Store).Name("checklists.store")
		route.Put("/checklists/{checklist}", checklists.Update).Name("checklists.update")
		route.Delete("/checklists/{checklist}", checklists.Destroy).Name("checklists.destroy")
		route.Get("/auditorias", auditorias.Index).Name("auditorias")
		route.Get("/sucursales/{sucursal}/auditorias", auditorias.Show).Name("auditorias.show")
		route.Post("/sucursales/{sucursal}/auditorias", auditorias.Store).Name("auditorias.store")
		route.Get("/auditorias/{registro}", auditoriadetalles.Show).Name("auditoria-detalles.show")
		route.Get("/encuestas", encuestas.Index).Name("encuestas")
		route.Get("/sucursales/{sucursal}/encuestas", encuestas.Show).Name("encuestas.show")

		route.Get("/cadena", cadena.Index).Name("cadena")
		route.Get("/reportes", reportes.Index).Name("reportes")
		route.Get("/sucursales/{sucursal}/reportes", reportes.Show).Name("reportes.show")
		route.Get("/metas", metas.Index).Name("metas")
		route.Get("/sucursales/{sucursal}/metas", metas.Show).Name("metas.show")
		route.Post("/sucursales/{sucursal}/metas", metas.Store).Name("metas.store")
		route.Put("/metas/{meta}", metas.Update).Name("metas.update")
		route.Delete("/metas/{meta}", metas.Destroy).Name("metas.destroy")

		route.Get("/reservas", reservas.Index).Name("reservas")
		route.Get("/sucursales/{sucursal}/reservas", reservas.Show).Name("reservas.show")
		route.Post("/sucursales/{sucursal}/reservas", reservas.Store).Name("reservas.store")
		route.Put("/reservas/{reserva}", reservas.Update).Name("reservas.update")
		route.Delete("/reservas/{reserva}", reservas.Destroy).Name("reservas.destroy")
		route.Put("/reservas/{reserva}/estado", reservaestados.Update).Name("reserva-estados.update")
		route.Post("/reserva-categorias", reservacategorias.Store).Name("reserva-categorias.store")
		route.Put("/reserva-categorias/{categoria}", reservacategorias.Update).Name("reserva-categorias.update")
		route.Delete("/reserva-categorias/{categoria}", reservacategorias.Destroy).Name("reserva-categorias.destroy")

		route.Get("/clientes", clientes.Index).Name("clientes.index")
		route.Post("/clientes", clientes.Store).Name("clientes.store")
		route.Put("/clientes/{cliente}", clientes.Update).Name("clientes.update")
		route.Delete("/clientes/{cliente}", clientes.Destroy).Name("clientes.destroy")

		route.Get("/pedidos/{pedido}/descuentos", descuentos.Show).Name("descuentos.show")
		route.Get("/promociones", promociones.Index).Name("promociones.index")
		route.Post("/promociones", promociones.Store).Name("promociones.store")
		route.Put("/promociones/{promocion}", promociones.Update).Name("promociones.update")
		route.Delete("/promociones/{promocion}", promociones.Destroy).Name("promociones.destroy")
		route.Get("/cupones", cupones.Index).Name("cupones.index")
		route.Post("/cupones", cupones.Store).Name("cupones.store")
		route.Put("/cupones/{cupon}", cupones.Update).Name("cupones.update")
		route.Delete("/cupones/{cupon}", cupones.Destroy).Name("cupones.destroy")
		route.Get("/puntos", puntos.Index).Name("puntos.index")
		route.Put("/puntos/programa", programapuntos.Update).Name("programa-puntos.update")
		route.Post("/clientes/{cliente}/puntos", puntoajustes.Store).Name("punto-ajustes.store")
		route.Get("/proveedores", proveedores.Index).Name("proveedores.index")
		route.Post("/proveedores", proveedores.Store).Name("proveedores.store")
		route.Put("/proveedores/{proveedor}", proveedores.Update).Name("proveedores.update")
		route.Delete("/proveedores/{proveedor}", proveedores.Destroy).Name("proveedores.destroy")

		route.Get("/gastos", gastos.Index).Name("gastos")
		route.Get("/sucursales/{sucursal}/gastos", gastos.Show).Name("gastos.show")
		route.Post("/sucursales/{sucursal}/gastos", gastos.Store).Name("gastos.store")
		route.Post("/gastos/{gasto}/anulacion", gastoanulaciones.Store).Name("gasto-anulaciones.store")

		route.Get("/compras", compras.Index).Name("compras")
		route.Get("/sucursales/{sucursal}/compras", compras.Show).Name("compras.show")
		route.Post("/sucursales/{sucursal}/compras", compras.Store).Name("compras.store")
		route.Post("/compras/{compra}/pagos", comprapagos.Store).Name("compra-pagos.store")
		route.Post("/compras/{compra}/anulacion", compraanulaciones.Store).Name("compra-anulaciones.store")
		route.Post("/compras/{compra}/detraccion", compradetracciones.Store).Name("compra-detracciones.store")
		route.Post("/compras/{compra}/retencion", compraretenciones.Store).Name("compra-retenciones.store")
		route.Get("/ordenes-compra", ordenescompra.Index).Name("ordenes-compra")
		route.Post("/ordenes-compra", ordenescompra.Store).Name("ordenes-compra.store")
		route.Put("/ordenes-compra/{orden}", ordenescompra.Update).Name("ordenes-compra.update")
		route.Delete("/ordenes-compra/{orden}", ordenescompra.Destroy).Name("ordenes-compra.destroy")
		route.Get("/ordenes-compra/{orden}/pdf", ordencompraarchivos.Show).Name("orden-compra-archivos.show")
		route.Post("/ordenes-compra/{orden}/aprobacion", ordencompraaprobaciones.Store).Name("orden-compra-aprobaciones.store")
		route.Post("/ordenes-compra/{orden}/envio", ordencompraenvios.Store).Name("orden-compra-envios.store")
		route.Post("/ordenes-compra/{orden}/recepciones", ordencomprarecepciones.Store).Name("orden-compra-recepciones.store")
		route.Post("/ordenes-compra/{orden}/anulacion", ordencompraanulaciones.Store).Name("orden-compra-anulaciones.store")

		route.Get("/requerimientos", requerimientos.Index).Name("requerimientos")
		route.Get("/sucursales/{sucursal}/requerimientos", requerimientos.Show).Name("requerimientos.show")
		route.Post("/sucursales/{sucursal}/requerimientos", requerimientos.Store).Name("requerimientos.store")
		route.Post("/requerimientos/{requerimiento}/decision", requerimientodecisiones.Store).Name("requerimiento-decisiones.store")
		route.Post("/requerimientos/{requerimiento}/atencion", requerimientoatenciones.Store).Name("requerimiento-atenciones.store")

		route.Get("/productos", productos.Index).Name("productos.index")
		route.Get("/sucursales/{sucursal}/productos", productos.Show).Name("productos.show")
		route.Post("/sucursales/{sucursal}/productos", productos.Store).Name("productos.store")
		route.Put("/productos/{producto}", productos.Update).Name("productos.update")
		route.Delete("/productos/{producto}", productos.Destroy).Name("productos.destroy")
		route.Put("/productos/{producto}/combo", combos.Update).Name("combos.update")
		route.Post("/sucursales/{sucursal}/modificadores", modificadores.Store).Name("modificadores.store")
		route.Put("/modificadores/{modificador}", modificadores.Update).Name("modificadores.update")
		route.Delete("/modificadores/{modificador}", modificadores.Destroy).Name("modificadores.destroy")
		route.Post("/sucursales/{sucursal}/carta-copia", cartacopias.Store).Name("carta-copias.store")
		route.Post("/sucursales/{sucursal}/categorias", categorias.Store).Name("categorias.store")
		route.Put("/categorias/{categoria}", categorias.Update).Name("categorias.update")
		route.Delete("/categorias/{categoria}", categorias.Destroy).Name("categorias.destroy")
		route.Get("/costo-por-plato", foodcost.Index).Name("foodcost")
		route.Get("/sucursales/{sucursal}/costo-por-plato", foodcost.Show).Name("foodcost.show")
		route.Put("/sucursales/{sucursal}/food-cost-objetivo", foodcostobjetivos.Update).Name("foodcost-objetivo.update")

		route.Get("/pos", pos.Index).Name("pos")
		route.Get("/sucursales/{sucursal}/pedidos", pedidos.Index).Name("pedidos.index")
		route.Post("/mesas/{mesa}/pedidos", pedidos.Store).Name("pedidos.store")
		route.Get("/pedidos/{pedido}", pedidos.Show).Name("pedidos.show")
		route.Delete("/pedidos/{pedido}", pedidos.Destroy).Name("pedidos.destroy")
		route.Post("/pedidos/{pedido}/envios", envios.Store).Name("envios.store")
		route.Post("/pedidos/{pedido}/cuenta", cuentas.Store).Name("cuentas.store")
		route.Put("/pedidos/{pedido}/comensales", comensales.Update).Name("comensales.update")
		route.Post("/pedidos/{pedido}/cobro", cobros.Store).Name("cobros.store")
		route.Post("/pedidos-qr/{pedidoqr}/confirmacion", qrconfirmaciones.Store).Name("qr-confirmaciones.store")
		route.Post("/pedidos-qr/{pedidoqr}/rechazo", qrrechazos.Store).Name("qr-rechazos.store")
		route.Get("/carta-qr", cartaqr.Index).Name("carta-qr")
		route.Get("/sucursales/{sucursal}/carta-qr", cartaqr.Show).Name("carta-qr.show")
		route.Put("/sucursales/{sucursal}/carta-qr", cartaqr.Update).Name("carta-qr.update")
		route.Get("/sucursales/{sucursal}/carta-qr/hoja", qrhojas.Show).Name("carta-qr.hoja")
		route.Post("/mesas/{mesa}/qr", mesaqr.Store).Name("mesa-qr.store")
		route.Put("/mesas/{mesa}/qr", mesaqr.Update).Name("mesa-qr.update")

		route.Get("/delivery", repartos.Index).Name("delivery")
		route.Get("/sucursales/{sucursal}/delivery", repartos.Show).Name("delivery.show")
		route.Put("/pedidos/{pedido}/reparto", repartos.Update).Name("repartos.update")
		route.Get("/zonas", zonas.Index).Name("zonas")
		route.Get("/sucursales/{sucursal}/zonas", zonas.Show).Name("zonas.show")
		route.Post("/sucursales/{sucursal}/zonas", zonas.Store).Name("zonas.store")
		route.Put("/zonas/{zona}", zonas.Update).Name("zonas.update")
		route.Delete("/zonas/{zona}", zonas.Destroy).Name("zonas.destroy")
		route.Get("/llevar", llevar.Index).Name("llevar")
		route.Get("/sucursales/{sucursal}/llevar", llevar.Show).Name("llevar.show")
		route.Post("/sucursales/{sucursal}/llevar", llevar.Store).Name("llevar.store")

		route.Get("/ventas", ventas.Index).Name("ventas")
		route.Get("/sucursales/{sucursal}/ventas", ventas.Show).Name("ventas.show")

		route.Get("/cocina", cocina.Index).Name("cocina")
		route.Get("/sucursales/{sucursal}/cocina", cocina.Show).Name("cocina.show")
		route.Put("/pedido-items/estado", itemestados.Update).Name("itemestados.update")

		route.Get("/caja", cajas.Index).Name("caja")
		route.Get("/sucursales/{sucursal}/caja", cajas.Show).Name("cajas.show")
		route.Post("/sucursales/{sucursal}/caja", cajas.Store).Name("cajas.store")
		route.Post("/cajas/{caja}/movimientos", cajamovimientos.Store).Name("cajamovimientos.store")
		route.Post("/cajas/{caja}/cierre", cajacierres.Store).Name("cajacierres.store")
		route.Get("/cajas/{caja}/cierre", cajacierres.Show).Name("cajacierres.show")
		route.Get("/cajas/{caja}/cierre/archivos/{archivo}", cierrearchivos.Show).Name("cierre-archivos.show")
		route.Get("/cierres-caja", cierrescaja.Index).Name("cierres-caja")
		route.Get("/sucursales/{sucursal}/cierres-caja", cierrescaja.Show).Name("cierres-caja.show")

		route.Get("/comprobantes", comprobantes.Index).Name("comprobantes")
		route.Get("/sucursales/{sucursal}/comprobantes", comprobantes.Show).Name("comprobantes.show")
		route.Post("/comprobantes/{comprobante}/envio", comprobanteenvios.Store).Name("comprobanteenvios.store")
		route.Post("/comprobantes/{comprobante}/notas", comprobantenotas.Store).Name("comprobantenotas.store")
		route.Get("/notas", comprobantenotas.Index).Name("notas")
		route.Get("/sucursales/{sucursal}/notas", comprobantenotas.Show).Name("notas.show")
		route.Get("/comprobantes/{comprobante}/archivos/{archivo}", comprobantearchivos.Show).Name("comprobantearchivos.show")

		route.Get("/facturacion", facturacion.Show).Name("facturacion.show")
		route.Put("/facturacion", facturacion.Update).Name("facturacion.update")
		route.Post("/facturacion/certificado", certificados.Store).Name("certificados.store")
		route.Post("/facturacion/logo", logos.Store).Name("logos.store")
		route.Delete("/facturacion/logo", logos.Destroy).Name("logos.destroy")
		route.Post("/sucursales/{sucursal}/series", series.Store).Name("series.store")
		route.Delete("/series/{serie}", series.Destroy).Name("series.destroy")
		route.Put("/facturacion/tributos", tributos.Update).Name("tributos.update")
		route.Put("/facturacion/gre", credencialesgre.Update).Name("credenciales-gre.update")
		route.Post("/detracciones", detracciones.Store).Name("detracciones.store")
		route.Put("/detracciones/{detraccion}", detracciones.Update).Name("detracciones.update")
		route.Delete("/detracciones/{detraccion}", detracciones.Destroy).Name("detracciones.destroy")

		route.Get("/libros", libros.Index).Name("libros.index")
		route.Get("/libros/{libro}", libros.Show).Name("libros.show")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
