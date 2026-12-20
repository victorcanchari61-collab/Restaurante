package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	registro "app/bitacora"
	"app/envivo"
	"app/handlers/api/abonoanulaciones"
	"app/handlers/api/abonos"
	"app/handlers/api/accesos"
	"app/handlers/api/activobajas"
	"app/handlers/api/activos"
	"app/handlers/api/activotraslados"
	"app/handlers/api/alertas"
	"app/handlers/api/areas"
	"app/handlers/api/asistencias"
	"app/handlers/api/auditorias"
	"app/handlers/api/bancos"
	"app/handlers/api/bitacora"
	"app/handlers/api/cadena"
	"app/handlers/api/cajacierres"
	"app/handlers/api/cajamovimientos"
	"app/handlers/api/cajas"
	"app/handlers/api/cartacopias"
	"app/handlers/api/cartaqr"
	"app/handlers/api/categorias"
	"app/handlers/api/certificados"
	"app/handlers/api/checklists"
	"app/handlers/api/checklistshoy"
	"app/handlers/api/cierrescaja"
	"app/handlers/api/clientes"
	"app/handlers/api/cobros"
	"app/handlers/api/cocina"
	"app/handlers/api/combos"
	"app/handlers/api/comensales"
	"app/handlers/api/compraanulaciones"
	"app/handlers/api/compradetracciones"
	"app/handlers/api/comprapagos"
	"app/handlers/api/compraretenciones"
	"app/handlers/api/compras"
	"app/handlers/api/comprobanteenvios"
	"app/handlers/api/comprobantenotas"
	"app/handlers/api/comprobantes"
	"app/handlers/api/credencialesgre"
	"app/handlers/api/cuentas"
	"app/handlers/api/cupones"
	"app/handlers/api/detracciones"
	"app/handlers/api/empleados"
	"app/handlers/api/encuestaenlaces"
	"app/handlers/api/encuestas"
	"app/handlers/api/envios"
	"app/handlers/api/estaciones"
	"app/handlers/api/facturacion"
	"app/handlers/api/flujo"
	"app/handlers/api/foodcost"
	"app/handlers/api/foodcostobjetivos"
	"app/handlers/api/gastoanulaciones"
	"app/handlers/api/gastos"
	"app/handlers/api/guiaanulaciones"
	"app/handlers/api/guiaconsultas"
	"app/handlers/api/guiaenvios"
	"app/handlers/api/guiarecepciones"
	"app/handlers/api/guias"
	"app/handlers/api/horarios"
	"app/handlers/api/insumos"
	"app/handlers/api/inventariomovimientos"
	"app/handlers/api/itemestados"
	"app/handlers/api/libros"
	"app/handlers/api/llevar"
	"app/handlers/api/logos"
	"app/handlers/api/lotebajas"
	"app/handlers/api/lotes"
	"app/handlers/api/mantenimientoplanes"
	"app/handlers/api/mantenimientos"
	"app/handlers/api/me"
	"app/handlers/api/medioscobro"
	"app/handlers/api/mermareportes"
	"app/handlers/api/mermas"
	"app/handlers/api/mesaestados"
	"app/handlers/api/mesajuntas"
	"app/handlers/api/mesaposiciones"
	"app/handlers/api/mesaqr"
	"app/handlers/api/mesas"
	"app/handlers/api/metaavances"
	"app/handlers/api/metas"
	"app/handlers/api/modificadores"
	"app/handlers/api/ordencompraanulaciones"
	"app/handlers/api/ordencompraaprobaciones"
	"app/handlers/api/ordencompraenvios"
	"app/handlers/api/ordencomprarecepciones"
	"app/handlers/api/ordenescompra"
	"app/handlers/api/pedidos"
	"app/handlers/api/pedidosqr"
	"app/handlers/api/permisosusuario"
	"app/handlers/api/pintokens"
	"app/handlers/api/planilla"
	"app/handlers/api/planillaanulaciones"
	"app/handlers/api/porcobrar"
	"app/handlers/api/porcobraranulaciones"
	"app/handlers/api/porpagar"
	"app/handlers/api/preparados"
	"app/handlers/api/producciones"
	"app/handlers/api/productos"
	"app/handlers/api/promociones"
	"app/handlers/api/proveedores"
	"app/handlers/api/puntos"
	"app/handlers/api/qrconfirmaciones"
	"app/handlers/api/qrrechazos"
	"app/handlers/api/recetas"
	"app/handlers/api/repartos"
	"app/handlers/api/reportes"
	"app/handlers/api/requerimientoatenciones"
	"app/handlers/api/requerimientodecisiones"
	"app/handlers/api/requerimientos"
	"app/handlers/api/reservacategorias"
	"app/handlers/api/reservaestados"
	"app/handlers/api/reservas"
	"app/handlers/api/roles"
	"app/handlers/api/salones"
	"app/handlers/api/series"
	"app/handlers/api/solicitudespermiso"
	"app/handlers/api/solicitudrespuestas"
	"app/handlers/api/stock"
	"app/handlers/api/sucursales"
	"app/handlers/api/tokens"
	"app/handlers/api/tomaanulaciones"
	"app/handlers/api/tomacierres"
	"app/handlers/api/tomaconteos"
	"app/handlers/api/tomas"
	"app/handlers/api/trasladoanulaciones"
	"app/handlers/api/trasladoenvios"
	"app/handlers/api/trasladorecepciones"
	"app/handlers/api/traslados"
	"app/handlers/api/tributos"
	"app/handlers/api/turnoasignaciones"
	"app/handlers/api/turnocoberturas"
	"app/handlers/api/turnocopias"
	"app/handlers/api/turnos"
	"app/handlers/api/usuarios"
	"app/handlers/api/ventas"
	"app/handlers/api/zonas"
	"app/handlers/apitokens"
	"app/handlers/cierrearchivos"
	"app/handlers/comprobantearchivos"
	"app/handlers/descuentos"
	"app/handlers/guiaarchivos"
	"app/handlers/ordencompraarchivos"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Post("/login", tokens.Store).Name("api.login")
	route.Post("/login/pin", pintokens.Store).Name("api.login.pin")

	// Avisos en vivo: la app se suscribe al canal privado con su token, como la web con su sesión.
	// Va fuera de la bitácora: suscribirse no cambia nada.
	canales := &routing.Channels{}
	Channels(canales)
	conToken := route.Middleware(auth.Via(apitokens.User))
	conToken.Get("/envivo", envivo.Mostrar(cfg)).Name("api.envivo")
	conToken.Post("/broadcasting/auth", canales.Authorize).Name("api.broadcasting.auth")

	route.Middleware(auth.Via(apitokens.User), registro.Registrar{}).Group(func(route *routing.Router) {
		route.Post("/logout", tokens.Destroy).Name("api.logout")
		route.Get("/me", me.Show).Name("api.me")
		route.Get("/alertas", alertas.Index).Name("api.alertas.index")

		route.Get("/sucursales", sucursales.Index).Name("api.sucursales.index")
		route.Post("/sucursales", sucursales.Store).Name("api.sucursales.store")
		route.Get("/sucursales/{sucursal}", sucursales.Show).Name("api.sucursales.show")
		route.Put("/sucursales/{sucursal}", sucursales.Update).Name("api.sucursales.update")
		route.Delete("/sucursales/{sucursal}", sucursales.Destroy).Name("api.sucursales.destroy")

		route.Get("/usuarios", usuarios.Index).Name("api.usuarios.index")
		route.Post("/usuarios", usuarios.Store).Name("api.usuarios.store")
		route.Put("/usuarios/{usuario}", usuarios.Update).Name("api.usuarios.update")
		route.Delete("/usuarios/{usuario}", usuarios.Destroy).Name("api.usuarios.destroy")

		route.Get("/roles", roles.Index).Name("api.roles.index")
		route.Post("/roles", roles.Store).Name("api.roles.store")
		route.Put("/roles/{role}", roles.Update).Name("api.roles.update")
		route.Delete("/roles/{role}", roles.Destroy).Name("api.roles.destroy")

		route.Get("/accesos", accesos.Index).Name("api.accesos.index")
		route.Put("/accesos/{role}", accesos.Update).Name("api.accesos.update")
		route.Get("/bitacora", bitacora.Index).Name("api.bitacora.index")
		route.Put("/roles/{role}/horarios", horarios.Update).Name("api.horarios.update")
		route.Post("/usuarios/{usuario}/permisos", permisosusuario.Store).Name("api.permisos-usuario.store")
		route.Delete("/permisos-usuario/{permiso}", permisosusuario.Destroy).Name("api.permisos-usuario.destroy")
		route.Get("/solicitudes-permiso/create", solicitudespermiso.Create).Name("api.solicitudes-permiso.create")
		route.Post("/solicitudes-permiso", solicitudespermiso.Store).Name("api.solicitudes-permiso.store")
		route.Post("/solicitudes-permiso/{solicitud}/respuesta", solicitudrespuestas.Store).Name("api.solicitudes-permiso.respuesta")

		route.Get("/sucursales/{sucursal}/areas", areas.Index).Name("api.areas.index")
		route.Post("/sucursales/{sucursal}/areas", areas.Store).Name("api.areas.store")
		route.Put("/areas/{area}", areas.Update).Name("api.areas.update")
		route.Delete("/areas/{area}", areas.Destroy).Name("api.areas.destroy")
		route.Post("/areas/{area}/mesas", mesas.Store).Name("api.mesas.store")
		route.Put("/mesas/{mesa}", mesas.Update).Name("api.mesas.update")
		route.Delete("/mesas/{mesa}", mesas.Destroy).Name("api.mesas.destroy")
		route.Put("/mesas/{mesa}/estado", mesaestados.Update).Name("api.mesas.estado")
		route.Put("/mesas/{mesa}/posicion", mesaposiciones.Update).Name("api.mesas.posicion")
		route.Post("/mesas/{mesa}/juntas", mesajuntas.Store).Name("api.mesas.juntas.store")
		route.Delete("/mesas/{mesa}/juntas", mesajuntas.Destroy).Name("api.mesas.juntas.destroy")

		route.Get("/sucursales/{sucursal}/estaciones", estaciones.Index).Name("api.estaciones.index")
		route.Post("/sucursales/{sucursal}/estaciones", estaciones.Store).Name("api.estaciones.store")
		route.Put("/estaciones/{estacion}", estaciones.Update).Name("api.estaciones.update")
		route.Delete("/estaciones/{estacion}", estaciones.Destroy).Name("api.estaciones.destroy")
		route.Put("/productos/{producto}/receta", recetas.Update).Name("api.recetas.update")

		route.Get("/insumos", insumos.Index).Name("api.insumos.index")
		route.Post("/insumos", insumos.Store).Name("api.insumos.store")
		route.Put("/insumos/{insumo}", insumos.Update).Name("api.insumos.update")
		route.Delete("/insumos/{insumo}", insumos.Destroy).Name("api.insumos.destroy")
		route.Get("/sucursales/{sucursal}/stock", stock.Index).Name("api.stock.index")
		route.Get("/sucursales/{sucursal}/inventario-movimientos", inventariomovimientos.Index).Name("api.inventario-movimientos.index")
		route.Post("/sucursales/{sucursal}/inventario-movimientos", inventariomovimientos.Store).Name("api.inventario-movimientos.store")
		route.Get("/sucursales/{sucursal}/lotes", lotes.Index).Name("api.lotes.index")
		route.Post("/lotes/{lote}/baja", lotebajas.Store).Name("api.lote-bajas.store")
		route.Get("/sucursales/{sucursal}/mermas", mermas.Index).Name("api.mermas.index")
		route.Post("/sucursales/{sucursal}/mermas", mermas.Store).Name("api.mermas.store")
		route.Get("/mermas/reporte", mermareportes.Index).Name("api.merma-reportes.index")
		route.Get("/sucursales/{sucursal}/tomas-inventario", tomas.Index).Name("api.tomas.index")
		route.Post("/sucursales/{sucursal}/tomas-inventario", tomas.Store).Name("api.tomas.store")
		route.Get("/tomas-inventario/{toma}", tomaconteos.Show).Name("api.toma-conteos.show")
		route.Put("/tomas-inventario/{toma}/conteo", tomaconteos.Update).Name("api.toma-conteos.update")
		route.Post("/tomas-inventario/{toma}/cierre", tomacierres.Store).Name("api.toma-cierres.store")
		route.Post("/tomas-inventario/{toma}/anulacion", tomaanulaciones.Store).Name("api.toma-anulaciones.store")
		route.Get("/sucursales/{sucursal}/traslados", traslados.Index).Name("api.traslados.index")
		route.Post("/sucursales/{sucursal}/traslados", traslados.Store).Name("api.traslados.store")
		route.Get("/traslados/{traslado}", traslados.Show).Name("api.traslados.show")
		route.Post("/traslados/{traslado}/envio", trasladoenvios.Store).Name("api.traslado-envios.store")
		route.Post("/traslados/{traslado}/recepcion", trasladorecepciones.Store).Name("api.traslado-recepciones.store")
		route.Post("/traslados/{traslado}/anulacion", trasladoanulaciones.Store).Name("api.traslado-anulaciones.store")
		route.Get("/preparados", preparados.Index).Name("api.preparados.index")
		route.Post("/preparados", preparados.Store).Name("api.preparados.store")
		route.Put("/preparados/{preparado}", preparados.Update).Name("api.preparados.update")
		route.Delete("/preparados/{preparado}", preparados.Destroy).Name("api.preparados.destroy")
		route.Get("/sucursales/{sucursal}/produccion", producciones.Index).Name("api.producciones.index")
		route.Post("/sucursales/{sucursal}/produccion", producciones.Store).Name("api.producciones.store")
		route.Get("/produccion/{produccion}", producciones.Show).Name("api.producciones.show")

		route.Get("/sucursales/{sucursal}/activos", activos.Index).Name("api.activos.index")
		route.Post("/sucursales/{sucursal}/activos", activos.Store).Name("api.activos.store")
		route.Get("/activos/{activo}", activos.Show).Name("api.activos.show")
		route.Put("/activos/{activo}", activos.Update).Name("api.activos.update")
		route.Delete("/activos/{activo}", activos.Destroy).Name("api.activos.destroy")
		route.Post("/activos/{activo}/traslado", activotraslados.Store).Name("api.activo-traslados.store")
		route.Get("/sucursales/{sucursal}/guias", guias.Index).Name("api.guias.index")
		route.Post("/sucursales/{sucursal}/guias", guias.Store).Name("api.guias.store")
		route.Get("/guias/{guia}", guias.Show).Name("api.guias.show")
		route.Put("/guias/{guia}", guias.Update).Name("api.guias.update")
		route.Delete("/guias/{guia}", guias.Destroy).Name("api.guias.destroy")
		route.Post("/guias/{guia}/envio", guiaenvios.Store).Name("api.guia-envios.store")
		route.Post("/guias/{guia}/consulta", guiaconsultas.Store).Name("api.guia-consultas.store")
		route.Post("/guias/{guia}/anulacion", guiaanulaciones.Store).Name("api.guia-anulaciones.store")
		route.Post("/guias/{guia}/recepcion", guiarecepciones.Store).Name("api.guia-recepciones.store")
		route.Get("/guias/{guia}/archivos/{archivo}", guiaarchivos.Show).Name("api.guia-archivos.show")
		route.Post("/activos/{activo}/baja", activobajas.Store).Name("api.activo-bajas.store")
		route.Get("/sucursales/{sucursal}/planes-mantenimiento", mantenimientoplanes.Index).Name("api.mantenimiento-planes.index")
		route.Post("/sucursales/{sucursal}/planes-mantenimiento", mantenimientoplanes.Store).Name("api.mantenimiento-planes.store")
		route.Get("/planes-mantenimiento/{plan}", mantenimientoplanes.Show).Name("api.mantenimiento-planes.show")
		route.Put("/planes-mantenimiento/{plan}", mantenimientoplanes.Update).Name("api.mantenimiento-planes.update")
		route.Delete("/planes-mantenimiento/{plan}", mantenimientoplanes.Destroy).Name("api.mantenimiento-planes.destroy")
		route.Get("/sucursales/{sucursal}/mantenimientos", mantenimientos.Index).Name("api.mantenimientos.index")
		route.Post("/sucursales/{sucursal}/mantenimientos", mantenimientos.Store).Name("api.mantenimientos.store")

		route.Get("/cuentas-por-pagar", porpagar.Index).Name("api.por-pagar")
		route.Get("/cuentas-por-cobrar", porcobrar.Index).Name("api.por-cobrar.index")
		route.Get("/cuentas-por-cobrar/{cuenta}", porcobrar.Show).Name("api.por-cobrar.show")
		route.Post("/cuentas-por-cobrar/{cuenta}/abonos", abonos.Store).Name("api.abonos.store")
		route.Post("/cuentas-por-cobrar/{cuenta}/anulacion", porcobraranulaciones.Store).Name("api.por-cobrar-anulaciones.store")
		route.Post("/abonos/{abono}/anulacion", abonoanulaciones.Store).Name("api.abono-anulaciones.store")
		route.Get("/bancos", bancos.Index).Name("api.bancos.index")
		route.Post("/bancos", bancos.Store).Name("api.bancos.store")
		route.Put("/bancos/{cuenta}", bancos.Update).Name("api.bancos.update")
		route.Delete("/bancos/{cuenta}", bancos.Destroy).Name("api.bancos.destroy")
		route.Get("/bancos/{cuenta}/movimientos", bancos.Movimientos).Name("api.banco-movimientos.index")
		route.Post("/bancos/{cuenta}/movimientos", bancos.Movimiento).Name("api.banco-movimientos.store")
		route.Post("/bancos/{cuenta}/depositos", bancos.Deposito).Name("api.depositos.store")
		route.Post("/transferencias", bancos.Transferencia).Name("api.transferencias.store")
		route.Get("/medios-cobro", medioscobro.Index).Name("api.medios-cobro.index")
		route.Post("/medios-cobro", medioscobro.Store).Name("api.medios-cobro.store")
		route.Put("/medios-cobro/{medio}", medioscobro.Update).Name("api.medios-cobro.update")
		route.Delete("/medios-cobro/{medio}", medioscobro.Destroy).Name("api.medios-cobro.destroy")
		route.Post("/banco-movimientos/{movimiento}/anulacion", bancos.Anulacion).Name("api.banco-anulaciones.store")
		route.Get("/flujo", flujo.Index).Name("api.flujo")

		route.Get("/sucursales/{sucursal}/empleados", empleados.Index).Name("api.empleados.index")
		route.Post("/sucursales/{sucursal}/empleados", empleados.Store).Name("api.empleados.store")
		route.Put("/empleados/{empleado}", empleados.Update).Name("api.empleados.update")
		route.Delete("/empleados/{empleado}", empleados.Destroy).Name("api.empleados.destroy")

		route.Get("/sucursales/{sucursal}/asistencia", asistencias.Index).Name("api.asistencias.index")
		route.Post("/sucursales/{sucursal}/asistencia", asistencias.Store).Name("api.asistencias.store")
		route.Put("/asistencias/{asistencia}", asistencias.Update).Name("api.asistencias.update")
		route.Post("/mi-asistencia", asistencias.Propia).Name("api.mi-asistencia.store")

		route.Get("/sucursales/{sucursal}/planilla", planilla.Index).Name("api.planilla.index")
		route.Post("/sucursales/{sucursal}/planilla", planilla.Store).Name("api.planilla.store")
		route.Post("/planilla/{pago}/anulacion", planillaanulaciones.Store).Name("api.planilla-anulaciones.store")

		route.Get("/sucursales/{sucursal}/turnos", turnos.Index).Name("api.turnos.index")
		route.Post("/sucursales/{sucursal}/turnos", turnos.Store).Name("api.turnos.store")
		route.Put("/turnos/{turno}", turnos.Update).Name("api.turnos.update")
		route.Delete("/turnos/{turno}", turnos.Destroy).Name("api.turnos.destroy")
		route.Put("/turnos/{turno}/coberturas", turnocoberturas.Update).Name("api.turno-coberturas.update")
		route.Get("/sucursales/{sucursal}/turno-asignaciones", turnoasignaciones.Index).Name("api.turno-asignaciones.index")
		route.Put("/sucursales/{sucursal}/turno-asignaciones", turnoasignaciones.Update).Name("api.turno-asignaciones.update")
		route.Post("/sucursales/{sucursal}/turno-copias", turnocopias.Store).Name("api.turno-copias.store")

		route.Get("/checklists", checklists.Index).Name("api.checklists.index")
		route.Post("/checklists", checklists.Store).Name("api.checklists.store")
		route.Put("/checklists/{checklist}", checklists.Update).Name("api.checklists.update")
		route.Delete("/checklists/{checklist}", checklists.Destroy).Name("api.checklists.destroy")
		route.Get("/sucursales/{sucursal}/checklists-hoy", checklistshoy.Index).Name("api.checklists-hoy.index")
		route.Get("/sucursales/{sucursal}/auditorias", auditorias.Index).Name("api.auditorias.index")
		route.Post("/sucursales/{sucursal}/auditorias", auditorias.Store).Name("api.auditorias.store")
		route.Get("/auditorias/{registro}", auditorias.Show).Name("api.auditorias.show")
		route.Get("/sucursales/{sucursal}/encuestas", encuestas.Index).Name("api.encuestas.index")
		route.Get("/pedidos/{pedido}/encuesta", encuestaenlaces.Show).Name("api.encuesta-enlaces.show")

		route.Get("/cadena", cadena.Index).Name("api.cadena.index")
		route.Get("/sucursales/{sucursal}/reportes", reportes.Show).Name("api.reportes.show")
		route.Get("/sucursales/{sucursal}/metas", metas.Index).Name("api.metas.index")
		route.Post("/sucursales/{sucursal}/metas", metas.Store).Name("api.metas.store")
		route.Put("/metas/{meta}", metas.Update).Name("api.metas.update")
		route.Delete("/metas/{meta}", metas.Destroy).Name("api.metas.destroy")
		route.Get("/sucursales/{sucursal}/avance-metas", metaavances.Show).Name("api.meta-avances.show")
		route.Get("/avance-metas", metaavances.Index).Name("api.meta-avances.index")

		route.Get("/sucursales/{sucursal}/reservas", reservas.Index).Name("api.reservas.index")
		route.Post("/sucursales/{sucursal}/reservas", reservas.Store).Name("api.reservas.store")
		route.Put("/reservas/{reserva}", reservas.Update).Name("api.reservas.update")
		route.Delete("/reservas/{reserva}", reservas.Destroy).Name("api.reservas.destroy")
		route.Put("/reservas/{reserva}/estado", reservaestados.Update).Name("api.reserva-estados.update")
		route.Get("/sucursales/{sucursal}/salones", salones.Index).Name("api.salones.index")
		route.Get("/sucursales/{sucursal}/reserva-categorias", reservacategorias.Index).Name("api.reserva-categorias.index")
		route.Post("/reserva-categorias", reservacategorias.Store).Name("api.reserva-categorias.store")
		route.Put("/reserva-categorias/{categoria}", reservacategorias.Update).Name("api.reserva-categorias.update")
		route.Delete("/reserva-categorias/{categoria}", reservacategorias.Destroy).Name("api.reserva-categorias.destroy")

		route.Get("/clientes", clientes.Index).Name("api.clientes.index")
		route.Post("/clientes", clientes.Store).Name("api.clientes.store")
		route.Put("/clientes/{cliente}", clientes.Update).Name("api.clientes.update")
		route.Delete("/clientes/{cliente}", clientes.Destroy).Name("api.clientes.destroy")

		route.Get("/pedidos/{pedido}/descuentos", descuentos.Show).Name("api.descuentos.show")
		route.Get("/promociones", promociones.Index).Name("api.promociones.index")
		route.Post("/promociones", promociones.Store).Name("api.promociones.store")
		route.Put("/promociones/{promocion}", promociones.Update).Name("api.promociones.update")
		route.Delete("/promociones/{promocion}", promociones.Destroy).Name("api.promociones.destroy")
		route.Get("/cupones", cupones.Index).Name("api.cupones.index")
		route.Post("/cupones", cupones.Store).Name("api.cupones.store")
		route.Put("/cupones/{cupon}", cupones.Update).Name("api.cupones.update")
		route.Delete("/cupones/{cupon}", cupones.Destroy).Name("api.cupones.destroy")
		route.Get("/puntos", puntos.Index).Name("api.puntos.index")
		route.Put("/puntos/programa", puntos.Programa).Name("api.programa-puntos.update")
		route.Post("/clientes/{cliente}/puntos", puntos.Ajuste).Name("api.punto-ajustes.store")
		route.Get("/proveedores", proveedores.Index).Name("api.proveedores.index")
		route.Post("/proveedores", proveedores.Store).Name("api.proveedores.store")
		route.Put("/proveedores/{proveedor}", proveedores.Update).Name("api.proveedores.update")
		route.Delete("/proveedores/{proveedor}", proveedores.Destroy).Name("api.proveedores.destroy")

		route.Get("/sucursales/{sucursal}/gastos", gastos.Index).Name("api.gastos.index")
		route.Post("/sucursales/{sucursal}/gastos", gastos.Store).Name("api.gastos.store")
		route.Post("/gastos/{gasto}/anulacion", gastoanulaciones.Store).Name("api.gasto-anulaciones.store")

		route.Get("/sucursales/{sucursal}/compras", compras.Index).Name("api.compras.index")
		route.Post("/sucursales/{sucursal}/compras", compras.Store).Name("api.compras.store")
		route.Get("/compras/{compra}", compras.Show).Name("api.compras.show")
		route.Post("/compras/{compra}/pagos", comprapagos.Store).Name("api.compra-pagos.store")
		route.Post("/compras/{compra}/anulacion", compraanulaciones.Store).Name("api.compra-anulaciones.store")
		route.Post("/compras/{compra}/detraccion", compradetracciones.Store).Name("api.compra-detracciones.store")
		route.Post("/compras/{compra}/retencion", compraretenciones.Store).Name("api.compra-retenciones.store")
		route.Get("/ordenes-compra", ordenescompra.Index).Name("api.ordenes-compra.index")
		route.Post("/ordenes-compra", ordenescompra.Store).Name("api.ordenes-compra.store")
		route.Get("/ordenes-compra/{orden}", ordenescompra.Show).Name("api.ordenes-compra.show")
		route.Put("/ordenes-compra/{orden}", ordenescompra.Update).Name("api.ordenes-compra.update")
		route.Delete("/ordenes-compra/{orden}", ordenescompra.Destroy).Name("api.ordenes-compra.destroy")
		route.Get("/ordenes-compra/{orden}/pdf", ordencompraarchivos.Show).Name("api.orden-compra-archivos.show")
		route.Post("/ordenes-compra/{orden}/aprobacion", ordencompraaprobaciones.Store).Name("api.orden-compra-aprobaciones.store")
		route.Post("/ordenes-compra/{orden}/envio", ordencompraenvios.Store).Name("api.orden-compra-envios.store")
		route.Post("/ordenes-compra/{orden}/recepciones", ordencomprarecepciones.Store).Name("api.orden-compra-recepciones.store")
		route.Post("/ordenes-compra/{orden}/anulacion", ordencompraanulaciones.Store).Name("api.orden-compra-anulaciones.store")

		route.Get("/sucursales/{sucursal}/requerimientos", requerimientos.Index).Name("api.requerimientos.index")
		route.Post("/sucursales/{sucursal}/requerimientos", requerimientos.Store).Name("api.requerimientos.store")
		route.Post("/requerimientos/{requerimiento}/decision", requerimientodecisiones.Store).Name("api.requerimiento-decisiones.store")
		route.Post("/requerimientos/{requerimiento}/atencion", requerimientoatenciones.Store).Name("api.requerimiento-atenciones.store")

		route.Get("/sucursales/{sucursal}/categorias", categorias.Index).Name("api.categorias.index")
		route.Post("/sucursales/{sucursal}/categorias", categorias.Store).Name("api.categorias.store")
		route.Put("/categorias/{categoria}", categorias.Update).Name("api.categorias.update")
		route.Delete("/categorias/{categoria}", categorias.Destroy).Name("api.categorias.destroy")

		route.Get("/sucursales/{sucursal}/productos", productos.Index).Name("api.productos.index")
		route.Post("/sucursales/{sucursal}/productos", productos.Store).Name("api.productos.store")
		route.Post("/sucursales/{sucursal}/carta-copia", cartacopias.Store).Name("api.carta-copias.store")
		route.Get("/productos/{producto}", productos.Show).Name("api.productos.show")
		route.Put("/productos/{producto}", productos.Update).Name("api.productos.update")
		route.Delete("/productos/{producto}", productos.Destroy).Name("api.productos.destroy")
		route.Put("/productos/{producto}/combo", combos.Update).Name("api.combos.update")
		route.Get("/sucursales/{sucursal}/modificadores", modificadores.Index).Name("api.modificadores.index")
		route.Post("/sucursales/{sucursal}/modificadores", modificadores.Store).Name("api.modificadores.store")
		route.Get("/modificadores/{modificador}", modificadores.Show).Name("api.modificadores.show")
		route.Put("/modificadores/{modificador}", modificadores.Update).Name("api.modificadores.update")
		route.Delete("/modificadores/{modificador}", modificadores.Destroy).Name("api.modificadores.destroy")

		route.Get("/sucursales/{sucursal}/costo-por-plato", foodcost.Index).Name("api.foodcost.index")
		route.Get("/sucursales/{sucursal}/costo-por-plato/{producto}", foodcost.Show).Name("api.foodcost.show")
		route.Put("/sucursales/{sucursal}/food-cost-objetivo", foodcostobjetivos.Update).Name("api.foodcost-objetivo.update")

		route.Get("/sucursales/{sucursal}/pedidos", pedidos.Index).Name("api.pedidos.index")
		route.Post("/mesas/{mesa}/pedidos", pedidos.Store).Name("api.pedidos.store")
		route.Get("/pedidos/{pedido}", pedidos.Show).Name("api.pedidos.show")
		route.Delete("/pedidos/{pedido}", pedidos.Destroy).Name("api.pedidos.destroy")
		route.Post("/pedidos/{pedido}/envios", envios.Store).Name("api.envios.store")
		route.Get("/sucursales/{sucursal}/pedidos-qr", pedidosqr.Index).Name("api.pedidos-qr.index")
		route.Post("/pedidos-qr/{pedidoqr}/confirmacion", qrconfirmaciones.Store).Name("api.qr-confirmaciones.store")
		route.Post("/pedidos-qr/{pedidoqr}/rechazo", qrrechazos.Store).Name("api.qr-rechazos.store")
		route.Get("/sucursales/{sucursal}/carta-qr", cartaqr.Show).Name("api.carta-qr.show")
		route.Put("/sucursales/{sucursal}/carta-qr", cartaqr.Update).Name("api.carta-qr.update")
		route.Post("/mesas/{mesa}/qr", mesaqr.Store).Name("api.mesa-qr.store")
		route.Put("/mesas/{mesa}/qr", mesaqr.Update).Name("api.mesa-qr.update")
		route.Post("/pedidos/{pedido}/cuenta", cuentas.Store).Name("api.cuentas.store")
		route.Put("/pedidos/{pedido}/comensales", comensales.Update).Name("api.comensales.update")
		route.Post("/pedidos/{pedido}/cobro", cobros.Store).Name("api.cobros.store")
		route.Get("/sucursales/{sucursal}/cocina", cocina.Index).Name("api.cocina.index")
		route.Get("/sucursales/{sucursal}/delivery", repartos.Index).Name("api.delivery.index")
		route.Put("/pedidos/{pedido}/reparto", repartos.Update).Name("api.repartos.update")
		route.Get("/sucursales/{sucursal}/zonas", zonas.Index).Name("api.zonas.index")
		route.Post("/sucursales/{sucursal}/zonas", zonas.Store).Name("api.zonas.store")
		route.Put("/zonas/{zona}", zonas.Update).Name("api.zonas.update")
		route.Delete("/zonas/{zona}", zonas.Destroy).Name("api.zonas.destroy")
		route.Get("/sucursales/{sucursal}/llevar", llevar.Index).Name("api.llevar.index")
		route.Post("/sucursales/{sucursal}/llevar", llevar.Store).Name("api.llevar.store")
		route.Get("/sucursales/{sucursal}/ventas", ventas.Index).Name("api.ventas.index")
		route.Put("/pedido-items/estado", itemestados.Update).Name("api.itemestados.update")

		route.Get("/sucursales/{sucursal}/caja", cajas.Show).Name("api.cajas.show")
		route.Post("/sucursales/{sucursal}/caja", cajas.Store).Name("api.cajas.store")
		route.Post("/cajas/{caja}/movimientos", cajamovimientos.Store).Name("api.cajamovimientos.store")
		route.Post("/cajas/{caja}/cierre", cajacierres.Store).Name("api.cajacierres.store")
		route.Get("/cajas/{caja}/cierre", cajacierres.Show).Name("api.cajacierres.show")
		route.Get("/cajas/{caja}/cierre/archivos/{archivo}", cierrearchivos.Show).Name("api.cierre-archivos.show")
		route.Get("/sucursales/{sucursal}/cierres-caja", cierrescaja.Index).Name("api.cierres-caja.index")

		route.Get("/sucursales/{sucursal}/comprobantes", comprobantes.Index).Name("api.comprobantes.index")
		route.Get("/comprobantes/{comprobante}", comprobantes.Show).Name("api.comprobantes.show")
		route.Post("/comprobantes/{comprobante}/envio", comprobanteenvios.Store).Name("api.comprobanteenvios.store")
		route.Post("/comprobantes/{comprobante}/notas", comprobantenotas.Store).Name("api.comprobantenotas.store")
		route.Get("/sucursales/{sucursal}/notas", comprobantenotas.Index).Name("api.comprobantenotas.index")
		route.Get("/comprobantes/{comprobante}/archivos/{archivo}", comprobantearchivos.Show).Name("api.comprobantearchivos.show")

		route.Get("/facturacion", facturacion.Show).Name("api.facturacion.show")
		route.Put("/facturacion", facturacion.Update).Name("api.facturacion.update")
		route.Post("/facturacion/certificado", certificados.Store).Name("api.certificados.store")
		route.Post("/facturacion/logo", logos.Store).Name("api.logos.store")
		route.Delete("/facturacion/logo", logos.Destroy).Name("api.logos.destroy")
		route.Post("/sucursales/{sucursal}/series", series.Store).Name("api.series.store")
		route.Delete("/series/{serie}", series.Destroy).Name("api.series.destroy")
		route.Put("/facturacion/tributos", tributos.Update).Name("api.tributos.update")
		route.Put("/facturacion/gre", credencialesgre.Update).Name("api.credenciales-gre.update")
		route.Get("/detracciones", detracciones.Index).Name("api.detracciones.index")
		route.Post("/detracciones", detracciones.Store).Name("api.detracciones.store")
		route.Put("/detracciones/{detraccion}", detracciones.Update).Name("api.detracciones.update")
		route.Delete("/detracciones/{detraccion}", detracciones.Destroy).Name("api.detracciones.destroy")

		route.Get("/libros/{libro}", libros.Show).Name("api.libros.show")
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
