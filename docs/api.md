# API REST — Restaurante

Base: `http://restaurante.test/api` (local). Todas las peticiones y respuestas son JSON.
Envía siempre `Accept: application/json`.

## Autenticación

La app inicia sesión y recibe un **token**. En las demás peticiones lo envía así:

```
Authorization: Bearer <token>
```

El token no vence. Se invalida al cerrar sesión, o si el usuario se desactiva o se elimina.
Cada dispositivo tiene su propio token (`device_name`).

| Método | Ruta | Cuerpo | Respuesta |
|---|---|---|---|
| POST | `/login` | `email`, `password`, `device_name` | `201` con `token`, `user` y `permissions` |
| POST | `/login/pin` | `pin` (4 dígitos), `device_name` | `201`, igual que `/login` |
| POST | `/logout` | — | `204`; revoca el token usado |
| GET | `/me` | — | `200` con `user` y `permissions` |

Ejemplo de respuesta de `/login`:

```json
{
  "token": "Q2F5ZW5uZS4uLg...",
  "token_type": "Bearer",
  "user": { "id": 1, "name": "Super Admin", "email": "admin@restaurante.com", "sucursal_id": null, "activo": true },
  "permissions": ["sucursal.list", "sucursal.create", "..."]
}
```

Usa `permissions` para mostrar u ocultar opciones del menú. El servidor vuelve a verificar
cada permiso de todas formas.

Tras 5 intentos fallidos por minuto, el login responde `422` con
"Demasiados intentos" en el campo `email` (o en `pin`).

## Avisos en vivo

Cada `POST`, `PUT`, `PATCH` o `DELETE` que sale bien (por la web o por esta API) publica un aviso por WebSocket (Reverb, protocolo Pusher). Así las pantallas abiertas se actualizan sin recargar, por ejemplo la cocina cuando entra un plato.

- Canal privado `cambios` (en Pusher, `private-cambios`), evento `cambio`.
- `GET /api/envivo` (con token) dice cómo conectarse: `{ data: { activo, clave, esquema, puerto, canal, evento } }`. El host es el mismo de la API; con `activo: false` (los avisos no salen por Reverb) la app consulta cada cierto tiempo.
- La app se autoriza en el canal con `POST /api/broadcasting/auth` (cabecera `Authorization: Bearer …`, cuerpo `{ "socket_id": "…", "channel_name": "private-cambios" }`), que responde `{ "auth": "…" }` para el mensaje `pusher:subscribe`. La web usa `/broadcasting/auth` con su sesión.
- Cuerpo: `{ "modulo": "pedidos", "sucursal_id": 1 }`. `modulo` es la primera parte de la ruta (sin `/api` ni `/sucursales/{id}`); `sucursal_id` es `null` si la ruta no lleva sucursal.
- El aviso no trae datos: al recibirlo, la app vuelve a pedir lo que muestra (con sus permisos). Si `sucursal_id` es de otra sucursal, lo ignora.
- La pestaña que hizo el cambio no recibe su propio aviso (cabecera `X-Socket-ID`).
- Sin conexión al WebSocket, la app puede seguir consultando cada cierto tiempo.

## Alertas

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/alertas` | — (cada alerta pide el suyo) | `200`, `{ data: [alerta] }` |

Lo que necesita atención en las sucursales del usuario (solo la suya si tiene una fija; si no, todas las activas), primero las críticas. La web trae la misma lista en el prop compartido `alertas` (la campana de arriba).

```json
{
  "tipo": "lotes_vencidos", "severidad": "critica", "titulo": "Lotes vencidos",
  "detalle": "2 lotes vencidos con stock", "cantidad": 2,
  "link": "/sucursales/1/lotes", "sucursal_id": 1, "sucursal": "Centro"
}
```

- `severidad`: `critica`, `advertencia` o `info`. `link` es la pantalla web que lo resuelve. `sucursal_id` y `sucursal` son `null` en lo que es de toda la empresa.
- Hay una alerta por tipo y sucursal, solo si su `cantidad` es mayor que 0.

| `tipo` | Severidad | Cuándo | Permiso |
|---|---|---|---|
| `stock_bajo` | advertencia | Insumos activos con `stock_minimo` > 0 cuyo stock en la sucursal es igual o menor (sin stock cuenta como 0) | `stock.list` |
| `lotes_vencidos` | critica | Lotes con cantidad cuyo `vence_en` ya pasó | `stock.list` |
| `lotes_por_vencer` | advertencia | Lotes con cantidad que vencen hoy o en los próximos 3 días | `stock.list` |
| `caja_sin_cerrar` | critica | Caja `abierta` desde antes de hoy | `caja.list` |
| `por_cobrar_vencidas` | advertencia | Cuentas por cobrar `pendiente` con `vence_en` pasado | `porcobrar.list` |
| `por_pagar_vencidas` | critica | Compras al crédito con saldo y `vence_en` pasado | `porpagar.list` |
| `por_pagar_por_vencer` | advertencia | Compras al crédito con saldo que vencen hoy o en los próximos 3 días | `porpagar.list` |
| `requerimientos` | info | Requerimientos en el paso que el usuario resuelve (`pendiente` con `requerimiento.revisar`, `por_aprobar` con `requerimiento.aprobar`, `aprobado` con `requerimiento.atender`) | esos |
| `toma_en_curso` | advertencia | Tomas de inventario `en_curso` empezadas hace más de 24 horas | `toma.list` |
| `comprobantes_pendientes` | advertencia | Comprobantes `pendiente`, `error` o `enviando` hace más de 2 minutos | `comprobante.list` |
| `comprobantes_rechazados` | critica | Comprobantes `rechazado` emitidos en los últimos 7 días | `comprobante.list` |
| `guias_pendientes` | advertencia | Guías de remisión `pendiente`, `error`, `enviada` (SUNAT no responde el ticket) o `enviando` hace más de 2 minutos | `guia.list` |
| `guias_rechazadas` | critica | Guías de remisión `rechazada` emitidas en los últimos 7 días | `guia.list` |
| `certificado` | advertencia / critica | Certificado digital que vence en 30 días o menos / ya vencido (sin sucursal) | `facturacion.config` |
| `mantenimiento_vencido` | critica | Planes de mantenimiento activos, de bienes que no están de baja, con `proxima_en` pasada | `mantenimiento.list` |
| `mantenimiento_por_vencer` | advertencia | Planes de mantenimiento activos que tocan hoy o en los próximos 3 días | `mantenimiento.list` |
| `pedidos_qr` | advertencia | Pedidos de la carta QR `pendiente` (esperan que el mozo los confirme o rechace); `link` al salón | `pedido.create` |
| `encuestas_bajas` | advertencia | Encuestas de clientes con puntaje 2 o menos en los últimos 3 días; `link` a la lista filtrada | `encuesta.list` |

## Sucursales

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales` | `sucursal.list` | `200` `{ "data": [ ... ] }` |
| GET | `/sucursales/{id}` | `sucursal.list` | `200` `{ "data": { ... } }` |
| POST | `/sucursales` | `sucursal.create` | `201` `{ "data": { ... } }` |
| PUT | `/sucursales/{id}` | `sucursal.edit` | `200` `{ "data": { ... } }` |
| DELETE | `/sucursales/{id}` | `sucursal.delete` | `204` |

Campos: `nombre` (obligatorio), `direccion` (obligatorio), `ubigeo` (6 dígitos, opcional), `codigo_establecimiento` (código de establecimiento anexo en SUNAT, 4 dígitos; `0000` es el domicilio fiscal; opcional), `telefono`, `horarios`,
`impuesto` (obligatorio, de 0 a 100, enviado como texto, por ejemplo `"18.00"`) y `activo` (booleano).
La sucursal trae además `food_cost_objetivo` (35.00 al crearla), que se cambia aparte (ver [Costo por plato](#costo-por-plato-food-cost)), y `carta_pedidos` (si su carta QR recibe pedidos, ver [Carta QR](#carta-qr-y-pedidos-desde-la-mesa)).

## Usuarios, roles y accesos

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/usuarios` | `user.list` | `200` `{ "data": [ ...usuario con "roles" y "sucursal" ] }` |
| POST | `/usuarios` | `user.create` | `201` `{ "data": { ... } }` |
| PUT | `/usuarios/{id}` | `user.edit` | `200` `{ "data": { ... } }` |
| DELETE | `/usuarios/{id}` | `user.delete` | `204`; `422` si es uno mismo o ya registró pedidos, cobros o cajas (desactívalo) |
| GET | `/roles` | `role.list` | `200`, cada rol con `permissions` y `users_count` |
| POST | `/roles` | `role.create` | `201` |
| PUT | `/roles/{id}` | `role.edit` | `200` |
| DELETE | `/roles/{id}` | `role.delete` | `204`; `422` si es del sistema o tiene usuarios |
| GET | `/accesos` | `acceso.list` | `200` `{ "data": roles, "catalogo", "acciones", "horarios", "usuarios", "sueltos", "vigentes", "solicitudes" }` |
| PUT | `/accesos/{rolId}` | `acceso.edit` | `200`, el rol con sus `permissions` |
| PUT | `/roles/{rolId}/horarios` | `acceso.edit` | `200` `{ "data": [ { "permiso", "role_id", "desde", "hasta" } ] }` |
| POST | `/usuarios/{id}/permisos` | `acceso.edit` | `201` `{ "data": [ ...permisos dados ] }` |
| DELETE | `/permisos-usuario/{id}` | `acceso.edit` | `200` `{ "data": { ..., "revocado": true } }` |
| GET | `/solicitudes-permiso/create` | cualquiera | `200` `{ "catalogo", "acciones", "tiene": [...] }` |
| POST | `/solicitudes-permiso` | cualquiera | `201` `{ "data": solicitud }` |
| POST | `/solicitudes-permiso/{id}/respuesta` | `acceso.edit` | `200` `{ "data": solicitud }` |

Usuario: `name`, `email` (únicos), `username` (opcional, único), `password` (obligatoria al crear,
6 a 72 caracteres; al editar, omitirla la conserva), `pin` (opcional, 4 dígitos, único; omitirlo lo
conserva), `quitar_pin` (booleano), `sucursal_id` (`null` = toda la cadena), `activo` y `roles`
(lista de ids, al menos uno). La respuesta trae `tiene_pin`, nunca el PIN ni la contraseña.
Solo un Super Admin asigna el rol Super Admin o modifica a otro Super Admin (`403`/`422`), y nadie
se desactiva a sí mismo.

Rol: `name` (único) y `descripcion`. Los roles del sistema (Super Admin, Admin, Cajero, Cocinero,
Mesero) no se renombran ni se eliminan.

Accesos: el cuerpo es `{ "permisos": ["mesa.list", "mesa.edit", ...] }` y reemplaza todos los
permisos del rol. Cada permiso es `pantalla.accion` y debe existir en el `catalogo`, que lista
cada pantalla (`clave`, `nombre`, `modulo`) con las `acciones` que admite. Nadie puede dar un
permiso que él mismo no tiene (`422`). Super Admin tiene todos y no se configura.

Horarios: `{ "horarios": [ { "permiso": "caja.abrir", "desde": "07:00", "hasta": "23:00" } ] }`
reemplaza los horarios del rol (`desde` o `hasta` pueden faltar, no ambos; hora de Perú). Fuera
del horario el rol no tiene ese permiso. Solo para permisos que el rol ya tiene.

Permisos por persona: `{ "permisos": [...], "alcance": "una_vez" | "temporal" | "permanente",
"expira_en": "2026-12-09T18:00:00-05:00", "motivo": "..." }`. Suman a los del rol, nunca quitan.
`una_vez` se gasta solo cuando la operación sale bien (un `422` no lo gasta); `temporal` exige
`expira_en` futuro. Revocar no borra: queda en el historial.

Solicitudes: el usuario pide `{ "permiso": "mesa.delete", "motivo": "..." }`; si ya hay una
pendiente del mismo permiso se devuelve esa. Responder: `{ "aprobada": true, "alcance": "una_vez",
"expira_en": ..., "respuesta": "..." }` (al aprobar se le da el permiso) o `{ "aprobada": false,
"respuesta": "..." }`. Una solicitud ya resuelta da `422`.

## Bitácora de auditoría

Cada `POST`, `PUT`, `PATCH` o `DELETE` que sale bien (por la web o por esta API) queda anotado en la
bitácora: quién, cuándo, en qué sucursal, qué módulo y acción, por qué ruta y con qué datos. También
se anotan los intentos sin permiso (`403`). No se anotan las lecturas (`GET`), los errores de
validación (`422`) ni otros errores, ni el inicio o cierre de sesión ni elegir la sucursal activa.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/bitacora` | `bitacora.list` | `200`, `{ data: [registro], filtros, limite }` |

Filtros en la URL, todos opcionales:

- `desde` y `hasta` (`AAAA-MM-DD`, hora de Perú). Por defecto, los últimos 7 días.
- `usuario_id`, `sucursal_id`, `modulo` (por ejemplo `gastos`, `cajas`, `cuentas-por-cobrar`) y
  `accion` (`crear`, `editar`, `eliminar`, `anular`, `cerrar`, `cobrar`, `dar de baja`, ...).

Quien tiene sucursal fija solo ve lo de su sucursal. Vienen hasta `limite` (1000) registros, del más
nuevo al más antiguo, cada uno con `user` y `sucursal`:

```json
{
  "id": 81, "user_id": 3, "sucursal_id": 1, "modulo": "gastos", "accion": "anular",
  "ruta": "api.gasto-anulaciones.store", "metodo": "POST", "uri": "/api/gastos/{gasto}/anulacion",
  "path": "/api/gastos/12/anulacion", "parametros": { "gasto": "12" },
  "entrada": { "motivo": "Registrado dos veces" }, "canal": "api", "ip": "190.12.0.5",
  "agente": "okhttp/4.12.0", "estado": 200, "created_at": "2026-12-09T15:20:01-05:00"
}
```

- `modulo` es la primera parte de la ruta (sin `/api` ni `/sucursales/{id}`); `accion` sale del método
  y del último tramo de la ruta (`DELETE` es `eliminar`, `…/anulacion` es `anular`, `POST` crear,
  `PUT`/`PATCH` editar).
- `sucursal_id` es la de la ruta; si no la lleva, la fija del usuario o (en la web) la elegida en el menú.
- `entrada` son los datos enviados sin contraseñas, PIN, tokens, claves ni certificados (`"[oculto]"`);
  los archivos aparecen como `"[archivo]"` y los textos o listas largas, recortados.
- `estado` es el código HTTP de la respuesta (`403` = intento sin permiso).
- Se guarda `BITACORA_DIAS` días (365 por defecto); la tarea `bitacora:limpiar` borra lo anterior cada día.

## Áreas y mesas

Cada sucursal se divide en **áreas** (pisos o zonas: Primer piso, Terraza, VIP…) y cada área tiene sus **mesas**.
Un usuario con sucursal asignada solo ve la suya; las demás responden `404`.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/areas` | `mesa.list` | `200` `{ "data": [ { ...área, "mesas": [ ... ] } ] }` |
| POST | `/sucursales/{id}/areas` | `area.create` | `201` `{ "data": { ... } }` |
| PUT | `/areas/{id}` | `area.edit` | `200` `{ "data": { ... } }` |
| DELETE | `/areas/{id}` | `area.delete` | `204`; borra también sus mesas |
| POST | `/areas/{id}/mesas` | `mesa.create` | `201` `{ "data": { ... } }` |
| PUT | `/mesas/{id}` | `mesa.edit` | `200` `{ "data": { ... } }` |
| DELETE | `/mesas/{id}` | `mesa.delete` | `204` |
| PUT | `/mesas/{id}/estado` | `mesa.estado` | `200` `{ "data": { ... } }` |
| PUT | `/mesas/{id}/posicion` | `mesa.edit` | `200` `{ "data": { ... } }` |
| POST | `/mesas/{id}/juntas` | `mesa.estado` | `200` `{ "data": [ principal, ...unidas ] }` |
| DELETE | `/mesas/{id}/juntas` | `mesa.estado` | `204` |

Campos del área: `nombre` (obligatorio, único en la sucursal), `orden` (número) y `activo`.
Además, para los **salones privados** (se reservan enteros, ver [Reservas](#reservas)):

- `privado` (`true`/`false`): el área es un salón privado. Con `privado`, `capacidad` (aforo, 1 a 1000) es obligatoria; `alquiler` y `consumo_minimo` (montos fijos, informativos en la reserva) son opcionales. Sin `privado`, los tres se guardan `null`.
- `padre_id` (opcional): el área que la agrupa, de la misma sucursal (`"Piso 2"` y sus cuatro salones). Un solo nivel: el padre no puede estar dentro de otra área, ni un área que ya agrupa a otras puede entrar en otra (`422` en `padre_id`). El `GET` trae cada área con su `padre`.
- Un salón privado puede tener mesas o no.
Campos de la mesa: `numero` (obligatorio, único en el área), `capacidad` (1 a 50) y `forma` (`cuadrada`, `rectangular` o `redonda`).
En el plano la rectangular ocupa el doble de ancho (180 × 90); las otras, 90 × 90.
Una mesa nueva empieza `libre` y con su código QR encendido (`qr_activo`, ver [Carta QR](#carta-qr-y-pedidos-desde-la-mesa)). `estado` acepta `libre`, `ocupada` o `reservada`.
`posicion_x` (0 a 1000) y `posicion_y` (0 a 600) ubican la mesa en un plano de 1000 × 600.

**Mesas juntas** (para un grupo grande): `POST /mesas/{principal}/juntas` con `{ "mesas": [2, 3] }` une esas mesas a la principal.
Deben ser libres, de la misma área y no tener otras unidas. Cada mesa unida trae `unida_a` con el id de la principal.
- El pedido se abre siempre en la principal; abrir una mesa unida responde `422`.
- Las unidas toman el estado de la principal (ocupada, por cobrar…). Cuando la principal queda libre, el grupo se deshace solo.
- `DELETE /mesas/{id}/juntas`: desde la principal separa todas; desde una unida, solo esa. Las separadas quedan libres.

## Carta: estaciones, categorías y productos

**Cada sucursal tiene su propia carta** (una puede ser marisquería y otra pollería): sus estaciones, categorías y productos (con sus recetas) son solo de ella. Cada uno trae `sucursal_id`.
- **Estación**: dónde se prepara un producto (Cocina caliente, Bar…).
- **Categoría**: sección de la carta (Entradas, Bebidas…).

> **Rutas cambiadas (dic. 2026):** listar y crear ahora cuelgan de la sucursal. Ya no existen `GET`/`POST /estaciones`, `/categorias` ni `/productos`: usa `/sucursales/{id}/estaciones`, `/sucursales/{id}/categorias` y `/sucursales/{id}/productos`. Editar, eliminar y ver uno siguen igual (`/productos/{id}`…).

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/estaciones` | `estacion.list` | `200` `{ "data": [ { ..., "productos_count": 3 } ] }` |
| POST | `/sucursales/{id}/estaciones` | `estacion.create` | `201` |
| PUT | `/estaciones/{id}` | `estacion.edit` | `200` |
| DELETE | `/estaciones/{id}` | `estacion.delete` | `204`; sus productos quedan sin estación |
| GET | `/sucursales/{id}/categorias` | `producto.list` | `200`, categorías de la sucursal en orden, cada una con `productos` |
| POST | `/sucursales/{id}/categorias` | `categoria.create` | `201` |
| PUT | `/categorias/{id}` | `categoria.edit` | `200` |
| DELETE | `/categorias/{id}` | `categoria.delete` | `204`; `422` si aún tiene productos |
| GET | `/sucursales/{id}/productos` | `producto.list` | `200`, productos de la sucursal, cada uno con su `categoria` y `estacion` |
| GET | `/productos/{id}` | `producto.list` | `200` |
| POST | `/sucursales/{id}/productos` | `producto.create` | `201` |
| PUT | `/productos/{id}` | `producto.edit` | `200` |
| DELETE | `/productos/{id}` | `producto.delete` | `204` |
| POST | `/sucursales/{id}/carta-copia` | `producto.copiar` | `201`, `{ data: { categorias, estaciones, productos, recetas, modificadores, combos, omitidos } }` |

- Un usuario con sucursal fija recibe `404` en la carta (o un producto, categoría o estación) de otra sucursal.
- Campos de la estación: `nombre` (obligatorio, no se repite en la sucursal) y `activo`.
- Campos de la categoría: `nombre` (obligatorio, no se repite en la sucursal), `orden` y `activo`.
- Copiar carta: `{ "origen_id": 2 }`, otra sucursal que el usuario pueda ver (`422` en `origen_id` si no). Agrega a la sucursal de la ruta las estaciones, categorías, grupos de modificadores (con sus opciones) y productos que le falten; lo que ya tiene con el mismo nombre no se toca y cuenta en `omitidos` (productos). Cada producto nuevo llega con su precio, sus precios por canal, tipo y horario (`dias`, `hora_desde`, `hora_hasta`), su receta, sus grupos de modificadores y, si es combo, sus platos (grupos, orden y extra; un plato que el destino ya tenía con el mismo nombre se usa tal cual). `recetas` es cuántos productos llegaron con receta, `modificadores` cuántos grupos se crearon y `combos` cuántos combos llegaron con sus platos; los insumos de recetas y opciones quedan asignados a la sucursal de la ruta.

Campos del producto:
- `categoria_id` (obligatorio, de la misma sucursal; si no, `422`).
- `estacion_id` (`null` si no se prepara, como una gaseosa; de la misma sucursal o `422`).
- `nombre` (obligatorio, no se repite en la sucursal).
- `descripcion`.
- `precio` (obligatorio, texto como `"38.50"`): el del salón (mesa).
- `precios` (opcional): `{ "llevar": "30.00", "delivery": "32.00", "qr": null }`, el precio para llevar, delivery y en la carta QR; `null` o vacío es el mismo del salón. Si la clave no viene, no cambian. Se guardan y responden como `precio_llevar`, `precio_delivery` y `precio_qr` (`null` = el del salón). `422` en `precios.llevar`… si es negativo o no es número.
- `activo`.
- `tipo`: `simple` (por defecto) o `combo` (ver Combos). Un producto que va dentro de un combo no puede ser combo (`422` en `tipo`).
- `dias` (lista del 1 = lunes al 7 = domingo; vacía es todos) y `hora_desde` / `hora_hasta` (`"12:00"`, vacío es sin límite; desde > hasta cruza la medianoche): cuándo se vende, como un menú del día. Fuera de ese horario no sale en la carta (POS ni QR) y pedirlo responde `422` en `items.N.producto_id`. Se guardan como `"dias": "1,2,3"`, `null` si es todos los días.
- `modificadores`: ids de grupos de modificadores de la carta de la misma sucursal (`422` en `modificadores.N` si no). Reemplaza los asignados; `[]` los quita.
- `tipo`, `dias`, `hora_desde`, `hora_hasta` y `modificadores` son opcionales al editar: si la clave no viene, no cambian.
- `GET`, `POST` y `PUT` de un producto responden con sus `modificadores` (grupos, sin opciones) y sus `componentes` (platos del combo, con su `producto`). `DELETE` responde `422` en `producto` si el producto va dentro de un combo.

### Modificadores

Grupos de opciones que se eligen al pedir un plato: "Término de la carne" (obligatorio, elige 1: 3/4, medio, bien cocido), "Adicionales" (hasta 3, con precio extra: queso +S/ 3), "Sin…" (sin cebolla, gratis). Cada grupo es de la carta de una sucursal y se asigna a muchos productos (campo `modificadores` del producto).

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/modificadores` | `modificador.list` | `200`, grupos de la sucursal (obligatorios primero) con `opciones` y `productos_count` |
| GET | `/modificadores/{id}` | `modificador.list` | `200`, `{ data: grupo }` con `opciones` |
| POST | `/sucursales/{id}/modificadores` | `modificador.create` | `201`, `{ data: grupo }` |
| PUT | `/modificadores/{id}` | `modificador.edit` | `200`, `{ data: grupo }` |
| DELETE | `/modificadores/{id}` | `modificador.delete` | `204`; se quita de los productos (lo ya pedido no cambia) |

```json
{ "nombre": "Adicionales", "minimo": 0, "maximo": 3, "obligatorio": false,
  "opciones": [ { "id": 4, "nombre": "Queso", "precio": "3.00", "insumo_id": 7, "cantidad": "0.050", "activo": true },
                { "nombre": "Huevo", "precio": "2", "activo": true } ] }
```

- `nombre` obligatorio (hasta 100, no se repite en la sucursal). `maximo` de 1 a 30; `minimo` de 0 a 30 y no mayor que `maximo` (`422` en `minimo`).
- Reglas al pedir: si `obligatorio`, hay que elegir al menos max(`minimo`, 1); si no, se puede no elegir nada, pero si se elige algo vale el `minimo`. Nunca más de `maximo`. El mínimo no puede pasar de las opciones activas.
- `opciones` (1 a 30): `nombre` (no se repite en el grupo), `precio` extra (0 o más), `activo` (las inactivas no se ofrecen). Opcional: `insumo_id` (asignado a la sucursal) y `cantidad` (> 0, en la unidad del insumo) que se descuenta del stock por cada plato pedido con esa opción.
- Al editar, la opción con `id` se edita (`422` en `opciones.N.id` si no es del grupo), la que no trae `id` se crea y la que no viene se borra.

### Combos y menú del día

Un producto con `tipo: "combo"` lleva otros platos de la carta, por grupos: un grupo con un solo plato es fijo; con varios, al pedir se elige uno ("Entrada": causa o tequeños). Se cobra el precio del combo más el `extra` del plato elegido.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| PUT | `/productos/{id}/combo` | `producto.edit` | `200`, `{ data: producto }` con sus `componentes` |

```json
{ "grupos": [ { "nombre": "Entrada", "platos": [ { "producto_id": 3 }, { "producto_id": 4, "extra": "2.00" } ] },
              { "nombre": "Fondo", "platos": [ { "producto_id": 5 } ] } ] }
```

- Reemplaza los platos del combo. `422` en `grupos` si el producto no es combo. Hasta 10 grupos (`nombre` obligatorio, no se repite) de 1 a 20 platos: de la carta de la misma sucursal, que no sean combos ni se repitan en el grupo (`422` en `grupos.N.platos.M.producto_id`).
- Cada componente: `{ "id": 9, "combo_id": 6, "grupo": "Entrada", "orden": 0, "producto_id": 4, "extra": "2.00", "producto": {...} }`. Lo que sigue en el mismo grupo conserva su `id` al volver a guardar.
- Al pedir el combo se descuenta su receta (si tiene) y la de cada plato elegido.
- Food cost de un combo: su receta (si tiene) más la de cada grupo: la del plato fijo o, en un grupo a elegir, la del plato **más caro de preparar** (el peor caso). Ver Costo por plato.

### Costo por plato (food cost)

Cuánto cuesta preparar cada plato según su receta y qué parte de su precio se va en insumos, con el IGV y el objetivo de la sucursal.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/costo-por-plato` | `foodcost.list` | `200`, `{ data: [plato], resumen }`, los productos de la sucursal por nombre |
| GET | `/sucursales/{id}/costo-por-plato/{producto}` | `foodcost.list` | `200`, `{ data: plato }`; `404` si el producto es de otra sucursal |
| PUT | `/sucursales/{id}/food-cost-objetivo` | `foodcost.edit` | `200`, `{ data: sucursal }` |

Cómo se calcula:
- **Costo**: suma de `cantidad` × `costo` del insumo de cada línea de la receta. La cantidad va en la unidad del insumo (no hay conversiones ni merma). El costo del insumo es el último pagado en una compra o entrada, o el puesto a mano.
- Los precios de la carta **incluyen** el IGV (`impuesto` de la sucursal). `precio_sin_igv` = `precio` × 100 / (100 + `impuesto`).
- **Margen** (S/) = `precio_sin_igv` − `costo`.
- **Food cost** (%) = `costo` / `precio_sin_igv` × 100.

Un plato:

```json
{ "id": 5, "nombre": "Lomo saltado", "categoria_id": 2, "categoria": "Fondos", "activo": true,
  "precio": "29.50", "precio_sin_igv": "25.00", "costo": "9.68", "margen": "15.33", "food_cost": "38.70",
  "nivel": "cerca", "sin_receta": false, "insumo_sin_costo": false,
  "receta": [ { "insumo_id": 1, "insumo": "Lomo fino", "unidad": "kg", "cantidad": "0.200", "costo_unitario": "45.0000",
                "subtotal": "9.0000", "parte": "93.02", "sin_costo": false } ] }
```

- `receta` va de la línea que más cuesta a la que menos; `parte` es su % del costo del plato.
- `nivel`: `objetivo` (food cost hasta el objetivo), `cerca` (hasta 10 puntos encima), `sobre` (más arriba, o sin precio) o `sin_receta`.
- Sin receta: `sin_receta: true`, `costo` `"0.00"`, `margen` y `food_cost` `null`. Con precio 0, `food_cost` es `null`.
- `insumo_sin_costo: true` si algún insumo de la receta tiene costo 0 (su línea trae `sin_costo: true`): el costo real es mayor.
- Combos: además traen `componentes`, cada grupo con el plato que se costea: `[ { "grupo": "Entrada", "plato": "Causa", "opciones": 2, "costo": "3.10", "sin_receta": false } ]`. En un grupo a elegir (`opciones` > 1) se toma el plato activo más caro de preparar. El `costo` del combo suma su receta y la de cada grupo; queda `sin_receta` solo si ni el combo ni sus platos tienen receta.

`resumen` cuenta solo los productos activos:
- `objetivo` e `impuesto` de la sucursal.
- `food_cost`: el ponderado, suma de costos / suma de precios sin IGV de los platos con receta (`null` si no hay).
- `sobre_objetivo`: platos con receta cuyo food cost pasa el objetivo. `sin_receta`: platos sin receta.
- `margen_promedio`: promedio del margen de los platos con receta (`null` si no hay).

Objetivo: `{ "food_cost_objetivo": "32" }`, de 1 a 100 (`422` en `food_cost_objetivo`).

## Salón y pedidos (mesero)

El flujo del mesero:
1. Ve el plano con `GET /sucursales/{id}/areas` y los pedidos en curso con `GET /sucursales/{id}/pedidos`.
2. Abre la mesa.
3. Envía rondas de platos a cocina.
4. Pide la cuenta.

Para mostrar la carta usa `GET /sucursales/{id}/categorias` y ofrece solo los productos con `activo: true` (y dentro de sus `dias`/horas). Cada producto trae sus `modificadores` (con `opciones` activas) y, si es combo, sus `componentes` (con `producto`): si tiene alguno, pide al mesero que elija antes de agregarlo. Un plato de la carta de otra sucursal responde `422` en `items.N.producto_id`.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/pedidos` | `pedido.list` | `200`, pedidos abiertos o por cobrar, con su `mesa`, `user` (mesero) e `items` (platos enviados) |
| POST | `/mesas/{id}/pedidos` | `pedido.create` | `201` con el pedido nuevo; `200` si la mesa ya tenía uno abierto (devuelve ese) |
| GET | `/pedidos/{id}` | `pedido.list` | `200`, pedido con `mesa`, `user` e `items` |
| POST | `/pedidos/{id}/envios` | `pedido.create` | `201`, el pedido actualizado con sus `items` |
| PUT | `/pedidos/{id}/comensales` | `pedido.create` | `200`, `{ data: pedido }`. Cambia adultos y niños de un pedido abierto |
| POST | `/pedidos/{id}/cuenta` | `pedido.cuenta` | `200`; el pedido y la mesa pasan a `por_cobrar` |
| DELETE | `/pedidos/{id}` | `pedido.create` | `204`; libera la mesa. Solo si aún no se envió ningún plato |

Abrir mesa: `{ "personas": 3, "ninos": 1 }`. `personas` va de 1 a 50 y cuenta a todos; `ninos` (opcional, 0 por defecto) dice cuántos de ellos son niños y no puede pasar de `personas`. La mesa pasa a `ocupada`.

Cambiar comensales: el mismo cuerpo `{ "personas": 4, "ninos": 1 }`. Si un comensal ya tiene platos, no se puede bajar de su número (`422` en `personas`).

Enviar a cocina:

```json
{ "items": [ { "producto_id": 5, "cantidad": 2, "nota": "uno sin cebolla", "comensal": 2, "opciones": [7, 9] },
             { "producto_id": 6, "cantidad": 1, "componentes": [12] } ] }
```

- `opciones` (opcional, hasta 30): ids de opciones de los grupos de modificadores del producto. Se validan las reglas de cada grupo (obligatorio, mínimo, máximo) y que cada opción sea del producto y esté activa: si no, `422` en `items.N.opciones` ("Elige Término.", "Elige como máximo 2 en Adicionales."…).
- `componentes` (solo combos, hasta 20): ids de componentes del combo, uno por grupo; los grupos de un solo plato se eligen solos. `422` en `items.N.componentes` si falta o sobra alguno, si el plato no está a la venta o si el producto no es combo.
- El precio de cada plato es el de la carta **en el canal del pedido** (salón: `precio`; para llevar: `precio_llevar`; delivery: `precio_delivery`; si no tiene, el del salón) más los extras de lo elegido; nunca el que mande el cliente. Los extras de las opciones son iguales en todos los canales.
- Cada plato guarda su `canal` (`mesa`, `llevar`, `delivery` o `qr` si vino de la carta QR) y la promoción que le toca: `promocion` (nombre o `null`) y `promocion_descuento` (lo que rebaja de su subtotal, `"0.00"` si nada). Se recalculan con cada ronda (un 2x1 se completa con otra ronda) y al cobrar. Ver Promociones.
- Cada plato guarda en `opciones` la copia de lo elegido: `[ { "componente_id": 12, "producto_id": 3, "grupo": "Entrada", "nombre": "Causa", "precio": "0.00" }, { "opcion_id": 9, "grupo": "Adicionales", "nombre": "Queso", "precio": "3.00" } ]` (primero los platos del combo, luego las opciones); `null` si no se eligió nada. La cocina (KDS) lo recibe igual. En el comprobante la línea sale como "Lomo saltado (3/4, +Queso)".
- Al enviar se descuenta la receta del plato, la de cada plato elegido del combo y el insumo de cada opción que gaste uno.

- `comensal` (opcional) es para quién es el plato: de 1 a `personas`; sin él, es para la mesa (compartir). Los últimos `ninos` números son los niños.

- Cada envío es una **ronda** (`ronda` 1, 2…).
- Cada plato guarda una copia de su nombre, precio y estación. Si luego cambia la carta, el pedido no cambia.
- Un producto inactivo o de la carta de otra sucursal responde `422` en `items.N.producto_id`.

Estados del pedido: `abierto`, `por_cobrar`, `pagado`, `anulado`.
Estados de cada plato: `enviado` (en cocina), `preparando`, `listo`, `entregado`, `anulado`.

Cuando la cocina marca un plato `listo`, el mesero lo lleva y lo marca `entregado` con
`PUT /pedido-items/estado` (ver Cocina).

## Carta QR y pedidos desde la mesa

Cada mesa tiene un código QR con una URL pública e imposible de adivinar. El cliente la abre en su celular, ve la carta y manda su pedido **sin iniciar sesión**. El pedido **no va directo a cocina**: queda como pedido QR `pendiente` hasta que el personal lo confirma (sus platos entran al pedido de la mesa como una ronda más y llegan a cocina) o lo rechaza con un motivo.

### Páginas públicas (web, sin token)

No son de la API: son páginas web para el celular del cliente.

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/carta/{token}` | La carta de esa sucursal: sucursal, mesa, categorías y productos activos. `404` si el token no existe, está apagado o la sucursal está inactiva |
| POST | `/carta/{token}/pedidos` | Manda un pedido (solo con el token de una mesa). Lleva a `/mi-pedido/{codigo}` |
| GET | `/mi-pedido/{codigo}` | Cómo va el pedido; la página se vuelve a pedir sola cada 10 segundos |

- El token de la mesa sale en su QR. Cada sucursal tiene además un QR general (`/carta/{token}` de la sucursal) que **solo muestra** la carta.
- Cuerpo del pedido: `{ "cliente": "Ana", "items": [ { "producto_id": 5, "cantidad": 2, "nota": "sin cebolla", "opciones": [7] } ] }`. `cliente` es opcional (hasta 60 letras); `nota` hasta 120. `opciones` y `componentes` siguen las mismas reglas que al enviar a cocina (`422` en `items.N.opciones` / `items.N.componentes`); cada plato del pedido QR guarda su precio **de la carta QR** (`precio_qr` del producto o, si no tiene, el del salón) con extras y la copia de lo elegido en `opciones`, y al confirmarlo se vuelve a validar con la carta del momento.
- Límites: hasta 20 platos distintos, de 1 a 10 de cada uno y 30 en total por pedido; una mesa junta como mucho 3 pedidos `pendiente`; 10 envíos por minuto por IP (luego `429`). Un producto inactivo responde `422` en `items.N.producto_id`.
- Si la sucursal apagó los pedidos (`carta_pedidos: false`) la carta se ve igual pero no recibe pedidos (`422` en `items`).
- Estados que ve el cliente: `pendiente` → `confirmado` → `preparando` (algún plato en cocina) → `listo` (todos listos) → `servido` (todos entregados); o `rechazado` (con `motivo`), o `anulado` si se anularon todos sus platos.

### Pedidos QR por confirmar (personal)

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/pedidos-qr` | `pedido.list` | `200`, `{ data: [pedido_qr] }`, los `pendiente`, del más antiguo al más nuevo, con `mesa` e `items` |
| POST | `/pedidos-qr/{id}/confirmacion` | `pedido.create` | `201`, `{ data: pedido }`: el pedido de la mesa con sus `items` |
| POST | `/pedidos-qr/{id}/rechazo` | `pedido.create` | `200`, `{ data: pedido_qr }` |

```json
{ "id": 7, "sucursal_id": 1, "mesa_id": 4, "cliente_nombre": "Ana", "total": "75.00", "estado": "pendiente",
  "pedido_id": null, "ronda": null, "user_id": null, "motivo": null, "resuelto_en": null,
  "mesa": { "id": 4, "numero": "4", "...": "..." },
  "items": [ { "id": 1, "producto_id": 5, "nombre": "Lomo saltado", "precio": "25.00", "cantidad": 2, "nota": "sin cebolla" } ] }
```

- **Confirmar**: cuerpo opcional `{ "personas": 3 }` (de 0 a 50), que solo se usa si la mesa no tenía pedido y hay que abrirlo (sin él, 1 persona). Los platos se envían a cocina como una ronda del pedido abierto de la mesa (o de la mesa principal, si está unida a otra), con el precio actual de la carta QR y `canal` `qr`. El pedido QR pasa a `confirmado` con su `pedido_id` y `ronda`.
- `422` en `pedido` si ya se confirmó o rechazó, o si la mesa ya pidió la cuenta; `422` en `items.N.producto_id` si un producto dejó de estar a la venta (en ese caso, recházalo).
- **Rechazar**: `{ "motivo": "Se acabó el lomo" }` (obligatorio, hasta 150). El cliente lo ve en su pantalla.
- Un pedido QR de otra sucursal responde `404`.
- Un pedido QR nuevo avisa en vivo (módulo `carta`, `sucursal_id: null`), así el salón lo ve sin recargar.

### Códigos QR de las mesas

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/carta-qr` | `cartaqr.list` | `200`, `{ data: { areas, general, carta_pedidos } }` |
| PUT | `/sucursales/{id}/carta-qr` | `cartaqr.edit` | `200`, `{ data: sucursal }`. `{ "carta_pedidos": false }` deja la carta solo para ver |
| POST | `/mesas/{id}/qr` | `cartaqr.edit` | `200`, `{ data: mesa }`. Regenera el token: el QR anterior deja de funcionar |
| PUT | `/mesas/{id}/qr` | `cartaqr.edit` | `200`, `{ data: mesa }`. `{ "qr_activo": false }` apaga el QR de la mesa (su carta responde `404`) |

`areas` trae cada área con sus `mesas`: `{ "id": 4, "numero": "4", "activo": true, "url": "http://.../carta/ABC...", "qr": "data:image/png;base64,..." }`. `general` es `{ url, qr }` de la carta de la sucursal. El token no viaja en los datos de la mesa: solo dentro de `url`.

## Inventario

### Catálogo de la empresa asignado a sucursales

Insumos, proveedores y cupones son **un solo catálogo de la empresa** (un registro por insumo, por RUC, por código), y cada uno se **asigna a las sucursales que lo usan**. Una sucursal solo ve y usa lo que tiene asignado. Lo que existía antes de este cambio quedó asignado a todas las sucursales.

- Cada registro trae `sucursales: [sucursal]`. Al crear y editar se envía `"sucursales": [1, 3]` (ids). Al crear es obligatorio (al menos una: `422` en `sucursales`); al editar, si no se envía, las asignaciones no cambian.
- `GET` acepta `?sucursal=ID` para listar solo lo asignado a esa sucursal.
- Un usuario con sucursal fija solo lista lo asignado a su sucursal, recibe `404` al editar o borrar lo demás, y solo puede poner o quitar su sucursal: las otras asignaciones se conservan aunque no vengan en la lista; agregar otra sucursal da `422` en `sucursales`. Tampoco puede borrar un registro que usan otras sucursales (`422`).
- Usar algo no asignado a la sucursal de la operación da `422` en su campo: insumos en recetas (la sucursal del producto), compras, requerimientos, movimientos de stock y guías (`items.N.insumo_id`, `insumos.N.insumo_id` o `insumo_id`); proveedores en compras, gastos, guías, atención de requerimientos y mantenimientos (`proveedor_id`); cupones al cobrar (`cupon`). Los selectores de esas pantallas ya muestran solo lo asignado. Lo registrado antes (compras, kardex, reportes) no cambia.
- Se asignan solos: los insumos que llegan por una guía con `mover_stock` (al recibirla, al destino) y los de las recetas que se copian con la carta (al destino).

### Insumos

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/insumos?sucursal=ID` | `insumo.list` | `200`, `{ data: [insumo] }` con `recetas_count` y `sucursales` |
| POST | `/insumos` | `insumo.create` | `201`, `{ data: insumo }` |
| PUT | `/insumos/{id}` | `insumo.edit` | `200`, `{ data: insumo }` |
| DELETE | `/insumos/{id}` | `insumo.delete` | `204`. `422` en `insumo` si está en una receta o tiene movimientos: desactívalo |

Cuerpo: `{ "nombre": "Lomo fino", "categoria": "cocina", "unidad": "kg", "costo": "45.00", "stock_minimo": "2", "activo": true, "sucursales": [1, 2] }`.

- `categoria`: `cocina`, `bebida`, `bar`, `limpieza`, `descartable` u `otro`.
- `unidad`: `kg`, `g`, `l`, `ml` o `und`.
- `costo` es el de una unidad (hasta 4 decimales). `stock_minimo` marca el insumo como bajo.
- `activo` va siempre: si no se envía, el insumo queda inactivo.

### Recetas

`PUT /productos/{id}/receta` (`producto.edit`): `{ "insumos": [{ "insumo_id": 1, "cantidad": "0.2" }] }`.

- Reemplaza la receta del producto; una lista vacía la borra. Un producto de otra sucursal (usuario con sucursal fija) responde `404`.
- La receta es del producto, así que es de la carta de su sucursal: solo acepta insumos asignados a ella (`422` en `insumos.N.insumo_id`).
- `cantidad` es lo que lleva una porción, en la unidad del insumo.
- Al enviar platos a cocina (`/pedidos/{id}/envios`) se descuenta del stock de la sucursal la receta por cantidad. Queda en el kardex como `venta`.
- El stock puede quedar negativo.

### Stock y kardex por sucursal

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/stock` | `stock.list` | `200`, `{ data: [insumo + cantidad + valor + asignado] }`: los insumos asignados a la sucursal y, con `asignado: false`, los no asignados que aún tienen stock |
| GET | `/sucursales/{id}/inventario-movimientos?insumo=ID` | `stock.list` | `200`, `{ data: [movimiento] }` (últimos 300, con `insumo` y `user`) |
| POST | `/sucursales/{id}/inventario-movimientos` | `stock.movimiento` | `201`, `{ data: movimiento }` |

Registrar: `{ "insumo_id": 1, "tipo": "entrada" | "salida" | "ajuste", "cantidad": "5", "motivo": "Compra", "vence_en": "2026-12-20", "codigo": "L-12", "costo": "11.50" }`.

- El insumo debe estar asignado a la sucursal (`422` en `insumo_id`).
- `vence_en`, `codigo` y `costo` solo sirven en una `entrada`. Si el insumo es `perecible`, `vence_en` es obligatorio y no puede haber pasado. Si viene `costo`, pasa a ser el costo del insumo.

- `entrada` suma y `salida` resta. En ambas `cantidad` debe ser mayor que 0, y en `salida` el motivo es obligatorio.
- `ajuste`: `cantidad` es lo contado. El movimiento guarda la diferencia.
- Cada movimiento trae `cantidad` (con signo) y `saldo` (lo que quedó). El `tipo` puede ser además `venta`, `merma`, `traslado` o `produccion`.

### Lotes y vencimientos

Cada entrada crea un lote. Lo que sale (salida, ajuste a la baja o venta) se gasta primero del lote que vence antes; los lotes sin fecha van al final.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/lotes` | `stock.list` | `200`, `{ data: [lote] }` con saldo, del que vence antes al que no vence |
| POST | `/lotes/{id}/baja` | `stock.movimiento` | `201`, `{ data: movimiento }` |

- Lote: `{ id, insumo_id, codigo, vence_en, cantidad_inicial, cantidad, costo, insumo }`.
- Baja: `{ "motivo": "Vencido" }`. Saca lo que queda del lote como `merma` y la registra en [Mermas](#mermas) (motivo `vencido` si el lote ya venció, si no `otro`, con el texto como `nota`). Si el lote ya está en cero responde `422`.
- El insumo tiene `perecible` (boolean) en su formulario.

### Mermas

Lo que se pierde en una sucursal, con su motivo. Sale del stock como movimiento `merma` al costo de los lotes de donde sale.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/mermas` | `merma.list` | `200`, `{ data: [merma], filtros }` con `user`, `lote` e `items` (con `insumo`), de la más nueva (hasta 1000) |
| POST | `/sucursales/{id}/mermas` | `merma.create` | `201`, `{ data: merma }` |
| GET | `/mermas/reporte` | `merma.list` | `200`, `{ data: reporte, filtros }` |

Filtros (query, en los dos GET): `desde` y `hasta` (`AAAA-MM-DD`; por defecto los últimos 30 días), `motivo` e `insumo` (id; las mermas que gastaron ese insumo). El reporte suma las sucursales del usuario; un usuario sin sucursal fija puede pedir una con `?sucursal=3`.

Registrar:

```json
{ "insumo_id": 7, "lote_id": 31, "cantidad": "2.5", "motivo": "mal_estado", "nota": "Humedad" }
```

```json
{ "producto_id": 12, "cantidad": "2", "motivo": "preparacion_incorrecta" }
```

- `motivo`: `vencido`, `mal_estado`, `preparacion_incorrecta`, `devolucion_cliente`, `accidente` u `otro` (este exige `nota`). `cantidad` mayor que 0.
- Un insumo (`insumo_id`) o un plato (`producto_id`, de la sucursal y con receta), no los dos (`422` en `producto_id`). El plato gasta su receta por cada porción; sin receta, `422` en `producto_id`.
- `lote_id` (opcional, solo con insumo): sale de ese lote de la sucursal (si no es de ese insumo: `422` en `lote_id`). Sin él, sale primero lo que vence antes.
- Sin stock suficiente no se registra nada: `422` en `cantidad` ("No alcanza el stock: solo hay 15 kg de Arroz." o "El lote elegido solo tiene 7 kg.").
- Cada insumo gastado queda en el kardex con motivo "Merma #id: Mal estado · Humedad".
- Merma: `{ id, sucursal_id, user_id, insumo_id, producto_id, lote_id, descripcion, unidad, cantidad, motivo, nota, costo, created_at }`. `costo` es lo que valía lo perdido. Ítem: `{ insumo_id, movimiento_id, cantidad, costo }`.
- Reporte: `{ total, veces, por_motivo: [{ motivo, veces, costo }], por_insumo: [{ insumo_id, nombre, unidad, cantidad, costo }], por_sucursal: [{ sucursal_id, nombre, veces, costo }] }`, de mayor a menor costo.

### Tomas de inventario (conteo físico)

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/tomas-inventario` | `toma.list` | `200`, `{ data: [toma] }` (últimas 300, con `user`) |
| POST | `/sucursales/{id}/tomas-inventario` | `toma.create` | `201`, `{ data: toma }` con `lineas` |
| GET | `/tomas-inventario/{id}` | `toma.list` | `200`, `{ data: toma }` con `user` y `lineas` (con `insumo`, por nombre) |
| PUT | `/tomas-inventario/{id}/conteo` | `toma.contar` | `200`, `{ data: toma }` con `lineas` |
| POST | `/tomas-inventario/{id}/cierre` | `toma.cerrar` | `200`, `{ data: toma }` con `lineas` |
| POST | `/tomas-inventario/{id}/anulacion` | `toma.anular` | `200`, `{ data: toma }` |

Abrir: `{ "categoria": "cocina", "fecha": "2026-12-09", "responsable": "Rosa", "nota": "Cierre de mes" }` (todo opcional).

- Sin `categoria` se cuentan todos los insumos; con ella, solo los de esa categoría (`cocina`, `bebida`, `bar`, `limpieza`, `descartable` u `otro`). Entran los insumos asignados a la sucursal: los activos y los inactivos que aún tienen stock. Si no hay ninguno: `422` en `categoria`.
- `fecha` por defecto hoy; no puede ser futura. `responsable` por defecto el nombre del usuario.
- Al abrirse guarda una línea por insumo con `stock_sistema` y `costo` de ese momento.
- Una sucursal tiene a lo más una toma `en_curso`: si ya hay una, `422` en `toma`.
- Toma: `{ id, sucursal_id, categoria, fecha, responsable, nota, estado, total_lineas, contadas, faltante, sobrante, cerrada_en, anulada_en, motivo_anulacion }`. `estado`: `en_curso`, `cerrada` o `anulada`. `faltante` y `sobrante` son la diferencia valorizada (cantidad × costo, en soles, ambos positivos): mientras está en curso, contra `stock_sistema`; cerrada, el ajuste aplicado.
- Línea: `{ id, insumo_id, stock_sistema, costo, cantidad_contada, stock_cierre, ajuste, inventario_movimiento_id, insumo }`. `cantidad_contada` es `null` mientras no se cuente.

Contar (se puede guardar de a pocos):

```json
{ "lineas": [{ "id": 15, "cantidad_contada": "4.5" }, { "id": 16, "cantidad_contada": null }] }
```

- Solo cambian las líneas enviadas; `null` la deja sin contar. `cantidad_contada` de 0 en adelante (`422` en `lineas.N.cantidad_contada`). Una línea de otra toma: `422` en `lineas.N.id`.
- Solo en una toma `en_curso`; si no, `422` en `toma`.

Cerrar (sin cuerpo):

- Cada insumo contado queda con stock igual a lo contado: se registra un movimiento `ajuste` con motivo "Toma de inventario #id" (en el kardex y en los lotes, como un ajuste a mano) solo si hay diferencia.
- El ajuste se calcula contra el stock **al cerrar**, no contra la foto del inicio: si entre medio se vendió o entró algo, el stock final igual queda en lo contado. Cierra apenas termines de contar. Cada línea guarda `stock_sistema` (al abrir), `stock_cierre` (al cerrar), `ajuste` (contado − `stock_cierre`) e `inventario_movimiento_id`.
- Las líneas sin contar no se ajustan ("sin cambio"): quedan con `cantidad_contada` y `ajuste` en `null` (sí guardan `stock_cierre`).
- Sin ningún insumo contado, o si la toma no está `en_curso`: `422` en `toma`.

Anular: `{ "motivo": "Se contó mal" }`. Solo una toma `en_curso` (si no, `422` en `motivo`); lo contado se descarta y el stock no cambia.

### Traslados entre sucursales

Una sucursal manda insumos a otra. El traslado nace como **borrador** (no toca el stock); al **enviarse** sale del stock del origen y al **recibirse** entra al del destino con lo que de verdad llegó.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/traslados` | `traslado.list` | `200`, `{ data: [traslado] }`: los que salen de la sucursal y los ya enviados que llegan a ella (los 300 últimos), con `origen`, `destino`, `user`, `enviador`, `receptor`, `anulador` e `items` (con `insumo` y `lote`) |
| POST | `/sucursales/{id}/traslados` | `traslado.create` | `201`, `{ data: traslado }` |
| GET | `/traslados/{id}` | `traslado.list` | `200`, `{ data: traslado }` |
| POST | `/traslados/{id}/envio` | `traslado.create` | `200`, `{ data: traslado }` |
| POST | `/traslados/{id}/recepcion` | `traslado.recibir` | `200`, `{ data: traslado }` |
| POST | `/traslados/{id}/anulacion` | `traslado.anular` | `200`, `{ data: traslado }` |

Crear (desde la sucursal de origen de la ruta):

```json
{
  "destino_id": 2,
  "requerimiento_id": null,
  "nota": "Camión de la mañana",
  "enviar": true,
  "items": [{ "insumo_id": 7, "cantidad": "8" }, { "insumo_id": 9, "lote_id": 31, "cantidad": "2.5" }]
}
```

- `destino_id`: otra sucursal (la misma: `422` en `destino_id`). `items` de 1 a 100, sin repetir insumo, `cantidad` mayor que 0 (`422` en `items.N.cantidad`). Los insumos deben estar asignados al origen (`422` en `items.N.insumo_id`).
- `lote_id` (opcional): sale de ese lote del origen (si no es de ese insumo en el origen: `422` en `items.N.lote_id`). Sin él, sale primero lo que vence antes, como toda salida.
- `enviar: true` lo crea y lo envía de una vez; si no se puede enviar (falta stock), responde `422` y no queda nada creado. Sin `enviar` queda en `borrador`.
- `requerimiento_id` (opcional): un requerimiento **aprobado** de otra sucursal que el traslado atiende. Su sucursal es el destino (`destino_id` puede omitirse; si viene otra: `422` en `destino_id`). Los ítems cuyo insumo pide el requerimiento quedan ligados a su ítem (`requerimiento_item_id`).

**Enviar** (sin cuerpo; solo la sucursal de origen, solo un `borrador`, si no `422` en `traslado`):

- Con el stock bloqueado, revisa que haya de cada insumo lo que se manda (y que el lote elegido lo tenga): si no, `422` en `items.N.cantidad` ("Solo hay 15 kg de Arroz.") y no se mueve nada.
- Registra en el origen un movimiento `traslado` (negativo) con motivo "Traslado #id a {destino}".
- Cada ítem guarda `costo`: lo que costaba por unidad lo que salió, según el costo de los lotes de donde salió (lo que no tenía lote o costo, al costo del insumo); `vence_en`: el vencimiento más cercano de esos lotes; y `codigo`, si salió de un solo lote. `total` es el valor de lo enviado.
- Si atiende un requerimiento, este debe seguir `aprobado` (si no, `422` en `requerimiento_id`) y pasa a `atendido`.

**Recibir** (solo la sucursal de destino, solo un traslado `enviado`, si no `422` en `traslado`):

```json
{ "nota": "Un saco roto", "items": [{ "id": 15, "cantidad_recibida": "7" }] }
```

- Los ítems que no se mencionan llegaron completos. `cantidad_recibida` de 0 hasta lo enviado (más: `422` en `items.N.cantidad_recibida`); un ítem de otro traslado: `422` en `items.N.id`.
- Lo recibido entra al destino como movimiento `traslado` (motivo "Traslado #id de {origen}") y como un lote nuevo con el `costo`, `vence_en` y `codigo` con que salió. Los insumos quedan asignados al destino.
- Lo que no llegó es faltante: ya salió del origen y no vuelve a ningún stock. `faltante` es su valor (cantidad × costo). Por ítem, faltante = `cantidad` − `cantidad_recibida`.
- Si atiende un requerimiento, sus ítems ligados guardan `cantidad_recibida`.

**Anular:** `{ "motivo": "Se canceló el pedido" }` (obligatorio). Solo la sucursal de origen y solo un traslado `borrador` o `enviado` (si no, `422` en `motivo`). Si ya se había enviado, lo enviado vuelve al origen (movimiento `traslado` con motivo "Anulación del traslado #id", como lote al costo y vencimiento con que salió) y el requerimiento que atendía vuelve a `aprobado`.

- Traslado: `{ id, origen_id, destino_id, requerimiento_id, estado, nota, total, faltante, enviado_por, enviado_en, recibido_por, recibido_en, nota_recepcion, anulado_por, anulado_en, motivo_anulacion }`. `estado`: `borrador`, `enviado`, `recibido` o `anulado`.
- Ítem: `{ id, insumo_id, requerimiento_item_id, lote_id, cantidad, costo, vence_en, codigo, cantidad_recibida }`.
- Un traslado que ni sale ni (ya enviado) llega a una sucursal del usuario da `404`. Un borrador no lo ve el destino.

### Producción y preparados

Un **preparado** (salsa, masa, porciones) es un insumo del catálogo que se produce con otros según su receta: los ingredientes de una tanda rinden `rendimiento` unidades del preparado. Cualquier sucursal puede producir (la cocina central es la que lo hace a diario) y luego lo despacha con un traslado.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/preparados` | `produccion.list` | `200`, `{ data: [preparado] }` con `insumo` e `ingredientes` (con `insumo`), por nombre |
| POST | `/preparados` | `produccion.edit` | `201`, `{ data: preparado }` |
| PUT | `/preparados/{id}` | `produccion.edit` | `200`, `{ data: preparado }` |
| DELETE | `/preparados/{id}` | `produccion.edit` | `204`. Quita la receta; el insumo y lo producido quedan |
| GET | `/sucursales/{id}/produccion` | `produccion.list` | `200`, `{ data: [producción] }` (las 300 últimas, con `insumo`, `user` e `insumos`) |
| POST | `/sucursales/{id}/produccion` | `produccion.create` | `201`, `{ data: producción }` |
| GET | `/produccion/{id}` | `produccion.list` | `200`, `{ data: producción }` |

Receta: `{ "insumo_id": 12, "rendimiento": "5", "nota": "Reposar 2 h", "ingredientes": [{ "insumo_id": 3, "cantidad": "2" }, { "insumo_id": 4, "cantidad": "6" }] }`.

- `insumo_id` es el insumo que se produce (solo al crear; al editar no cambia). Un insumo tiene a lo más una receta (`422` en `insumo_id`).
- `rendimiento` mayor que 0, en la unidad del preparado. `ingredientes` de 1 a 50, sin repetir, sin el propio preparado (`422` en `ingredientes.N.insumo_id`), `cantidad` mayor que 0 (en la unidad del ingrediente, para una tanda).
- Si el insumo del preparado aún no tiene costo, toma el de la receta: Σ(cantidad × costo del ingrediente) / rendimiento.

Producir: `{ "preparado_id": 1, "cantidad": "10", "merma": "1", "vence_en": "2026-12-20", "codigo": "M-1", "nota": null }`.

- `cantidad` (mayor que 0) es lo que se manda a producir: de cada ingrediente se gasta `cantidad del ingrediente × cantidad / rendimiento`. `merma` (opcional, menor que `cantidad`, si no `422` en `merma`) es lo que se pierde: entra al stock `producido = cantidad − merma`.
- Si el preparado es `perecible`, `vence_en` es obligatorio; no puede haber pasado.
- Con el stock bloqueado, revisa que alcancen los ingredientes de la sucursal: si no, `422` en `cantidad` ("Falta stock de Harina (hay 6, se necesitan 8 kg).") y no se mueve nada.
- Los ingredientes salen como movimiento `produccion` (salen primero los lotes que vencen antes) y el preparado entra como movimiento `produccion` y un lote nuevo con `vence_en` y `codigo`. El preparado queda asignado a la sucursal. Motivo: "Producción #id: {preparado}".
- `costo_total` es lo que costaron los ingredientes gastados (cada parte al costo de su lote; sin lote o costo, al del insumo) y `costo_unitario = costo_total / producido` (la merma encarece lo producido). Ese costo es el del lote y pasa a ser el costo del insumo del preparado, que es el que usa el [costo por plato](#costo-por-plato-food-cost) de los productos que lo llevan en su receta.
- Producción: `{ id, sucursal_id, insumo_id, rendimiento, cantidad, merma, producido, costo_total, costo_unitario, vence_en, codigo, nota, lote_id, insumo, user, insumos }`; cada elemento de `insumos` es lo gastado: `{ insumo_id, cantidad, costo, subtotal, insumo }`.
- Una producción no se anula: lo producido puede haberse vendido o trasladado ya. Para corregir, un ajuste de stock.

### Guías de remisión (remitente)

Guía de remisión electrónica remitente (GRE, tipo `09`, formato 2022): sustenta el traslado de bienes (insumos del catálogo o bienes descritos a mano) desde una sucursal. Nace como **borrador** (sin número; se edita o se elimina); al **emitirla** toma el siguiente número de la serie `T…` de la sucursal (ver [Configuración](#configuración-administrador)), se firma y se envía a la API REST de SUNAT, que devuelve un **ticket**; con él se consulta la constancia (CDR).

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/guias` | `guia.list` | `200`, `{ data: [guía] }` (las que salen de la sucursal y las emitidas que llegan a ella; las 500 últimas) |
| POST | `/sucursales/{id}/guias` | `guia.create` | `201`, `{ data: guía }` (borrador) |
| GET | `/guias/{id}` | `guia.list` | `200`, `{ data: guía }` con `items`, `sucursal`, `destino_sucursal`, `user`, `recibida_por` |
| PUT | `/guias/{id}` | `guia.create` | `200`, `{ data: guía }`. Solo un borrador; si no, `422` en `guia` |
| DELETE | `/guias/{id}` | `guia.create` | `204`. Solo un borrador |
| POST | `/guias/{id}/envio` | `guia.emitir` | `200`, `{ data: guía }`. Emite un borrador y lo envía; reenvía una `pendiente`, `error` o `enviando` colgada |
| POST | `/guias/{id}/consulta` | `guia.emitir` | `200`, `{ data: guía }`. Pregunta por el ticket de una guía `enviada` |
| POST | `/guias/{id}/anulacion` | `guia.anular` | `200`, `{ data: guía }` |
| POST | `/guias/{id}/recepcion` | `guia.recibir` | `200`, `{ data: guía }` |
| GET | `/guias/{id}/archivos/{a4\|ticket\|xml\|cdr}` | `guia.list` | PDF (A4 o ticket 80 mm, con QR), XML firmado o CDR zipeado. `404` si aún no hay XML o CDR |

Filtros del listado (query): `desde` y `hasta` (fecha de traslado, `AAAA-MM-DD`), `motivo` y `estado`. Una guía de otra sucursal (que no sale ni llega a una del usuario) da `404`; editar, emitir, consultar y anular solo se hacen desde la sucursal de origen.

```json
{
  "traslado_en": "2026-12-10",
  "motivo": "04",
  "modalidad": "02",
  "conductor_doc": "12345678", "conductor_nombres": "Juan", "conductor_apellidos": "Pérez Rojas",
  "conductor_licencia": "Q12345678", "vehiculo_placa": "ABC-123",
  "peso_bruto": "25.5", "peso_unidad": "KGM", "bultos": 3,
  "partida_ubigeo": "150122", "partida_direccion": "Av. Larco 123", "partida_codigo": "0000",
  "destino_sucursal_id": 2,
  "llegada_ubigeo": "150131", "llegada_direccion": "Av. Conquistadores 456", "llegada_codigo": "0001",
  "mover_stock": true,
  "items": [{ "insumo_id": 7, "cantidad": "20" }, { "descripcion": "Cajas de botellas", "unidad": "BX", "cantidad": "4" }]
}
```

- `traslado_en`: inicio del traslado, hoy o después (al emitir se vuelve a revisar). `motivo` (catálogo 20): `01` venta, `02` compra, `04` traslado entre establecimientos de la misma empresa, `06` devolución, `13` otros (con `motivo_descripcion`, obligatoria).
- `modalidad` (catálogo 18): `01` transporte público (`transportista_ruc` de 11 dígitos, `transportista_nombre`, `transportista_mtc` opcional) o `02` privado (`conductor_doc` DNI de 8 dígitos, `conductor_nombres`, `conductor_apellidos`, `conductor_licencia` de 9 o 10 letras y números, `vehiculo_placa` de 6 a 8 caracteres; se guarda en mayúsculas y sin guion).
- `peso_bruto` mayor que 0, en `KGM` o `TNE`; `bultos` opcional.
- Partida y llegada: `*_ubigeo` (6 dígitos, INEI), `*_direccion` y `*_codigo` (establecimiento anexo SUNAT, 4 dígitos, opcional). No pueden ser el mismo punto. La página los llena con el ubigeo, la dirección y el código de cada sucursal.
- Motivo `04`: `destino_sucursal_id` (otra sucursal) es obligatorio y el destinatario es la propia empresa (se toma de la facturación: debe estar configurada). En los demás motivos: `destinatario_tipo_doc` (`6` RUC, `1` DNI, `4` carné de extranjería), `destinatario_num_doc`, `destinatario_nombre` y, opcional, `proveedor_id`.
- Documento relacionado (opcional): `compra_id` (una compra con factura o boleta de un proveedor con RUC; toma su número y RUC) o `doc_tipo` (`01`, `03`, `09`), `doc_numero` (`F001-123`) y `doc_ruc` (sin él, el de la empresa).
- `items` (1 a 100): un `insumo_id` lleva el nombre del insumo, código `I{id}` y su unidad convertida a SUNAT (kg → `KGM`, g → `GRM`, l → `LTR`, ml → `MLT`, und → `NIU`); sin insumo, `descripcion` y `unidad` (`KGM`, `GRM`, `LTR`, `MLT`, `NIU`, `BX`, `PK`, `ZZ`; por defecto `NIU`). `cantidad` mayor que 0.
- Los insumos deben estar asignados a la sucursal de origen (`422` en `items.N.insumo_id`); el `proveedor_id`, también (`422` en `proveedor_id`).
- `mover_stock` (solo motivo `04`, y todos los bienes deben ser insumos): al confirmar la recepción, el stock sale del origen y entra al destino, y los insumos quedan asignados al destino si no lo estaban.
- `observaciones` hasta 250 caracteres.

**Estados:** `borrador` → `pendiente` (numerada, por enviar) → `enviando` → `enviada` (SUNAT dio ticket y aún no responde) → `aceptada`, `observada` o `rechazada`. `error` es un envío que se puede reintentar (SUNAT caído, credenciales que fallan, error que no es de la guía). `anulada` es solo del sistema. La guía trae `documento` (`T001-7`), `ticket`, `sunat_codigo`, `sunat_mensaje`, `sunat_qr` (el enlace de consulta que SUNAT pone en la constancia, si viene), `tiene_xml` y `tiene_cdr`.

- Emitir sin las credenciales de la API (ver [Configuración](#configuración-administrador)) o sin serie `09` en la sucursal: `422` en `guia`. Si al enviar SUNAT da ticket, se consulta una vez enseguida; si aún procesa, queda `enviada` y se consulta después con `/consulta`. Si la consulta no llega a SUNAT, la guía sigue `enviada` (el ticket sigue valiendo).
- **Anular:** `{ "motivo": "Ubigeo errado" }` (opcional). Solo `pendiente`, `error` o `rechazada`; la guía queda `anulada` en el sistema y su número no se reutiliza. Una guía `aceptada` u `observada` no se anula aquí (`422` en `guia`): la GRE no tiene comunicación de baja por servicio web y se da de baja en SUNAT Operaciones en Línea. `enviada`: primero consulta su estado.
- **Recibir** (sin cuerpo): solo una guía de motivo `04` aceptada u observada, desde la sucursal de destino y una sola vez. Si `mover_stock`, registra en el kardex una salida en el origen y una entrada en el destino (al costo del insumo) con motivo "Guía T001-1". Hasta entonces, lo que viaja sigue contado en el origen.

Dudas abiertas sobre SUNAT:

- SUNAT no publica un entorno de pruebas propio para la API de GRE: en `beta` se usa `gre-test.nubefact.com` (el de pruebas de Nubefact, el que usan las librerías de facturación), con el `client_id` de prueba de cada empresa. Producción: token en `api-seguridad.sunat.gob.pe/v1/clientessol/{client_id}/oauth2/token/` y envío/consulta en `api-cpe.sunat.gob.pe/v1/contribuyente/gem/comprobantes/…`.
- El QR impreso usa el enlace que SUNAT devuelve en el CDR (`DocumentResponse/DocumentReference/DocumentDescription`); si no viene, lleva los datos de la guía con su resumen (hash), como en las boletas.
- La firma usa RSA-SHA1 como el resto de comprobantes (SUNAT la acepta para GRE). El token se pide en cada envío o consulta (no se guarda); no hay una tarea que consulte los tickets sola: la alerta `guias_pendientes` avisa.
- No se cubren los motivos de importación/exportación, la GRE transportista ni el traslado en vehículos M1/L.

## Activos fijos

Los bienes de cada sucursal: mobiliario, equipos, menaje y electrónica. No se gastan al vender.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/activos` | `activo.list` | `200`, `{ data: [activo] }` con `area`, `responsable`, `movimientos` y `planes` (de mantenimiento) |
| GET | `/activos/{id}` | `activo.list` | `200`, `{ data: activo }` con su hoja de vida (`movimientos`) y sus `planes` de mantenimiento |
| POST | `/sucursales/{id}/activos` | `activo.create` | `201`, `{ data: activo }` |
| PUT | `/activos/{id}` | `activo.edit` | `200`, `{ data: activo }` |
| DELETE | `/activos/{id}` | `activo.delete` | `204` |
| POST | `/activos/{id}/traslado` | `activo.trasladar` | `200`, `{ data: activo }` |
| POST | `/activos/{id}/baja` | `activo.baja` | `200`, `{ data: activo }` |

**Crear y editar**

```json
{
  "nombre": "Televisor 55",
  "categoria": "electronica",
  "codigo": "TV-01",
  "area_id": 3,
  "marca": "LG",
  "modelo": "UQ80",
  "serie": "X123",
  "cantidad": 1,
  "estado": "bueno",
  "costo": "1800",
  "comprado_en": "2026-11-20",
  "responsable_id": 5,
  "nota": "Garantía 1 año"
}
```

- `categoria`: `mobiliario`, `cocina`, `menaje`, `electronica`, `decoracion` u `otro`.
- `estado`: `bueno`, `regular` o `malogrado`. La baja tiene su propio paso.
- Sin `codigo`, se genera `AF-00001` según su número. El código se guarda en mayúsculas y no se repite.
- `area_id` debe ser de la sucursal del bien.
- Lo barato y repetido (vasos, cubiertos) se registra como un bien con su `cantidad`.
- Los cambios de estado, cantidad, área y responsable quedan en la hoja de vida.

**Eliminar**

- Solo para un registro hecho por error.
- Si el bien ya tiene historia, responde `422` en `activo`: hay que darlo de baja.

**Trasladar**

```json
{ "sucursal_id": 2, "area_id": 7, "motivo": "Se necesita allá" }
```

- El usuario debe trabajar en la sucursal de destino.
- Si el bien cambia de sucursal, se le quita el responsable.

**Dar de baja**

`{ "motivo": "Pantalla rota" }`. El bien deja de contarse, pero su hoja de vida se conserva.

**Hoja de vida**

Cada movimiento tiene `tipo` (`alta`, `cambio`, `traslado`, `baja` o `mantenimiento`), `detalle`, `user` y `created_at`.

Los bienes (ítems sin insumo) que llegan al atender un requerimiento se registran solos como activos de esa sucursal:

- categoría `otro` y estado `bueno`;
- con la cantidad recibida, redondeada a entero;
- con el costo y la fecha de compra;
- con `requerimiento_item_id`.

### Mantenimiento

Los planes de mantenimiento de cada bien (qué tarea, cada cuánto) y los mantenimientos hechos.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/planes-mantenimiento` | `mantenimiento.list` | `200`, `{ data: [plan] }` con `bien`, `responsable` y `proveedor` |
| GET | `/planes-mantenimiento/{id}` | `mantenimiento.list` | `200`, `{ data: plan }` con sus `mantenimientos` |
| POST | `/sucursales/{id}/planes-mantenimiento` | `mantenimiento.create` | `201`, `{ data: plan }` |
| PUT | `/planes-mantenimiento/{id}` | `mantenimiento.edit` | `200`, `{ data: plan }` |
| DELETE | `/planes-mantenimiento/{id}` | `mantenimiento.delete` | `204` |
| GET | `/sucursales/{id}/mantenimientos` | `mantenimiento.list` | `200`, `{ data: [mantenimiento] }` con `bien`, `plan`, `user`, `proveedor` y `gasto` (los últimos 1000) |
| POST | `/sucursales/{id}/mantenimientos` | `mantenimiento.registrar` | `201`, `{ data: mantenimiento }` |

**Planes**

```json
{
  "activo_id": 12,
  "tarea": "Limpieza de campana",
  "cada": 2,
  "unidad": "semanas",
  "desde": "2026-12-01",
  "responsable_id": 5,
  "proveedor_id": null,
  "costo_estimado": "80",
  "activo": true
}
```

- `unidad`: `dias`, `semanas` o `meses`; `cada` de 1 a 999.
- `activo_id` debe ser un bien de la sucursal que no esté de baja. Al editar, el bien no cambia.
- `desde` (por defecto hoy) es desde cuándo se cuenta. `proxima_en` se calcula: `ultimo_en` (o `desde`, si nunca se hizo) más la frecuencia. Al sumar meses, el 31 pasa al último día del mes.
- `activo` (por defecto `true`): un plan inactivo no avisa ni se puede cumplir.
- La lista trae primero los activos, el que toca antes arriba. Solo trae los de bienes que no están de baja.
- Un plan con mantenimientos no se borra: responde `422` en `plan` (hay que desactivarlo).

**Registrar un mantenimiento**

```json
{
  "plan_id": 3,
  "activo_id": null,
  "fecha": "2026-12-09",
  "descripcion": "Cambio de válvula",
  "costo": "120",
  "proveedor_id": 2,
  "tipo_doc": "boleta",
  "numero": "B001-77",
  "estado": "bueno",
  "gasto": true,
  "metodo": "efectivo",
  "desde_caja": true
}
```

- Con `plan_id` es `preventivo`: el bien es el del plan, `descripcion` es opcional (por defecto, la tarea) y el plan debe estar activo. Su `ultimo_en` pasa a `fecha` y se recalcula `proxima_en`; uno anotado con fecha anterior al último no la hace retroceder.
- Sin `plan_id` es `correctivo` (una reparación): `activo_id` y `descripcion` son obligatorios.
- El bien debe ser de la sucursal de la ruta y no estar de baja (`422` en `activo_id` o `plan_id`).
- `fecha`: por defecto hoy; no puede ser futura. `tipo_doc` (por defecto `ninguno`), `numero` y `proveedor_id` son opcionales.
- `estado` (opcional: `bueno`, `regular` o `malogrado`) cambia el estado del bien.
- Queda en la hoja de vida del bien un movimiento `mantenimiento` (por ejemplo `Correctivo: Cambio de válvula (S/ 120.00); Estado: malogrado → bueno`).
- `gasto: true` registra el costo (mayor que 0) como un gasto de categoría `mantenimiento`, con los mismos campos de pago que [Gastos](#gastos): `metodo`, `desde_caja`, `cuenta_id`, `operacion` o, en partes, `pagos`. El mantenimiento guarda su `gasto_id`.

**Historial**

Filtros opcionales en la URL: `desde`, `hasta` (`AAAA-MM-DD`), `activo_id` y `tipo` (`preventivo` o `correctivo`). Sin fechas, trae los últimos 1000. Solo los hechos en la sucursal de la ruta.

## Requerimientos

Lo que una sucursal pide comprar. Estados, en orden:

1. `pendiente`: espera la revisión del administrador de la sucursal.
2. `por_aprobar`: espera a gerencia. Llega aquí si pide bienes o si el total pasa de S/ 500.
3. `aprobado`, que después pasa a `atendido`. O bien `rechazado`.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/requerimientos` | `requerimiento.list` | `200`, `{ data: [requerimiento] }` con `items`, `user`, `revisor`, `aprobador`, `rechazador`, `atendedor` |
| POST | `/sucursales/{id}/requerimientos` | `requerimiento.create` | `201`, `{ data: requerimiento }` |
| POST | `/requerimientos/{id}/decision` | `requerimiento.revisar` (si está `pendiente`) o `requerimiento.aprobar` (si está `por_aprobar`) | `200`, `{ data: requerimiento }` |
| POST | `/requerimientos/{id}/atencion` | `requerimiento.atender` | `200`, `{ data: requerimiento }` |

**Crear**

```json
{
  "prioridad": "normal",
  "nota": "Para el sábado",
  "items": [
    { "insumo_id": 3, "cantidad": "20" },
    { "descripcion": "Licuadora", "unidad": "und", "cantidad": "1", "costo": "350" }
  ]
}
```

- `prioridad` es `normal` o `urgente`.
- Sin `insumo_id`, el ítem es un bien y la `descripcion` es obligatoria.
- `total` es el estimado: el costo del insumo, o el `costo` enviado.

**Decidir**

```json
{ "aprobar": true, "items": [{ "id": 10, "cantidad": "15" }] }
```

- Para rechazar: `{ "aprobar": false, "motivo": "..." }`.
- En `items` se ajusta lo aprobado; `0` quita el ítem. Los ítems que no vengan quedan como estaban.
- Si quien revisa también puede aprobar, el requerimiento queda `aprobado` en el mismo paso.
- Si el requerimiento ya fue resuelto, responde `422` en `requerimiento`.

**Atender**

```json
{ "items": [{ "id": 10, "cantidad": "14", "vence_en": "2026-12-20", "codigo": "L-1", "costo": "11.50" }] }
```

- Solo se atiende un requerimiento `aprobado`.
- Lo recibido se registra como una compra con `requerimiento_id` (ver [Compras](#compras)): los insumos entran al stock como lotes, los bienes a Activos fijos. Los perecibles exigen `vence_en`.
- Datos opcionales de la compra: `proveedor_id`, `tipo_doc`, `numero`, `condicion`, `metodo` y `desde_caja`. Sin ellos se registra al contado, en efectivo y sin comprobante. A crédito, `proveedor_id` es obligatorio.
- `costo` es el costo unitario; sin él, se usa el estimado del ítem.

### Avisos

Los props compartidos de la web traen `avisos`: `{ "/requerimientos": n, "/lotes": m, "/mantenimiento": k }`, sumados de las [alertas](#alertas) del usuario.

- En `/requerimientos` se cuentan los requerimientos que esperan el paso que el usuario puede resolver.
- En `/lotes` se cuentan los lotes vencidos o que vencen en 3 días.
- En `/mantenimiento` se cuentan los planes de mantenimiento vencidos o que tocan en 3 días.

## Tesorería

### Cuentas por pagar

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/cuentas-por-pagar` | `porpagar.list` | `200`, `{ data: [compra] }` con `proveedor` |

Las compras no anuladas que aún deben algo al proveedor (`total - detraccion_monto - retencion_monto > pagado`) o que tienen una detracción sin depositar (`detraccion_monto > 0` y `detraccion_constancia` en `null`), de las sucursales del usuario; primero la que vence antes. Se pagan con `POST /compras/{id}/pagos` y la detracción se deposita con `POST /compras/{id}/detraccion` (ver [Detracciones y retenciones en compras](#detracciones-y-retenciones-en-compras)).

### Cuentas por cobrar

Lo que los clientes deben por las ventas al crédito (ver el método `credito` en [Caja y cobro](#caja-y-cobro-cajero)).

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/cuentas-por-cobrar` | `porcobrar.list` | `200`, `{ data: [cuenta] }` con `cliente`, `comprobante` y `abonos` |
| GET | `/cuentas-por-cobrar/{id}` | `porcobrar.list` | `200`, `{ data: cuenta }` con `cliente`, `comprobante` y `abonos` (con `user`) |
| POST | `/cuentas-por-cobrar/{id}/abonos` | `porcobrar.cobrar` | `201`, `{ data: abono }` |
| POST | `/abonos/{id}/anulacion` | `porcobrar.anular` | `200`, `{ data: abono }` |
| POST | `/cuentas-por-cobrar/{id}/anulacion` | `porcobrar.anular` | `200`, `{ data: cuenta }` |

- La lista trae las `pendiente` de las sucursales del usuario (primero la que vence antes) y las últimas 300 `pagada` o `anulada`.
- Una cuenta: `cliente_id`, `sucursal_id`, `pedido_id`, `comprobante_id`, `fecha`, `vence_en` (fecha + `dias_credito` del cliente), `monto`, `abonado`, `estado` (`pendiente`, `pagada` o `anulada`). El saldo es `monto` − `abonado`. Está vencida si sigue `pendiente` y `vence_en` ya pasó.

Abono:

```json
{ "metodo": "transferencia", "monto": "50.00", "cuenta_id": 2, "operacion": "123456", "nota": "opcional" }
```

- `metodo`: `efectivo`, `tarjeta`, `yape`, `plin` o `transferencia`.
- En `efectivo` entra a la caja abierta de la sucursal de la cuenta como ingreso "Cobranza #id · cliente". Sin caja abierta: `422` en `metodo`. Con `cuenta_id`: `422` en `cuenta_id`.
- Los demás métodos piden `cuenta_id` (`422` si falta, no existe o está desactivada) y `operacion` (`422` si falta o ya está en esa cuenta); entra a la cuenta como movimiento `cobranza`. Ese movimiento no se anula desde Bancos.
- `monto` mayor que 0 y hasta el saldo (`422` en `monto`). Una cuenta `pagada` o `anulada` no recibe abonos. Cuando el saldo llega a 0, pasa a `pagada`.

Anular un abono pide `{ "motivo": "Yape rebotado" }`: su movimiento de banco se anula y, si entró en efectivo y esa caja sigue abierta, sale de ella como egreso "Abono #id anulado" (si la caja ya cerró, su arqueo queda como fue). El monto vuelve a deberse y la cuenta vuelve a `pendiente`. Uno ya anulado: `422` en `motivo`.

Anular la cuenta (`{ "motivo": "..." }`) la deja `anulada`: ya no se cobra ni ocupa el crédito del cliente. Con abonos vigentes, `422` en `motivo` (se anulan antes).

### Bancos y medios de cobro

Solo las cuentas llevan saldo. Yape, Plin, el POS de tarjetas y la transferencia son **medios de cobro**: cada sucursal registra los suyos (puede tener varios del mismo método, como dos Yape), cada uno apuntando a una cuenta, y lo que se cobra por ellos entra solo a esa cuenta.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/bancos` | `cuenta.list` | `200`, `{ data: [cuenta] }` con `saldo` |
| POST | `/bancos` | `cuenta.create` | `201`, `{ data: cuenta }` |
| PUT | `/bancos/{id}` | `cuenta.edit` | `200`, `{ data: cuenta }` |
| DELETE | `/bancos/{id}` | `cuenta.delete` | `204` |
| GET | `/bancos/{id}/movimientos` | `cuenta.list` | `200`, `{ data: [movimiento] }` (los últimos 1000) |
| POST | `/bancos/{id}/movimientos` | `cuenta.movimiento` | `201`, `{ data: movimiento }` |
| POST | `/bancos/{id}/depositos` | `cuenta.movimiento` | `201`, `{ data: movimiento }` |
| POST | `/transferencias` | `cuenta.movimiento` | `201`, `{ data: movimiento }` (la salida) |
| POST | `/banco-movimientos/{id}/anulacion` | `cuenta.movimiento` | `200`, `{ data: movimiento }` |
| GET | `/medios-cobro` | `cuenta.list` | `200`, `{ data: [medio] }` con `cuenta`, de las sucursales del usuario |
| POST | `/medios-cobro` | `cuenta.create` | `201`, `{ data: medio }` |
| PUT | `/medios-cobro/{id}` | `cuenta.edit` | `200`, `{ data: medio }` |
| DELETE | `/medios-cobro/{id}` | `cuenta.delete` | `204` |

**Cuenta**

```json
{ "nombre": "BCP soles", "tipo": "banco", "banco": "BCP", "numero": "191-1234567-0-12", "cci": "00219100123456701254", "titular": "Restaurante SAC", "saldo_inicial": "1000", "activo": true }
```

- `tipo`: `banco` u `otro`. `cci` tiene 20 dígitos.
- La **bóveda** de cada sucursal es una cuenta más, de `tipo` `boveda` con su `sucursal_id` (una por sucursal), llamada "Bóveda – sucursal". Se crea sola con el primer [cierre de caja](#caja-y-cobro-cajero) que le deja efectivo; no se crea, edita ni elimina por aquí (`422` en `nombre` o `cuenta`). Su saldo nunca queda en negativo: una salida, transferencia o anulación que lo haría, `422` ("La bóveda no tiene ese efectivo."). Quien tiene sucursal fija solo ve (en el listado, los movimientos y las transferencias) la bóveda de su sucursal; la de otra responde `404`. No sirve para pagar compras ni gastos (el efectivo sale de la caja) ni como cuenta de un medio de cobro.
- `saldo` = `saldo_inicial` + entradas − salidas, sin lo anulado.
- Con movimientos no se borra (`422` en `cuenta`): se desactiva.

**Medio de cobro**

```json
{ "sucursal_id": 1, "metodo": "yape", "nombre": "Yape 987 654 321", "cuenta_id": 1, "activo": true }
```

- `metodo`: `yape`, `plin`, `tarjeta` o `transferencia` (el efectivo queda en la caja; otro valor, `422` en `metodo`).
- `nombre` no se repite en la sucursal (`422` en `nombre`).
- `cuenta_id` debe ser una cuenta activa (`422` en `cuenta_id`).
- Sin medio (o inactivo), lo cobrado por ese método queda solo en la caja y no entra a ninguna cuenta.

**Movimientos**

Todos llevan `operacion`, el N° de operación del banco (hasta 40 caracteres; se guarda sin espacios y en mayúsculas). Falta: `422` en `operacion` con "Escribe el número de operación.". Si ya está en la misma cuenta (sin anular): `422` en `operacion`. En la bóveda es opcional (una transferencia de la bóveda al banco lo pide por el lado del banco).

- A mano: `{ "tipo": "ingreso" | "egreso", "monto": "15", "fecha": "2026-12-08", "concepto": "Comisión", "operacion": "001234" }`. `fecha` por defecto hoy, no futura.
- Transferencia: `{ "origen_id": 1, "destino_id": 2, "monto": "200", "fecha": null, "concepto": null, "operacion": "001235" }`. Crea la salida y la entrada, unidas por `pareja_id`, con el mismo N° de operación.
- Depósito de caja: `{ "sucursal_id": 1, "monto": "300", "concepto": null, "operacion": "001236" }`. Saca el efectivo de la caja abierta de esa sucursal y lo pone en la cuenta. Sin caja abierta, `422` en `sucursal_id`. A una bóveda solo desde la caja de su sucursal (`422` en `sucursal_id`).
- Depositar la bóveda al banco es una transferencia de la bóveda a la cuenta del banco, con su N° de operación.
- `origen`: `manual`, `transferencia`, `deposito`, `venta` (cobro por un medio; trae `pago_id`), `nota` (devolución o cobro de una nota de crédito o débito), `compra`, `gasto`, `cierre` o `apertura` (efectivo de un cierre o una apertura de caja que entra o sale de la bóveda; trae `caja_id`), `reserva` (adelanto de una [reserva](#reservas) y su devolución).
- Anular (sin cuerpo): todos menos `compra` y `gasto`, que se anulan al anular la compra o el gasto, y `cierre` y `apertura`, que no se anulan. Una `transferencia` anula sus dos lados; un `deposito` devuelve el efectivo a la caja si sigue abierta.

**Pagar desde una cuenta**

Los pagos de compras (`POST /sucursales/{id}/compras` al contado y `POST /compras/{id}/pagos`), los gastos y los pagos al personal aceptan `cuenta_id`:

- Con `cuenta_id`, el pago sale de esa cuenta (un movimiento `egreso` de origen `compra` o `gasto`) y pide `operacion` (el N° de operación, con las mismas reglas de arriba).
- `cuenta_id` no va con `efectivo`, y no va junto con `desde_caja` (`422` en `cuenta_id`).
- Si la cuenta no existe o está desactivada, `422` en `cuenta_id`.
- Al anular la compra o el gasto, su salida de la cuenta se anula.

**Pagar en partes (mixto)**

La compra al contado, el gasto y el pago al personal pueden pagarse con varios métodos. En vez de `metodo`, `desde_caja`, `cuenta_id` y `operacion`, se manda `pagos` (de 2 a 5 partes):

```json
"pagos": [
  { "metodo": "efectivo", "monto": "20.00", "desde_caja": true },
  { "metodo": "transferencia", "monto": "30.00", "cuenta_id": 2, "operacion": "123456" }
]
```

- Cada parte sigue las reglas de arriba; sus errores van en `pagos.N.campo` (por ejemplo `pagos.1.operacion`).
- Las partes deben sumar el total: la compra, el gasto o lo que se paga al personal (después de adelantos). Si no, `422` en `pagos`.
- Con métodos distintos, el gasto y el pago al personal quedan con `metodo: "mixto"`. La compra guarda un pago por parte.
- Solo la compra al contado se divide; a crédito, `422` en `pagos`.
- El gasto devuelve `pagos` (`metodo`, `monto`, `caja_movimiento_id`, `cuenta_movimiento_id`). Al anularlo, cada parte vuelve a su caja o cuenta.

### Flujo de caja

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/flujo?desde=2026-12-01&hasta=2026-12-08&sucursal=1` | `flujo.list` | `200`, `{ data: flujo }` |

- Por defecto, del primero del mes a hoy, de todas las sucursales del usuario (`sucursal` opcional).
- `entro`: lo cobrado en ventas (pagos registrados en caja, sin la parte al crédito) y los abonos vigentes de los clientes (en `entradas` como `cobranzas`). `salio`: los pagos a proveedores y los gastos. `neto` = `entro` − `salio`.
- `en_cuentas`: el saldo de hoy de las cuentas activas.
- `por_dia` `[{ fecha, entro, salio }]`, `entradas` por método, `salidas` por concepto (`compras` y cada categoría de gasto), `sucursales` `[{ nombre, entro, salio }]`.

## Personal

### Empleados

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/empleados` | `empleado.list` | `200`, `{ data: [empleado] }` con `user` |
| POST | `/sucursales/{id}/empleados` | `empleado.create` | `201`, `{ data: empleado }` |
| PUT | `/empleados/{id}` | `empleado.edit` | `200`, `{ data: empleado }` |
| DELETE | `/empleados/{id}` | `empleado.delete` | `204` |

```json
{
  "tipo_doc": "dni",
  "num_doc": "45678912",
  "nombre": "Luis Rojas",
  "cargo": "mozo",
  "telefono": "987654321",
  "ingreso": "2026-03-01",
  "sueldo": "1200",
  "periodo_pago": "quincenal",
  "user_id": 7,
  "nota": null,
  "activo": true
}
```

- `tipo_doc`: `dni`, `ce` u `otro`. `cargo`: `mozo`, `cocinero`, `ayudante`, `bartender`, `cajero`, `delivery`, `limpieza`, `administrador` u `otro`.
- `periodo_pago`: `mensual`, `quincenal`, `semanal` o `diario`. `ingreso`: por defecto hoy.
- `user_id` (opcional) une al empleado con su usuario, para que marque su asistencia. Un usuario, un empleado.
- Con pagos registrados no se borra (`422` en `empleado`): se desactiva.

### Asistencia

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/asistencia?fecha=2026-12-08` | `asistencia.list` | `200`, `{ data: [asistencia] }` del día (por defecto hoy) |
| POST | `/sucursales/{id}/asistencia` | `asistencia.marcar` | `201`, `{ data: asistencia }` |
| PUT | `/asistencias/{id}` | `asistencia.marcar` | `200`, `{ data: asistencia }` |
| POST | `/mi-asistencia` | — | `201`, `{ data: asistencia }` |

- Marcar: `{ "empleado_id": 3 }`, a la hora actual. La primera marca del día es la `entrada` y la segunda, la `salida`; una tercera da `422`.
- `/mi-asistencia` (sin cuerpo) marca al empleado unido al usuario del token. Si no hay uno, `422` en `empleado_id`.
- Corregir: `{ "entrada": "09:00", "salida": "18:00" }` (`salida` puede ser `null`).
- El `GET` trae también `puntualidad`: por cada empleado de la sucursal, `{ empleado_id, turno, estado, minutos_tarde }` según su [turno](#turnos-y-horario-semanal) de ese día. `estado`: `puntual`, `tardanza` (entró más de `tolerancia` minutos después del inicio), `falta` (tenía turno y no marcó: un día pasado, o hoy pasada la tolerancia), `pendiente` (hoy, aún dentro de la tolerancia), `descanso` o `sin_turno`.

### Pagos al personal

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/planilla` | `planilla.list` | `200`, `{ data: [pago] }` con `empleado` (los últimos 1000) |
| POST | `/sucursales/{id}/planilla` | `planilla.pagar` | `201`, `{ data: pago }` |
| POST | `/planilla/{id}/anulacion` | `planilla.anular` | `200`, `{ data: pago }` |

```json
{
  "empleado_id": 3,
  "tipo": "sueldo",
  "monto": "600",
  "bonos": "50",
  "descuentos": "20",
  "desde": "2026-12-01",
  "hasta": "2026-12-15",
  "metodo": "transferencia",
  "desde_caja": false,
  "nota": null
}
```

- `tipo`: `adelanto` (solo `monto`) o `sueldo` (`desde` y `hasta` obligatorios).
- El sueldo descuenta los adelantos pendientes del empleado: `total = monto + bonos − descuentos − adelantos`. Si el total sale negativo, `422` en `monto`.
- Cada pago con total mayor que 0 crea un gasto de categoría `sueldos`. `desde_caja: true` (solo `efectivo`) lo saca de la caja abierta.
- Anular (`{ "motivo": "..." }`) anula su gasto. Si es un sueldo, sus adelantos vuelven a quedar pendientes. Un adelanto ya descontado no se anula: primero se anula el sueldo.
- Los gastos de un pago al personal no se anulan desde Gastos (`422`).

### Turnos y horario semanal

Los turnos de cada sucursal (Mañana 07:00–15:00), cuánta gente de cada cargo necesita cada uno y, semana a semana (de lunes a domingo), qué turno o descanso le toca a cada empleado. La asistencia se compara contra este horario.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/turnos` | `turno.list` | `200`, `{ data: [turno] }` con `coberturas`, por hora de inicio |
| POST | `/sucursales/{id}/turnos` | `turno.create` | `201`, `{ data: turno }` |
| PUT | `/turnos/{id}` | `turno.edit` | `200`, `{ data: turno }` |
| DELETE | `/turnos/{id}` | `turno.delete` | `204` |
| PUT | `/turnos/{id}/coberturas` | `turno.edit` | `200`, `{ data: turno }` con `coberturas` |
| GET | `/sucursales/{id}/turno-asignaciones?semana=2026-12-09` | `turno.list` | `200`, `{ data: semana }` |
| PUT | `/sucursales/{id}/turno-asignaciones` | `turno.asignar` | `200`, `{ data: semana }` |
| POST | `/sucursales/{id}/turno-copias` | `turno.asignar` | `200`, `{ data: semana, copiadas: 5 }` |

**Turno**

```json
{ "nombre": "Mañana", "inicio": "07:00", "fin": "15:00", "tolerancia": 10, "activo": true }
```

- `inicio` y `fin` en `HH:MM`; si `fin` es antes que `inicio`, el turno termina al día siguiente. Iguales: `422` en `fin`.
- `tolerancia`: minutos de gracia para entrar (0 a 120).
- El nombre no se repite en la sucursal. Un turno que ya está en el horario no se borra (`422` en `turno`): se desactiva. Un turno inactivo no se puede asignar ni se copia.

**Cobertura mínima** (reemplaza la del turno)

```json
{ "coberturas": [
  { "cargo": "mozo", "dia": 0, "minimo": 2 },
  { "cargo": "cajero", "dia": 0, "minimo": 1 },
  { "cargo": "mozo", "dia": 7, "minimo": 1 }
] }
```

- `dia`: `0` todos los días; `1` (lunes) a `7` (domingo). Lo de un día manda sobre lo de todos los días. `minimo` de 0 a 99.
- Un mismo cargo y día dos veces: `422` en `coberturas.N.cargo`.

**Semana**

```json
{
  "desde": "2026-12-07",
  "hasta": "2026-12-13",
  "asignaciones": [{ "id": 1, "empleado_id": 3, "fecha": "2026-12-07", "turno_id": 2 }],
  "faltantes": [{ "fecha": "2026-12-07", "turno_id": 2, "turno": "Mañana", "cargo": "cajero", "minimo": 1, "asignados": 0 }]
}
```

- `semana` (cualquier día; por defecto hoy) se lleva a su lunes. `turno_id: null` es descanso; un día sin asignación no está en la lista.
- `faltantes` son los avisos de cobertura: por día, por turno activo y por cargo, cuando los asignados (empleados de ese cargo con ese turno) no llegan al mínimo. Ordenados por fecha, hora del turno y cargo.

**Asignar** (por celdas)

```json
{ "asignaciones": [
  { "empleado_id": 3, "fecha": "2026-12-07", "turno_id": 2 },
  { "empleado_id": 4, "fecha": "2026-12-07", "descanso": true },
  { "empleado_id": 5, "fecha": "2026-12-08" }
] }
```

- Con `turno_id`, ese turno; sin turno y con `descanso: true`, descanso; sin ninguno, se borra lo que había. Un empleado tiene una sola asignación por día. Hasta 500 celdas por vez.
- El empleado y el turno deben ser de la sucursal (`422` en `asignaciones.N.empleado_id` / `asignaciones.N.turno_id`); a un empleado inactivo no se le da turno. Responde la semana de la primera celda.

**Copiar la semana anterior**: `{ "semana": "2026-12-14" }` copia lo de la semana anterior siete días adelante, **solo en las celdas vacías** (lo ya asignado no cambia), sin empleados inactivos ni turnos desactivados. Si la semana anterior no tiene horario, `422` en `semana`.

## Calidad: checklists y auditorías

### Plantillas de checklist

Son un catálogo de la empresa asignado a sucursales, como [insumos y proveedores](#catálogo-de-la-empresa-asignado-a-sucursales) (mismas reglas de `sucursales` y `?sucursal=`).

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/checklists` | `checklist.list` | `200`, `{ data: [checklist] }` con `items` (en orden), `sucursales` y `registros_count` |
| POST | `/checklists` | `checklist.create` | `201`, `{ data: checklist }` |
| PUT | `/checklists/{id}` | `checklist.edit` | `200`, `{ data: checklist }` |
| DELETE | `/checklists/{id}` | `checklist.delete` | `204` |

```json
{
  "nombre": "Apertura de cocina",
  "tipo": "apertura",
  "frecuencia": "diario",
  "activo": true,
  "sucursales": [1, 2],
  "items": [
    { "texto": "¿Pisos limpios?", "tipo": "si_no", "requerido": true },
    { "texto": "Temperatura de cámara", "tipo": "numero", "minimo": "0", "maximo": "5", "unidad": "°C", "requerido": true },
    { "texto": "Comentario", "tipo": "texto", "requerido": false }
  ]
}
```

- `tipo`: `apertura`, `cierre`, `limpieza`, `inocuidad` u `otro`. `frecuencia`: `diario`, `semanal` o `libre` (cuando toque).
- `items` (1 a 100) en el orden en que se llenan; al editar se reemplazan todos. `tipo` del ítem: `si_no` (cumple con sí), `numero` (cumple dentro de `minimo`/`maximo`, ambos opcionales; sin rango no se evalúa) o `texto` (no se evalúa). Solo los números guardan rango y `unidad`. `minimo` mayor que `maximo`: `422` en `items.N.maximo`.
- Un checklist ya llenado no se borra (`422` en `checklist`): se desactiva. No hay fotos (el sistema aún no guarda imágenes).

### Checklists de la sucursal

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/checklists-hoy` | `auditoria.list` | `200`, `{ data: [checklist] }` activos y asignados, con `items`, `ultimo` (registro) y `pendiente` |
| GET | `/sucursales/{id}/auditorias` | `auditoria.list` | `200`, `{ data: [registro] }` con `user` (los últimos 500) |
| POST | `/sucursales/{id}/auditorias` | `auditoria.registrar` | `201`, `{ data: registro }` con `respuestas` |
| GET | `/auditorias/{id}` | `auditoria.list` | `200`, `{ data: registro }` con `user` y `respuestas` |

- `pendiente`: el diario si no se llenó hoy; el semanal si no se llenó esta semana (desde el lunes); el libre, nunca.
- Historial: filtros `desde`, `hasta` (`AAAA-MM-DD`), `checklist_id` e `incumplidos=1` (puntaje menor que 100).

**Llenar**

```json
{
  "checklist_id": 4,
  "fecha": "2026-12-10",
  "observacion": "Se llamó al técnico",
  "respuestas": [
    { "item_id": 10, "si": true },
    { "item_id": 11, "numero": "7.5" },
    { "item_id": 12, "respuesta": "Sin novedad" }
  ]
}
```

- El checklist debe estar activo y asignado a la sucursal (`422` en `checklist_id`). `fecha`: por defecto hoy, no futura. Queda quién lo llenó (`user_id`) y cuándo (`created_at`).
- Cada ítem obligatorio debe venir respondido según su tipo (`si`, `numero` o `respuesta`): `422` en `respuestas.N.<campo>` (o en `respuestas` si el ítem no vino). Un `item_id` de otro checklist: `422` en `respuestas.N.item_id`.
- Se califica: `evaluados` (sí/no respondidos y números con rango), `cumplidos`, `fuera_de_rango` (números fuera de su rango) y `puntaje` = cumplidos / evaluados × 100, con 2 decimales (100 si nada se evalúa). Cada respuesta trae `cumple` (`true`, `false` o `null` si no se evalúa).
- Cada respuesta guarda copia del ítem (`texto`, `tipo`, `minimo`, `maximo`, `unidad`): cambiar la plantilla no cambia lo ya llenado.

### Encuestas de clientes

Después de pagar, el cliente califica su visita desde el QR que sale en el **ticket** del comprobante (y en la pantalla de la caja al cobrar). No inicia sesión: la URL lleva un token por pedido firmado con la `APP_KEY` (el id del pedido y una firma; no se guarda nada en el pedido y no se puede adivinar el de otro).

**Páginas públicas (web, sin token de API)**

| Método | Ruta | Qué hace |
|---|---|---|
| GET | `/encuesta/{token}` | La encuesta: sucursal, nombre del mozo y `estado` (`abierta`, `respondida`, `por_cobrar`, `vencida`). `404` si el token no es válido o el pedido está anulado |
| POST | `/encuesta/{token}` | Guarda la respuesta y vuelve a `/encuesta/{token}` |

```json
{ "puntaje": 4, "comida": 5, "atencion": 3, "rapidez": null, "limpieza": null,
  "comentario": "El lomo, buenazo", "nombre": "Ana", "contacto": "999888777" }
```

- `puntaje` de 1 a 5, obligatorio (`422` en `puntaje`). Los aspectos (`comida`, `atencion`, `rapidez`, `limpieza`) son opcionales, de 1 a 5. `comentario` hasta 1000 letras, `nombre` hasta 80, `contacto` (teléfono o correo) hasta 100; vacíos se guardan como `null`.
- Una respuesta por pedido: la segunda da `422` en `puntaje` ("Esta visita ya fue calificada. ¡Gracias!"). Solo se puede responder con el pedido `pagado` (`422`: "La encuesta se abre cuando se cobra la cuenta.") y hasta 30 días después del cobro (`422`: "Esta encuesta ya venció."). 10 envíos por minuto por IP (luego `429`).
- El mozo es quien abrió el pedido (`pedidos.user_id`) y el cajero quien registró su primer pago.

**Personal (API con token)**

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/encuestas?desde=2026-12-01&hasta=2026-12-10&puntaje=bajas&comentario=si` | `encuesta.list` | `200`, `{ data: [respuesta], resumen, filtros }` |
| GET | `/pedidos/{id}/encuesta` | `pedido.list` | `200`, `{ data: { token, url } }` el enlace de la encuesta del pedido, para mostrar su QR |

- Fechas de respuesta: por defecto, del primero del mes a hoy (hasta un año). `puntaje`: `1` a `5` o `bajas` (2 o menos); `comentario=si`: solo las que traen comentario. Estos dos filtran la lista, **no** el resumen.
- Cada respuesta trae, además de lo guardado, `mesa`, `tipo` (del pedido), `mozo` y `cajero` (nombres). La última primero.

```json
{
  "respuestas": 3, "promedio": "3.33", "satisfechos": "66.67", "bajas": 1,
  "cobrados": 4, "tasa": "75.00",
  "aspectos": [{ "clave": "comida", "nombre": "Comida", "respuestas": 1, "promedio": "5.00" }],
  "mozos": [{ "nombre": "Beto", "respuestas": 1, "promedio": "1.00", "bajas": 1 }]
}
```

- `satisfechos`: % de respuestas con 4 o 5 estrellas. `tasa`: respuestas del periodo / pedidos cobrados en el periodo × 100. Promedios y porcentajes con 2 decimales; `null` sin respuestas. `mozos`, del peor promedio al mejor.

## Reportes

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/reportes?desde=2026-12-01&hasta=2026-12-08` | `reporte.list` | `200`, `{ data: reporte }` |

- Por defecto, del primero del mes a hoy. Como mucho un año; `hasta` antes de `desde` da `422` en `hasta`.
- Las ventas son los pedidos cobrados en el periodo (por `cobrado_en`); compras y gastos, los no anulados por su `fecha`.

```json
{
  "desde": "2026-12-01", "hasta": "2026-12-08",
  "vendido": "120.00", "pedidos": 2, "promedio": "60.00",
  "descuentos": "5.00", "propinas": "0.00",
  "comprado": "40.00", "gastado": "30.00", "resultado": "50.00",
  "por_dia": [{ "fecha": "2026-12-08", "vendido": "120.00", "pedidos": 2 }],
  "productos": [{ "nombre": "Lomo saltado", "cantidad": 5, "monto": "125.00" }],
  "meseros": [{ "nombre": "Ana", "cantidad": 2, "monto": "120.00" }],
  "tipos": [{ "nombre": "mesa", "cantidad": 2, "monto": "120.00" }],
  "metodos": [{ "nombre": "yape", "cantidad": 1, "monto": "70.00" }],
  "categorias": [{ "nombre": "servicios", "cantidad": 1, "monto": "30.00" }]
}
```

- `resultado` = vendido − comprado − gastado. `productos` trae los 15 que más facturaron (precio de carta × cantidad, antes de descuentos).

### Panel de la cadena

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/cadena?periodo=mes&comparar=true` | `cadena.list` | `200`, `{ data: panel }` todas las sucursales activas lado a lado, con el total de la cadena |

- `periodo`: `hoy`, `ayer`, `semana` (lunes a hoy), `mes` (del primero a hoy, por defecto), `mes_anterior` o `rango` (con `desde` y `hasta`, `AAAA-MM-DD`). En `rango`, sin fecha válida da `422` en `desde`/`hasta`; `hasta` antes de `desde` o más de un año, `422` en `hasta`. Un `periodo` desconocido vale `mes`.
- `comparar=true` agrega `anterior` (el periodo con que se compara) y, en cada fila, `anterior` con sus cifras de ese periodo: hoy/ayer contra el día previo, semana contra los mismos días de la semana pasada, mes contra el mismo tramo del mes pasado, mes anterior contra el mes previo y un rango contra los mismos días justo antes.
- Quien tiene una sucursal fija solo ve la suya (y el total es el de ella).
- `sucursales` va de la que más vendió a la que menos (`puesto`); `cadena` es la fila total (`sucursal_id` 0).
- Cifras del periodo: ventas como el reporte (pedidos cobrados por `cobrado_en`; `pedidos` son las cuentas); `comensales`, `en_mesa` y `por_persona` solo de pedidos en mesa; `canales` reparte los platos vendidos (precio × cantidad, sin anulados) por `mesa`, `llevar`, `delivery` y `qr`; `descuentos` incluye `promociones` y `cupones`. `mermas` al costo, `faltantes`/`sobrantes` de los turnos de caja abiertos en el periodo, `compras` registradas por `fecha`, encuestas (`puntaje` de 5, `satisfechos` % con 4 o 5), checklists llenados (`checklist_puntaje` % promedio) y turnos asignados con `faltas` y `tardanzas`.
- A hoy: `food_cost` teórico de la carta (recetas al costo de hoy, sobre el precio sin IGV) contra `food_cost_objetivo`; la meta del mes en que termina el periodo (`mes`) con `meta_cumplimiento` y `meta_proyeccion` (% de la meta que se proyecta); traslados enviados sin recibir y por recibir; órdenes de compra enviadas que aún le deben mercadería; checklists que faltan llenar hoy.
- En `cadena`: sumas; ticket, por persona, puntaje y checklists ponderados; la meta es la suma de metas frente a lo vendido por las sucursales que tienen una; sin food cost.
- `alertas`: `food_cost` (sobre su objetivo), `faltante` (faltó dinero en caja), `encuesta` (puntaje menor que 4), `checklist` (cumplimiento menor que 80%), `meta` (se proyecta menos del 90%).

```json
{
  "filtros": { "periodo": "mes", "desde": "2026-12-01", "hasta": "2026-12-10", "comparar": true },
  "anterior": { "desde": "2026-11-01", "hasta": "2026-11-10" },
  "mes": "2026-12", "hoy": "2026-12-10",
  "sucursales": [{
    "sucursal_id": 2, "sucursal": "Norte", "puesto": 1,
    "vendido": "2000.00", "pedidos": 4, "promedio": "500.00", "en_mesa": "2000.00", "comensales": 8, "por_persona": "250.00",
    "descuentos": "10.00", "promociones": "10.00", "cupones": "0.00", "canales": { "mesa": "1800.00", "qr": "200.00" },
    "mermas": "20.00", "turnos_caja": 2, "faltantes": "5.00", "sobrantes": "0.00",
    "encuestas": 3, "puntaje": "4.33", "satisfechos": "66.67", "compras": "300.00",
    "checklists": 1, "checklist_puntaje": "70.00", "turnos": 12, "faltas": 1, "tardanzas": 2,
    "food_cost": "32.50", "food_cost_objetivo": "30.00", "platos_sin_receta": 3,
    "meta": "5000.00", "vendido_mes": "2000.00", "meta_cumplimiento": "40.00", "meta_proyeccion": "124.00",
    "traslados_enviados": 0, "traslados_por_recibir": 1, "ordenes_por_recibir": 1, "checklists_pendientes": 1,
    "anterior": { "vendido": "1500.00", "pedidos": 3, "...": "..." },
    "alertas": ["food_cost", "faltante", "checklist"]
  }],
  "cadena": { "sucursal_id": 0, "sucursal": "Cadena", "puesto": 0, "...": "..." }
}
```

### Metas de venta

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/metas` | `meta.list` | `200`, `{ data: [meta] }` las metas de la sucursal, la más reciente primero |
| POST | `/sucursales/{id}/metas` | `meta.create` | `201`, `{ data: meta }` |
| PUT | `/metas/{id}` | `meta.edit` | `200`, `{ data: meta }` |
| DELETE | `/metas/{id}` | `meta.delete` | `204` |
| GET | `/sucursales/{id}/avance-metas?mes=2026-12` | `meta.list` | `200`, `{ data: avance }` cómo va la sucursal en el mes |
| GET | `/avance-metas?mes=2026-12` | `meta.list` | `200`, `{ data: [avance] }` todas las sucursales del usuario, de la que más cumple a la que menos (sin meta, al final) |

```json
{ "mes": "2026-12", "monto": "3900", "ticket_objetivo": "45", "pesos": [1, 1, 1, 1, 1, 2, 2] }
```

- Una meta por sucursal y mes (`422` en `mes`: "Esta sucursal ya tiene meta para ese mes."). `mes` en `AAAA-MM`; `monto` mayor que 0. `ticket_objetivo` opcional.
- `pesos` (opcional): cuánto pesa cada día de la semana, de lunes a domingo, de 0 a 100, alguno mayor que 0 (`422` en `pesos`). La meta de cada día es `monto × peso del día / suma de los pesos del mes`. Sin pesos (o `[]`), todos los días pesan igual.
- El food cost objetivo es el de la sucursal (`PUT /sucursales/{id}/food-cost-objetivo`); la pantalla lo muestra junto al food cost de la carta.
- `mes` por defecto es el de hoy (hora de Perú); inválido da `422` en `mes`. Lo vendido sale del reporte de ventas (pedidos cobrados por `cobrado_en`).

```json
{
  "sucursal_id": 1, "sucursal": "Centro", "mes": "2026-12", "meta": { "id": 3, "monto": "3100.00", "...": "..." },
  "vendido": "1000.00", "pedidos": 20, "ticket": "50.00",
  "cumplimiento": "32.26", "meta_a_la_fecha": "1000.00", "ritmo": "100.00",
  "proyeccion": "3100.00", "proyeccion_cumplimiento": "100.00",
  "faltante": "2100.00", "necesario_por_dia": "95.45",
  "dias_mes": 31, "dias_transcurridos": 10, "dias_restantes": 22,
  "dias": [{ "fecha": "2026-12-01", "meta": "100.00", "vendido": "120.00", "pedidos": 3 }]
}
```

- `cumplimiento` = vendido / meta × 100. `meta_a_la_fecha`: la suma de las metas de los días hasta hoy (con hoy); `ritmo` = vendido / meta a la fecha × 100.
- `proyeccion` (al cierre de mes, al ritmo actual) = vendido × suma de pesos del mes / suma de pesos de los días transcurridos; con pesos iguales, el promedio diario × los días del mes. `null` si el mes no empezó; en un mes cerrado es lo vendido.
- `dias_transcurridos` cuenta hoy; `dias_restantes` también (hoy aún se vende). `necesario_por_dia` = `faltante` / `dias_restantes` (`null` en un mes cerrado). `faltante` no baja de 0.
- Sin meta en el mes: `meta`, `cumplimiento`, `meta_a_la_fecha`, `ritmo`, `proyeccion_cumplimiento`, `faltante`, `necesario_por_dia` y la `meta` de cada día son `null`.

## Reservas

Una reserva es de una **mesa** (`mesa_id`), de un **salón privado** entero (`area_id`, un área con `privado`, ver [Áreas y mesas](#áreas-y-mesas)) o sin lugar asignado.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/reservas?fecha=2026-12-24&categoria_id=2` | `reserva.list` | `200`, `{ data: [reserva] }` del día (por defecto hoy), por hora, con `mesa`, `area`, `categoria` y `user`; `categoria_id` (opcional) deja solo las de esa categoría |
| POST | `/sucursales/{id}/reservas` | `reserva.create` | `201`, `{ data: reserva }` |
| PUT | `/reservas/{id}` | `reserva.edit` | `200`, `{ data: reserva }` |
| DELETE | `/reservas/{id}` | `reserva.delete` | `204`; con adelanto, `422` en `adelanto` (se cancela) |
| PUT | `/reservas/{id}/estado` | `reserva.estado` | `200`, `{ data: reserva }` |
| GET | `/sucursales/{id}/salones?fecha=2026-12-24` | `reserva.list` | `200`, `{ data: [salón] }`: los salones privados activos con `padre`, `mesas` y `reservas` (las que lo ocupan ese día: del salón y de sus mesas, `pendiente`, `confirmada` o `sentada`, con `mesa` y `categoria`) |

```json
{
  "nombre": "Ana Torres",
  "telefono": "987654321",
  "personas": 4,
  "fecha": "2026-12-24",
  "hora": "20:00",
  "hora_fin": "22:30",
  "mesa_id": 5,
  "area_id": null,
  "categoria_id": 1,
  "nota": "Torta a las 21:00",
  "adelanto": "50.00",
  "adelanto_metodo": "yape",
  "adelanto_medio_cobro_id": null,
  "adelanto_operacion": "123456"
}
```

- `fecha` no puede haber pasado; `hora` y `hora_fin` en formato `HH:MM`.
- `mesa_id` y `area_id` son opcionales, pero no los dos (`422` en `area_id`). Deben ser de la sucursal (`422`); `area_id` debe ser un salón `privado` y activo.
- `hora_fin`: hasta qué hora. Una menor que `hora` es del día siguiente (un salón de `20:00` a `01:00`); igual a `hora`, `422`. **Obligatoria para un salón** (`422` en `hora_fin`). En una mesa es opcional: sin ella la reserva dura 2 horas y se guarda así (`20:00` → `22:00`).
- **Sin cruces**: una mesa o salón no admite otra reserva `pendiente`, `confirmada` o `sentada` del mismo día cuyo horario se cruce (`422` en `mesa_id`: "Esa mesa ya está reservada a las 20:00 (Ana Torres)."; en `area_id`: "El salón Privado 1 ya está reservado de 20:00 a 23:30 (…)."). Reservar el salón también choca con las reservas de sus mesas, y reservar una de sus mesas, con las del salón. Solo se comparan reservas de la misma `fecha`.
- **Aforo**: en un salón, `personas` no puede pasar su `capacidad` (`422` en `personas`: "El salón Privado 1 recibe hasta 20 personas."). Su `alquiler` y `consumo_minimo` son informativos: no se cargan solos al pedido.
- `categoria_id` (opcional): una de las [categorías de reserva](#categorías-de-reserva) (`422` si no existe).
- Con teléfono, la reserva queda unida al cliente de ese teléfono (o se crea uno).
- Solo se editan las reservas `pendiente` o `confirmada`.

**Adelanto** (opcional): lo que el cliente paga al reservar. Entra como un cobro más, sin comprobante:

- `adelanto` > 0 pide `adelanto_metodo` (`efectivo`, `tarjeta`, `yape`, `plin` o `transferencia`; `422` si falta).
- `efectivo`: entra a la caja abierta de la sucursal como ingreso "Adelanto reserva …"; sin caja abierta, `422` en `adelanto_metodo` y no se guarda la reserva.
- Otro método: si tiene [medio de cobro](#bancos-y-medios-de-cobro) en la sucursal, entra a su cuenta como ingreso de origen `reserva` con `adelanto_operacion` (opcional; repetido en esa cuenta, `422` en `adelanto_operacion`). Con varios medios del método, `adelanto_medio_cobro_id` (`422` si falta). Sin medio, queda solo anotado en la reserva (como un cobro sin medio).
- La reserva guarda `adelanto`, `adelanto_metodo`, `adelanto_medio_cobro_id`, `adelanto_operacion`, `adelanto_estado` (`pendiente`, `aplicado`, `devuelto` o `retenido`), `adelanto_caja_movimiento_id` / `adelanto_cuenta_movimiento_id` y `pedido_id` (al aplicarse).
- Se registra al crear o, si aún no tiene, al editar. Uno ya registrado no cambia: al editar, sus campos se ignoran.
- **Al cobrar**: si el pedido es de la mesa de una reserva `sentada` con adelanto `pendiente` (o de una mesa de su salón), del día en que se abrió el pedido, la caja lo aplica solo: los `pagos` deben sumar lo que queda por pagar **menos el adelanto** (`422` en `pagos` si no; sin pagos si el adelanto lo cubre todo). Se registra como un pago más del pedido con `metodo` `adelanto` (no vuelve a entrar a la caja ni al banco: ya entró al reservar) y la reserva pasa a `aplicado` con su `pedido_id`. Si el adelanto es mayor que la cuenta, se aplica lo que alcanza y el resto no se devuelve en el cobro. `GET /pedidos/{id}/descuentos` trae `adelanto: { reserva_id, nombre, monto } | null`.
- **SUNAT**: el adelanto se trata como un pago previo del mismo pedido. No se emite comprobante al recibirlo; el comprobante del cobro sale por el **total** de la cuenta (el adelanto no lo rebaja), y el ticket lista el pago "Adelanto".

**Estado**: `{ "estado": "confirmada" | "sentada" | "cancelada" | "no_vino", "adelanto": "devolver" | "retener" }`. Nace `pendiente`.

- Si la reserva es de hoy y tiene mesa (o es de un salón, con todas sus mesas), al confirmarla la mesa libre pasa a `reservada`; al sentarse, cancelar o no venir, vuelve a `libre`. Sentarse solo cambia el estado: el pedido lo abre el mozo en la mesa (en un salón, en cualquiera de sus mesas); un salón sin mesas solo cambia de estado.
- Al cancelar o marcar `no_vino` con adelanto `pendiente`, `adelanto` es obligatorio (`422`: "Indica si el adelanto se devuelve o se retiene."). `devolver`: el efectivo sale de la caja abierta (egreso "Devolución adelanto reserva …"; sin caja abierta, `422` en `adelanto`) y lo digital sale de la cuenta a la que entró (egreso de origen `reserva`); sin movimiento (método sin medio), solo se marca. `retener`: la plata se queda donde entró.

### Categorías de reserva

Un catálogo de toda la empresa (cumpleaños, corporativo, aniversario, reunión, otro vienen cargadas).

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/reserva-categorias?desde=2026-12-01&hasta=2026-12-31` | `reserva.list` | `200`, `{ data: { desde, hasta, categorias: [{ id, nombre, color, activo, reservas, personas }], sin_categoria: { reservas, personas } } }` |
| POST | `/reserva-categorias` | `reservacategoria.create` | `201`, `{ data: categoria }` |
| PUT | `/reserva-categorias/{id}` | `reservacategoria.edit` | `200`, `{ data: categoria }` |
| DELETE | `/reserva-categorias/{id}` | `reservacategoria.delete` | `204`; sus reservas quedan sin categoría |

- Campos: `nombre` (obligatorio, único), `color` (opcional, `#rrggbb`) y `activo`.
- El `GET` cuenta, por categoría y en la sucursal, las reservas del periodo (por `fecha`, sin las canceladas) y sus personas. Por defecto, el mes en curso (o el de `?fecha=`). Categorías por nombre.

## Clientes

Comunes a todas las sucursales.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/clientes` | `cliente.list` | `200`, `{ data: [cliente] }` con `pedidos_count` |
| POST | `/clientes` | `cliente.create` | `201`, `{ data: cliente }` |
| PUT | `/clientes/{id}` | `cliente.edit` | `200`, `{ data: cliente }` |
| DELETE | `/clientes/{id}` | `cliente.delete` | `204` |

```json
{
  "tipo_doc": "dni",
  "num_doc": "45678912",
  "nombre": "Ana Torres",
  "telefono": "987654321",
  "email": "ana@correo.pe",
  "direccion": "Av. Larco 345",
  "referencia": "Frente al parque",
  "nota": "Alérgica al maní",
  "limite_credito": "500.00",
  "dias_credito": 15,
  "activo": true
}
```

- `tipo_doc`: `dni` (8 dígitos), `ruc` (11 dígitos), `ce` (6 a 12 caracteres) u `otro` (número opcional). El número no se repite.
- `limite_credito` (opcional): cuánto puede deber a la vez por ventas al crédito; `null` o `0` = sin crédito. `dias_credito` (0 a 365): el plazo de cada venta al crédito.
- Con pedidos, no se borra (`422` en `cliente`): se desactiva.

Se registran solos:

- Al cobrar con boleta o factura a un cliente con documento: se crea o se pone al día su nombre y dirección, y el pedido queda con su `cliente_id`.
- Al crear un pedido para llevar o delivery con teléfono: se busca el cliente por teléfono (y se actualiza su dirección) o se crea uno.

## Proveedores

Un catálogo de la empresa (un proveedor por documento) asignado a las sucursales que le compran: ver [Catálogo de la empresa asignado a sucursales](#catálogo-de-la-empresa-asignado-a-sucursales).

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/proveedores?sucursal=ID` | `proveedor.list` | `200`, `{ data: [proveedor] }` con `compras_count` y `sucursales` |
| POST | `/proveedores` | `proveedor.create` | `201`, `{ data: proveedor }` |
| PUT | `/proveedores/{id}` | `proveedor.edit` | `200`, `{ data: proveedor }` |
| DELETE | `/proveedores/{id}` | `proveedor.delete` | `204` |

```json
{
  "tipo_doc": "ruc",
  "num_doc": "20123456789",
  "razon_social": "Carnes del Sur SAC",
  "nombre_comercial": "Carnes del Sur",
  "rubro": "carnes",
  "telefono": "987654321",
  "email": "ventas@carnesdelsur.pe",
  "direccion": "Av. Industrial 123",
  "contacto": "Luis",
  "dias_credito": 15,
  "activo": true,
  "sucursales": [1, 2]
}
```

- `tipo_doc`: `ruc` (11 dígitos, empieza con 10, 15, 17 o 20), `dni` (8 dígitos) u `otro` (número opcional). El número no se repite.
- `rubro`: `abarrotes`, `carnes`, `verduras`, `bebidas`, `limpieza`, `equipos`, `servicios` u `otro`.
- `dias_credito` calcula el vencimiento de sus compras a crédito.
- `exento_retencion` (booleano, solo RUC): no se le retiene aunque la empresa sea agente de retención (buen contribuyente, agente de retención o de percepción).
- Con compras, no se borra (`422` en `proveedor`): se desactiva.

## Compras

Lo que una sucursal compra. Los insumos entran al stock como lotes (con motivo `Compra #id` en el kardex) y su costo pasa a ser el último pagado. Los bienes (ítems sin `insumo_id`) se dan de alta en Activos fijos con categoría `otro`.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/compras` | `compra.list` | `200`, `{ data: [compra] }` con `proveedor`, `user`, `items` y `pagos` (las últimas 500) |
| GET | `/compras/{id}` | `compra.list` | `200`, `{ data: compra }` |
| POST | `/sucursales/{id}/compras` | `compra.create` | `201`, `{ data: compra }` |
| POST | `/compras/{id}/pagos` | `compra.pagar` | `201`, `{ data: pago }` |
| POST | `/compras/{id}/anulacion` | `compra.anular` | `200`, `{ data: compra }` |
| POST | `/compras/{id}/detraccion` | `compra.pagar` | `201`, `{ data: compra }` |
| POST | `/compras/{id}/retencion` | `compra.pagar` | `200`, `{ data: compra }` |

**Registrar**

```json
{
  "proveedor_id": 2,
  "tipo_doc": "factura",
  "numero": "F001-77",
  "fecha": "2026-12-08",
  "condicion": "contado",
  "metodo": "efectivo",
  "desde_caja": true,
  "nota": "",
  "items": [
    { "insumo_id": 3, "cantidad": "10", "costo": "9.50", "vence_en": "2026-12-15", "codigo": "L-1" },
    { "descripcion": "Licuadora", "unidad": "und", "cantidad": "1", "costo": "250" }
  ]
}
```

- `tipo_doc`: `factura` (exige `numero`), `boleta`, `ticket`, `guia` o `ninguno`. El número se guarda en mayúsculas y no se repite para el mismo proveedor.
- `fecha`: por defecto hoy; no puede ser futura.
- `condicion: "contado"` exige `metodo` (`efectivo`, `tarjeta`, `yape`, `plin` o `transferencia`) y se registra pagada.
- `desde_caja: true` (solo contado en efectivo) registra el egreso en la caja abierta de la sucursal. Sin caja abierta, `422` en `desde_caja`.
- `proveedor_id` y los `insumo_id` deben estar asignados a la sucursal (`422` en `proveedor_id` o `items.N.insumo_id`).
- `condicion: "credito"` exige `proveedor_id`. `vence_en` es opcional: por defecto, la fecha más los `dias_credito` del proveedor.
- `costo` es por unidad; `subtotal` y `total` los calcula el servidor. Los perecibles exigen `vence_en` futuro.

- Solo con factura (opcionales): `igv` (el IGV del comprobante; menor que el total), `detraccion_codigo` y `detraccion_porcentaje` (ver abajo).

La compra trae `total`, `igv`, `pagado`, `estado` (`registrada` o `anulada`) y `requerimiento_id` si viene de uno. Lo que se debe al proveedor es `total - detraccion_monto - retencion_monto - pagado`; al contado se registra pagado solo eso.

**Pagar**

`{ "metodo": "yape", "monto": "50", "desde_caja": false, "nota": "" }`

- El monto no puede pasar de lo que se debe.
- `desde_caja` solo con `efectivo` y caja abierta.

**Anular**

`{ "motivo": "Registrada por error" }`

- Los insumos salen del lote que abrieron; los bienes se dan de baja.
- El efectivo pagado desde una caja que sigue abierta vuelve a ella como ingreso.
- Si la detracción ya se depositó, ese movimiento del banco también se anula.

### Detracciones y retenciones en compras

**Detracción (SPOT).** Una factura de un bien o servicio sujeto lleva `"detraccion_codigo": "037"` (del [catálogo](#catálogo-de-detracciones)). `detraccion_porcentaje` es opcional y reemplaza el % del catálogo.

- Solo con `tipo_doc: "factura"` y un proveedor con RUC; si no, `422` en `detraccion_codigo` / `proveedor_id`. Un código inexistente o inactivo, `422` en `detraccion_codigo`.
- Aplica cuando el total pasa el mínimo del código (S/ 700 casi siempre); si no, `422` ("La detracción de … aplica desde S/ 700.00.").
- `detraccion_monto` = total × % redondeado a soles enteros (así se deposita en el Banco de la Nación). Ejemplo: factura de S/ 1,180 con código 037 (12 %) → detracción S/ 142.00 y al proveedor S/ 1,038.00.
- Al proveedor se le paga el neto; la detracción queda aparte, pendiente hasta registrar su depósito.

**Depositar la detracción** (`POST /compras/{id}/detraccion`):

`{ "cuenta_id": 3, "operacion": "000555", "constancia": "000123456789", "fecha": "2026-12-09" }`

- `cuenta_id` (obligatoria): la cuenta de [Bancos](#bancos-y-medios-de-cobro) de la que sale. Se registra en ella un egreso con origen `detraccion` y concepto `Detracción compra #id · proveedor`.
- `operacion`: N° de operación, obligatorio igual que en los pagos desde un banco (`422` en `operacion` si falta o ya está en esa cuenta).
- `constancia`: N° de la constancia de depósito (4 a 20 letras, números o guiones; se guarda en mayúsculas).
- `fecha`: por defecto hoy; no puede ser futura. Se guarda en `detraccion_fecha` y es la que va al Registro de Compras.
- Una compra anulada, sin detracción o ya depositada: `422` en `constancia`.

**Retención.** Si la empresa es agente de retención (ver [Configuración](#configuración-administrador)), a una factura de más de `retencion_minimo` (S/ 700) de un proveedor con RUC se le retiene `retencion_tasa` (3 %) del total, con 2 decimales. No se retiene a un proveedor con `exento_retencion: true` (buen contribuyente, agente de retención o de percepción), ni a una compra con detracción, ni a boletas u otros documentos. La compra guarda `retencion_porcentaje` y `retencion_monto`.

**Comprobante de retención** (`POST /compras/{id}/retencion`): `{ "comprobante": "R001-15", "fecha": "2026-12-09" }`. Serie `R` + 3 caracteres y número; se guarda en mayúsculas en `retencion_comprobante` y no se repite entre compras. Si a la compra no se le retuvo, `422` en `comprobante`.

### Órdenes de compra

Compra central a un proveedor para una o varias sucursales. Cada ítem (un insumo) se reparte en `destinos`: cuánto va a cada sucursal. Estados: `borrador` → `aprobada` → `enviada` → `parcial` / `recibida`; o `anulada`.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/ordenes-compra` | `ordencompra.list` | `200`, `{ data: [orden] }` (las 300 últimas; `?estado=enviada` filtra) |
| POST | `/ordenes-compra` | `ordencompra.create` | `201`, `{ data: orden }` |
| GET | `/ordenes-compra/{id}` | `ordencompra.list` | `200`, `{ data: orden }` |
| PUT | `/ordenes-compra/{id}` | `ordencompra.edit` | `200`, `{ data: orden }` |
| DELETE | `/ordenes-compra/{id}` | `ordencompra.delete` | `204` |
| GET | `/ordenes-compra/{id}/pdf` | `ordencompra.list` | `200`, PDF A4 para el proveedor |
| POST | `/ordenes-compra/{id}/aprobacion` | `ordencompra.aprobar` | `200`, `{ data: orden }` |
| POST | `/ordenes-compra/{id}/envio` | `ordencompra.edit` | `200`, `{ data: orden }` |
| POST | `/ordenes-compra/{id}/recepciones` | `ordencompra.recibir` | `201`, `{ data: orden }` |
| POST | `/ordenes-compra/{id}/anulacion` | `ordencompra.anular` | `200`, `{ data: orden }` |

Crear o editar (editar solo un `borrador`, si no `422` en `orden`):

```json
{
  "proveedor_id": 2,
  "condicion": "credito",
  "entrega_en": "2026-12-15",
  "nota": "Entregar en la mañana",
  "requerimientos": [4, 9],
  "items": [
    { "insumo_id": 7, "costo": "4.50", "destinos": [{ "sucursal_id": 1, "cantidad": "10" }, { "sucursal_id": 3, "cantidad": "5" }] }
  ]
}
```

- `condicion`: `contado` o `credito` (la que se propone al registrar las recepciones). `costo` por unidad; sin él, el costo del insumo. `total` lo calcula el servidor.
- Sin repetir insumo (`422` en `items.N.insumo_id`) ni sucursal en un ítem (`422` en `items.N.destinos.M.sucursal_id`); `cantidad` mayor que 0.
- `requerimientos` (solo al crear): requerimientos **aprobados** que la orden consolida (si no, `422` en `requerimientos`). Sin `items`, la orden se arma sola con sus insumos: un ítem por insumo, con lo aprobado de cada sucursal y el costo pedido. Los bienes (sin insumo) no entran. Los requerimientos pasan a `atendido`; vuelven a `aprobado` si la orden se elimina o se anula.
- Quien tiene una sucursal fija solo compra para ella (`422` en `items.N.destinos.M.sucursal_id`), solo ve las órdenes que le llevan algo (las demás dan `404`) y no edita ni anula las que van también a otras (`422` en `orden`).

**Aprobar** (sin cuerpo): solo un `borrador`. **Enviar** (sin cuerpo): solo una `aprobada`; queda `enviada` al proveedor. Si no, `422` en `orden`.

**Recibir** (lo que llegó a una sucursal; solo una orden `enviada` o `parcial`, si no `422` en `orden`):

```json
{
  "sucursal_id": 3,
  "tipo_doc": "factura",
  "numero": "F001-120",
  "condicion": "credito",
  "items": [
    { "destino_id": 15, "cantidad": "6" },
    { "destino_id": 16, "cantidad": "5", "costo": "9.20", "vence_en": "2026-12-20", "codigo": "L-7" }
  ]
}
```

- Cada recepción registra **una compra** en la sucursal que recibe, con el proveedor de la orden y nota "Orden de compra #id": los mismos campos que [registrar una compra](#compras) (`tipo_doc`, `numero`, `fecha`, `condicion`, `vence_en`, `metodo`, `desde_caja`, `cuenta_id`, `operacion`, `pagos`, `igv`, `detraccion_codigo`, `detraccion_porcentaje`) y sus reglas. A crédito va a cuentas por pagar; detracción y retención funcionan igual.
- `destino_id`: un destino de la orden para esa sucursal (si no, `422` en `items.N.destino_id`; si la orden no lleva nada a esa sucursal, `422` en `sucursal_id`). `cantidad` hasta lo que falta (`422` en `items.N.cantidad`: "Solo falta recibir 4 kg."); las líneas en 0 se omiten y sin ninguna, `422` en `items`. `costo` por defecto el de la orden. Los perecibles exigen `vence_en` (`422` en `items.N.vence_en`).
- Lo recibido entra al stock de la sucursal como lote (kardex "Compra #id · OC #id"); el proveedor y los insumos quedan asignados a ella. Los requerimientos consolidados anotan su `cantidad_recibida`.
- Con todo recibido la orden queda `recibida`; con parte, `parcial`.
- Si se anula la compra de una recepción, lo recibido se descuenta: la orden vuelve a `parcial` o `enviada`.

**Anular:** `{ "motivo": "El proveedor no tiene stock" }` (obligatorio). Una orden `borrador`, `aprobada` o `enviada`. Si ya llegó algo (`parcial` o `recibida`), `422` en `motivo`: primero se anulan las compras de sus recepciones. Ya anulada: `422` en `motivo`.

- Orden: `{ id, proveedor_id, user_id, estado, fecha, entrega_en, condicion, nota, total, aprobado_por, aprobado_en, enviado_por, enviado_en, anulado_por, anulado_en, motivo_anulacion }` con `proveedor`, `user`, `aprobador`, `enviador`, `anulador`, `items`, `requerimientos` y `recepciones` (con `sucursal`, `user` y `compra`).
- Ítem: `{ id, insumo_id, descripcion, unidad, cantidad, costo, subtotal, insumo, destinos }`. Destino: `{ id, sucursal_id, cantidad, recibida, sucursal }`; lo pendiente es `cantidad - recibida`.

## Gastos

Lo que la sucursal paga y no es mercadería.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/gastos` | `gasto.list` | `200`, `{ data: [gasto] }` con `proveedor`, `user` y `pagos` (los últimos 1000) |
| POST | `/sucursales/{id}/gastos` | `gasto.create` | `201`, `{ data: gasto }` |
| POST | `/gastos/{id}/anulacion` | `gasto.anular` | `200`, `{ data: gasto }` |

**Registrar**

```json
{
  "categoria": "servicios",
  "concepto": "Recibo de luz de noviembre",
  "monto": "180.50",
  "fecha": "2026-12-08",
  "metodo": "efectivo",
  "desde_caja": true,
  "proveedor_id": null,
  "tipo_doc": "boleta",
  "numero": "B001-55"
}
```

- `categoria`: `servicios`, `alquiler`, `sueldos`, `mantenimiento`, `impuestos`, `marketing`, `transporte`, `limpieza` u `otro`.
- `fecha`: por defecto hoy; no puede ser futura.
- `desde_caja: true` (solo `efectivo`) registra el egreso en la caja abierta. Sin caja abierta, `422` en `desde_caja`.
- `tipo_doc` (por defecto `ninguno`), `numero` y `proveedor_id` son opcionales.

**Anular**

`{ "motivo": "Duplicado" }`. Si salió de una caja que sigue abierta, el efectivo vuelve a ella.

## Para llevar y delivery

Pedidos sin mesa. Después de crearlos siguen el mismo camino que uno de mesa:
`/pedidos/{id}/envios`, `/pedidos/{id}/cuenta` y el cobro en caja.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/llevar` | `pedido.list` | `200`, `{ data: [pedido] }`: los `abierto` o `por_cobrar`, con `user` e `items` |
| POST | `/sucursales/{id}/llevar` | `pedido.create` | `201`, `{ data: pedido }` |

Crear: `{ "tipo": "llevar" | "delivery", "cliente_id": 4, "cliente_nombre": "Ana", "telefono": "987654321", "direccion": "Av. Larco 345", "zona_id": 2 }`.

- `cliente_id` es opcional. Sin él, si hay teléfono, el pedido se une al cliente de ese teléfono o se crea uno (ver [Clientes](#clientes)).

- `cliente_nombre` es obligatorio (hasta 150 caracteres).
- En `delivery`, `telefono` y `direccion` también son obligatorios. En `llevar`, el teléfono es opcional y la dirección no se guarda.
- El pedido tiene `tipo` (`mesa`, `llevar` o `delivery`), `mesa_id: null` y `personas: 1`.
- `zona_id` (opcional, solo `delivery`): una zona activa de la sucursal (si no, `422` en `zona_id`). El pedido toma su tarifa en `envio`. Un delivery empieza con `reparto: "preparando"` (ver [Delivery](#delivery)).

## Delivery

### Zonas de reparto

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/zonas` | `zona.list` | `200`, `{ data: [zona] }` (activas o no) |
| POST | `/sucursales/{id}/zonas` | `zona.create` | `201`, `{ data: zona }` |
| PUT | `/zonas/{id}` | `zona.edit` | `200`, `{ data: zona }` |
| DELETE | `/zonas/{id}` | `zona.delete` | `204` |

Cuerpo: `{ "nombre": "Miraflores", "tarifa": "5", "minutos": 25, "activo": true }`.

- `nombre` es obligatorio y no se repite en la sucursal. `tarifa` es el costo de envío (0 = gratis). `minutos` es la demora estimada.
- Una zona con pedidos no se borra (`422` en `zona`): se desactiva.

### Pedidos en reparto

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/delivery` | `reparto.list` | `200`, `{ data: [pedido], repartidores: [empleado] }` |
| PUT | `/pedidos/{id}/reparto` | `reparto.estado` | `200`, `{ data: pedido }` |

- `data`: los delivery sin cobrar o sin entregar, más todos los de hoy, con `zona`, `repartidor` e `items`.
- `repartidores`: los empleados activos de la sucursal con cargo `delivery`.
- Cada pedido trae `envio`, `zona_id`, `repartidor_id`, `reparto` (`preparando`, `en_camino` o `entregado`), `salio_en` y `entregado_en`.

Mover: `{ "estado": "en_camino", "repartidor_id": 7, "zona_id": 2 }`. Se manda siempre el repartidor y la zona que debe quedar.

- `en_camino` y `entregado` necesitan `repartidor_id`, un empleado activo de la misma sucursal (`422` en `repartidor_id`).
- Cambiar `zona_id` cambia el `envio`; ya cobrada la cuenta no se puede (`422` en `zona_id`).
- `salio_en` se marca al pasar a `en_camino` y `entregado_en` al pasar a `entregado`. Volver a `preparando` las borra.
- El delivery se cobra en caja como cualquier pedido: antes (pago adelantado) o al volver el repartidor (contra entrega).

## Marketing

### Promociones

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/promociones` | `promocion.list` | `200`, `{ data: [promocion] }` |
| POST | `/promociones` | `promocion.create` | `201`, `{ data: promocion }` |
| PUT | `/promociones/{id}` | `promocion.edit` | `200`, `{ data: promocion }` |
| DELETE | `/promociones/{id}` | `promocion.delete` | `204` |

```json
{ "nombre": "Happy hour", "tipo": "porcentaje", "porcentaje": "20", "precio": null, "alcance": "categoria",
  "categoria_id": 3, "producto_id": null, "canales": ["mesa", "qr"],
  "sucursal_id": 1, "dias": [1, 2, 3, 4, 5], "hora_desde": "17:00", "hora_hasta": "19:00",
  "desde": "2026-12-01", "hasta": null, "activo": true }
```

- `tipo` (opcional, `porcentaje` por defecto):
  - `porcentaje`: rebaja `porcentaje` (1 a 100) del subtotal del plato (con sus extras).
  - `precio_fijo`: el plato sale a `precio` (obligatorio, 0 o más); los extras de lo elegido se cobran aparte. Si el precio del canal ya es menor, no rebaja nada. Solo con `alcance` `categoria` o `producto` (`422` en `alcance`).
  - `dos_por_uno`: entre los platos de la cuenta a los que les toca (aunque vengan en rondas distintas), se ordenan las unidades de la más cara a la más barata y la segunda de cada par sale gratis. Una unidad sin pareja paga completo.
- `alcance`: `todo`, `categoria` (pide `categoria_id`) o `producto` (pide `producto_id`).
- `canales` (opcional): lista de `mesa` (salón), `llevar`, `delivery` y `qr` (carta QR); vacía o con todos, vale en todos. Se devuelve como texto `"mesa,qr"` o `null`. `422` en `canales.N` si alguno no existe.
- `sucursal_id` null: todas las sucursales (solo con `alcance` `todo`). Con `categoria` o `producto` la sucursal es obligatoria y la categoría o el producto deben ser de su carta (si no, `422`). `dias` del 1 (lunes) al 7 (domingo); vacío, todos (se devuelve como texto `"1,2,3"` o `null`).
- Horas `HH:MM`; `hora_desde` igual a `hora_hasta` da `422`. Si `hora_desde` > `hora_hasta`, cruza la medianoche: la madrugada cuenta como parte del día en que empezó (una de viernes 22:00–02:00 vale el sábado a la 01:30, pero no el viernes a la 01:30). `hora_desde` entra, `hora_hasta` ya no (17:00–19:00 vale de 17:00 a 18:59). Fechas opcionales (también por el día en que empezó el horario).
- Se aplica **sola**, según la hora en que se **pidió** cada plato y su canal (el `canal` del plato; un pedido QR confirmado cuenta como `qr`). A cada plato le toca la promoción que más le rebaja (un 2x1 cuenta como la mitad del plato para elegir); no se suman entre sí.
- Cada plato guarda `promocion` y `promocion_descuento` al enviarse (se recalcula con cada ronda y al cobrar), así el pedido muestra el precio normal y el rebajado. Al cobrar, la suma va en `promocion_descuento` del pedido (parte de `descuento`) y en el comprobante cada plato sale ya con su rebaja; el resto del descuento (cupón, manual, puntos) se reparte entre las líneas. El total y el IGV del comprobante cuadran con lo cobrado.

### Cupones

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/cupones?sucursal=ID` | `cupon.list` | `200`, `{ data: [cupon] }` con `sucursales` |
| POST | `/cupones` | `cupon.create` | `201`, `{ data: cupon }` |
| PUT | `/cupones/{id}` | `cupon.edit` | `200`, `{ data: cupon }` |
| DELETE | `/cupones/{id}` | `cupon.delete` | `204` |

```json
{ "codigo": "BIENVENIDA", "descripcion": null, "tipo": "monto", "valor": "5", "minimo": "30", "usos_max": 100,
  "desde": null, "hasta": "2026-12-31", "activo": true, "sucursales": [1, 2] }
```

- Un cupón vale solo en las sucursales asignadas (al menos una). Ver [Catálogo de la empresa asignado a sucursales](#catálogo-de-la-empresa-asignado-a-sucursales).

- `codigo`: 3 a 30 letras, números, `-` o `_`; se guarda en mayúsculas y no se repite. Al cobrar no importa si viene en minúsculas.
- `tipo`: `porcentaje` (hasta 100) o `monto` (nunca descuenta más que la cuenta). `minimo`: la cuenta (ya con promociones) desde la que vale.
- `usos_max` null: sin límite. `usos` cuenta los cobros que lo usaron.
- Al cobrar, un cupón que no existe, está apagado, no vale en la sucursal del pedido ("Ese cupón no vale en esta sucursal."), fuera de fechas, agotado o bajo el mínimo da `422` en `cupon` con el motivo.
- Uno ya usado no se borra (`422` en `cupon`): se desactiva.

### Puntos de clientes

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/puntos` | `puntos.list` | `200`, `{ data: { programa, clientes, movimientos } }` |
| PUT | `/puntos/programa` | `puntos.config` | `200`, `{ data: programa }` |
| POST | `/clientes/{id}/puntos` | `puntos.movimiento` | `200`, `{ data: cliente }` con sus `puntos` |

- Programa: `{ "activo": true, "soles_por_punto": "10", "valor_punto": "0.10", "minimo_canje": 50 }`. Gana 1 punto por cada `soles_por_punto` pagados en platos (sin envío ni propina); cada punto vale `valor_punto` al canjear, desde `minimo_canje` puntos.
- Los puntos van al cliente del cobro: `cliente_id`, o el del pedido (para llevar/delivery), o el del comprobante con documento.
- Canjear (`puntos` en el cobro) pide el programa encendido, el cliente y que tenga esos puntos (`422` en `puntos`).
- Ajuste a mano: `{ "puntos": -20, "nota": "Corrección" }`. El cliente no puede quedar en negativo.
- `clientes`: los que tienen puntos, de más a menos. `movimientos`: los últimos 300 (`tipo` `ganado`, `canjeado` o `ajuste`), con `cliente` y `user`.
- Cada cliente trae `puntos` en [Clientes](#clientes).

## Historial de ventas

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/ventas` | `venta.list` | `200`, `{ data: [pedido], resumen, filtros }` |

Filtros en la URL, todos opcionales:

- `desde` y `hasta` (`AAAA-MM-DD`, hora de Perú). Por defecto, hoy.
- `tipo`: `mesa`, `llevar` o `delivery`.
- `estado`: `pagado` o `anulado`. Sin él, trae los dos.

Cada pedido (hasta 1000, del más nuevo al más antiguo) viene con `mesa`, `user`, `pagos`, `comprobantes` e `items_count`.

`resumen`: `vendido` (lo cobrado: total − descuento + propina), `pedidos` (cobrados), `anulados`,
`promedio` (ticket promedio), `propinas` y `por_metodo` (`{ "efectivo": "120.00", "yape": "45.00" }`).

## Cocina (KDS)

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/cocina` | `cocina.list` | `200`, `{ data: [plato] }`: lo `enviado`, `preparando` o `listo` de las últimas 24 h, del más antiguo al más nuevo, cada uno con `pedido` (y su `mesa` y `user`) |
| PUT | `/pedido-items/estado` | ver abajo | `200`, `{ data: [plato] }` con los platos que cambiaron |

Cambiar estado: `{ "items": [12, 13], "estado": "listo" }`.

- `preparando`, `listo` y volver a `enviado` piden `cocina.preparar`; `entregado` pide `pedido.create` (el mesero).
- Pasos válidos: `enviado` ⇄ `preparando` ⇄ `listo` → `entregado` (de `listo` también se vuelve a `enviado`; se puede entregar desde cualquier estado de cocina).
- Los platos que ya no están en un estado del que se pueda pasar (otro cocinero los movió) se saltan. Si no queda ninguno: `422` en `items`.
- Cada plato guarda `preparando_en`, `listo_en` y `entregado_en`.
- Agrupa los platos por `pedido_id` + `ronda` para mostrar cada comanda; filtra por `estacion_id` para una estación (las estaciones de la sucursal salen de `GET /sucursales/{id}/estaciones`).

## Caja y cobro (cajero)

Cada sucursal tiene como máximo **una caja abierta** (un turno). Las cuentas se cobran en la caja abierta de la sucursal del pedido.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/caja` | `caja.list` | `200`, `{ data: turno, apertura, denominaciones }`; `data` es `null` si la caja está cerrada |
| POST | `/sucursales/{id}/caja` | `caja.abrir` | `201`, `{ data: caja }`. `422` si ya hay una abierta |
| POST | `/cajas/{id}/movimientos` | `caja.movimiento` | `201`, `{ data: movimiento }` |
| POST | `/cajas/{id}/cierre` | `caja.cerrar` | `200`, `{ data: caja }` con `monto_esperado`, `monto_contado`, `arqueo` y `fondo_siguiente` |
| POST | `/pedidos/{id}/cobro` | `pedido.cobrar` | `200`, `{ data: pedido }` con sus `pagos`. El pedido pasa a `pagado` y la mesa queda `libre` |

Los montos van como texto con punto decimal (`"25.50"`); también se aceptan números. Las respuestas los devuelven como texto.

Abrir caja:

```json
{ "monto_inicial": "80.00", "desde_boveda": "50.00", "nota": null }
```

- `monto_inicial`: el sencillo que hay en el cajón. Debería ser el fondo que dejó el cierre anterior (`apertura.fondo_anterior`); si es otro monto, `nota` es obligatoria (`422` en `nota`: "En el cierre anterior quedaron S/ 80.00 de fondo: explica la diferencia."). Se guarda como `nota_apertura`.
- `desde_boveda` (opcional): lo que se trae de la [bóveda](#bancos-y-medios-de-cobro) de la sucursal. Sale de ella (egreso de origen `apertura`, con `caja_id`) y se suma: la caja empieza con `monto_inicial` = fondo + `desde_boveda`, y guarda `desde_boveda`. Si la bóveda no lo tiene, `422` en `desde_boveda`.
- `apertura` (en el `GET`): `{ "fondo_anterior": "80.00" | null, "boveda": "121.50" }`, el fondo del último cierre y el saldo de la bóveda. `denominaciones`: `["200", "100", "50", "20", "10", "5", "2", "1", "0.50", "0.20", "0.10"]`.

Ingreso o egreso de efectivo: `{ "tipo": "egreso", "monto": "12.00", "concepto": "Compra de hielo" }`. `tipo` es `ingreso` o `egreso`.

Cerrar caja:

```json
{
  "monto_contado": "201.50",
  "arqueo": [{ "denominacion": "200", "cantidad": 1 }, { "denominacion": "0.50", "cantidad": 3 }],
  "fondo": "80.00",
  "nota": "opcional"
}
```

- El servidor calcula `monto_esperado` = fondo inicial + ventas en efectivo + ingresos − egresos.
- `arqueo` (opcional): el conteo por billetes y monedas, cada denominación una vez (otra o repetida: `422` en `arqueo.N.denominacion`). Su total debe ser `monto_contado`; si no, `422` en `monto_contado` ("El conteo por billetes y monedas suma S/ …"). Se guarda sin las de cantidad 0; sin conteo, `arqueo` es `null`.
- `fondo` (opcional): lo que se deja en la caja para el siguiente turno, entre 0 y `monto_contado` (`422` en `fondo`). Sin él, `0`: todo lo contado va a la bóveda. Se guarda como `fondo_siguiente`.
- Lo demás (`monto_contado` − `fondo`) entra a la bóveda de la sucursal como ingreso de origen `cierre` con `caja_id` y concepto "Cierre de caja #id". La bóveda se crea con el primer cierre que le deja efectivo.

Cobrar una cuenta (el pedido debe tener platos; puede estar `abierto` o `por_cobrar`):

```json
{
  "descuento": "5.00",
  "propina": "10.00",
  "pagos": [
    { "metodo": "efectivo", "monto": "30.00", "recibido": "50.00" },
    { "metodo": "yape", "monto": "25.00" }
  ]
}
```

- `metodo`: `efectivo`, `tarjeta`, `yape`, `plin`, `transferencia` o `credito`. El pago `adelanto` no se manda: lo agrega el servidor si la cuenta tiene el adelanto de una [reserva](#reservas).
- `credito`: esa parte la queda debiendo el cliente y no entra a la caja ni a un banco; se registra como [cuenta por cobrar](#cuentas-por-cobrar) (con el comprobante, si hay). Pide el cliente (`cliente_id`, el del pedido o el del comprobante): sin él, `422` en `cliente_id`; si no tiene crédito (sin `limite_credito` o inactivo), `422` en `cliente_id`; si pasa lo que le queda (`limite_credito` − lo que ya debe), `422` en `pagos` ("Pasa el crédito de … : le quedan S/ …"). En cualquiera de esos casos no se cobra nada. Se combina con otros pagos.
- La suma de los `monto` debe ser exactamente lo que queda por pagar (menos el adelanto de la reserva, si hay); si no, `422` en `pagos` (el mensaje dice cuánto es). Sin pagos, `422` en `pagos` ("Agrega al menos un pago."), salvo que el adelanto cubra toda la cuenta. En un delivery, el comprobante lleva el envío como la línea "Servicio de delivery".
- Opcionales: `"cupon": "BIENVENIDA"`, `"cliente_id": 4` y `"puntos": 40` (ver [Marketing](#marketing)).
- El descuento total del pedido se arma así, cada parte sobre lo que deja la anterior: promociones (solas) → cupón → `descuento` (a mano) → puntos canjeados. Lo que queda por pagar es `total - descuento total + envio + propina`.
- El pedido guarda `descuento` (el total), `promocion_descuento`, `cupon_id`, `cupon_descuento`, `puntos_canjeados` y `puntos_ganados`.
- Antes de cobrar, `GET /pedidos/{id}/descuentos?cupon=BIENVENIDA&cliente_id=4` (`pedido.cobrar`) devuelve `{ data: { promociones: [{ nombre, monto }], promocion, cupon_descuento | cupon_error, cliente: { id, nombre, puntos } | null, programa } }` para mostrar el cálculo; si el cliente tiene crédito, también `credito: { limite, disponible, dias }`.
- `recibido` (opcional, solo en efectivo) es lo que entrega el cliente; el `vuelto` se calcula. Si no alcanza: `422` en `pagos.N.recibido`.
- `operacion` (opcional, sin efectivo): el N° de operación de Yape, Plin, la tarjeta o la transferencia. Si el método tiene [medio de cobro](#bancos-y-medios-de-cobro), el pago entra a su cuenta como movimiento `venta` con ese número; si el número ya está en esa cuenta, `422` en `pagos.N.operacion`.
- `medio_cobro_id` (sin efectivo): a cuál medio entró. Si el método tiene un solo medio activo en la sucursal se usa ese; si tiene varios y falta, `422` en `pagos.N.medio_cobro_id` ("Elige a cuál Yape entró."); un medio de otra sucursal, de otro método o inactivo, también `422`. El pago guarda `medio_cobro_id`. El turno de caja (`GET /sucursales/{id}/caja` en la web) trae los `medios` activos de la sucursal.
- Para dividir la cuenta (por comensal o en partes iguales) se mandan varios pagos.
- Sin caja abierta: `422` en `pedido` con "Abre la caja antes de cobrar.". Una cuenta ya cobrada: `422` en `pedido`.

El turno (`GET /sucursales/{id}/caja`) trae:

- `caja`: la caja abierta.
- `resumen`: `inicial`, `por_metodo` (`{ "efectivo": "30.00", "yape": "25.00" }`, con `credito` si se fió algo y `adelanto` si se aplicaron adelantos de reservas), `ventas`, `cuentas`, `descuentos`, `propinas`, `ingresos`, `egresos` y `efectivo_esperado`.
- `movimientos`: los ingresos y egresos, del más reciente al más antiguo.
- `cobrados`: los pedidos cobrados, con su `mesa` y sus `pagos`.

### Cierres de caja (historial)

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/cierres-caja` | `caja.list` | `200`, `{ data: [cierre], resumen, por_dia, filtros, cajeros }` |
| GET | `/cajas/{id}/cierre` | `caja.list` | `200`, `{ data: detalle }`. Una caja aún abierta: `404` |
| GET | `/cajas/{id}/cierre/archivos/{formato}` | `caja.list` | El cierre impreso en PDF (`application/pdf`): `formato` es `ticket` (80 mm) o `a4`. Caja abierta u otro formato: `404` |

Filtros en la URL, todos opcionales:

- `desde` y `hasta` (`AAAA-MM-DD`, hora de Perú), por la fecha de apertura del turno. Por defecto, los últimos 7 días (hoy y los 6 anteriores).
- `cajero`: id del usuario que abrió la caja (`cajeros` trae `[{ id, nombre }]`: quienes abrieron alguna caja en la sucursal).
- `diferencia=true`: solo los turnos cerrados en los que lo contado no fue lo esperado.

Cada `cierre` (hasta 500, del más reciente al más antiguo) es la caja con `user` (quien la abrió) y `cerrador` (quien la cerró), más:

- `ventas`: lo cobrado en el turno (todos sus pagos, con la parte al crédito).
- `diferencia`: `monto_contado` − `monto_esperado` (negativa si faltó, `"0.00"` si cuadró).
- `a_boveda`: `monto_contado` − `fondo_siguiente`, lo que el cierre mandó a la bóveda.

La caja que sigue abierta también sale (con `estado: "abierta"`), con `diferencia` y `a_boveda` en `null`.

`resumen` y cada día de `por_dia` (`fecha`, del más reciente al más antiguo) traen `turnos`, `ventas`, `esperado`, `contado`, `faltantes` y `sobrantes` (la suma de lo que faltó y de lo que sobró, ambos en positivo) y `a_boveda`. Lo esperado, contado, faltantes, sobrantes y bóveda son solo de los turnos cerrados.

El `detalle` trae:

- `caja`: con `user`, `cerrador`, `sucursal`, `arqueo` (`[{ denominacion, cantidad }]` o `null`), `fondo_siguiente`, `nota_apertura` y `nota`.
- `resumen`: el mismo del turno (`por_metodo`, `ventas`, `cuentas`, `ingresos`, `egresos`, `efectivo_esperado`…).
- `movimientos`: los ingresos y egresos de efectivo, con su `concepto` y `user`.
- `boveda`: los movimientos de la bóveda del turno (`origen` `apertura` si se trajo efectivo al abrir, `cierre` si se mandó al cerrar).

Quien tiene sucursal fija solo ve los cierres de su sucursal: los de otra responden `404`.

## Comprobantes y facturación electrónica

Al cobrar se puede emitir una **nota de venta** (`NV`, interna), una **boleta** (`03`) o una **factura** (`01`). Boletas y facturas se firman y se envían a SUNAT en el mismo cobro. Si SUNAT no responde, la cuenta igual queda cobrada y el comprobante queda en `error` para reenviarlo.

Para emitir, agrega `comprobante` al cobro (sin `comprobante`, o con `tipo` vacío, se cobra sin comprobante):

```json
{
  "pagos": [{ "metodo": "tarjeta", "monto": "45.00" }],
  "descuento": "5.00",
  "comprobante": {
    "tipo": "01",
    "cliente_num_doc": "20100066603",
    "cliente_nombre": "Cliente SAC",
    "cliente_direccion": "Av. Lima 456"
  }
}
```

- `cliente_tipo_doc` (opcional): `1` DNI, `6` RUC, `4` carné de extranjería. Si falta, 11 dígitos es RUC y si no, DNI.
- Factura: RUC y razón social obligatorios (`422` en `comprobante.cliente_num_doc` / `comprobante.cliente_nombre`).
- Boleta o nota de venta sin documento: sale a "CLIENTES VARIOS". Una boleta de más de S/ 700 necesita documento.
- Sin facturación configurada, o sin serie de ese tipo en la sucursal: `422` en `comprobante.tipo`.
- Los precios de la carta incluyen IGV: el total del comprobante es `total - descuento` (la propina no entra).
- La respuesta del cobro trae `comprobantes` con el comprobante emitido y su `estado`.
- Para imprimirlo, pide su PDF en `ticket` (80 mm, con mesa, pagos y vuelto) o `a4`. Boletas y facturas llevan el QR y el resumen (hash) que exige SUNAT.
- Factura con detracción: `"detraccion_codigo": "037"` en `comprobante`. Solo factura (`422` en `comprobante.detraccion_codigo` si es otro tipo), con la cuenta de detracciones configurada y un total que pase el mínimo del código. El comprobante guarda `detraccion_codigo`, `detraccion_porcentaje`, `detraccion_monto` (redondeado a soles) y `detraccion_cuenta`. El XML sale con tipo de operación `1001`, la leyenda `2006` ("Operación sujeta a detracción") y `PaymentMeans` / `PaymentTerms` con la cuenta del Banco de la Nación, el código, el % y el monto. El cobro se registra igual por el total: el depósito que hace el cliente no se descuenta.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales/{id}/comprobantes` | `comprobante.list` | `200`, `{ data: [comprobante] }`: boletas, facturas y notas de venta (los 500 últimos), cada una con sus `notas` |
| GET | `/sucursales/{id}/notas` | `comprobante.list` | `200`, `{ data: [nota] }`: notas de crédito y débito (las 500 últimas), cada una con el comprobante que modifica en `afectado` |
| GET | `/comprobantes/{id}` | `comprobante.list` | `200`, `{ data: comprobante }` con sus `lineas` |
| POST | `/comprobantes/{id}/envio` | `comprobante.enviar` | `200`, `{ data: comprobante }`. Reenvía uno en `pendiente` o `error`; si SUNAT ya respondió, `422` |
| POST | `/comprobantes/{id}/notas` | `comprobante.nota` | `201`, `{ data: nota }`. Emite una nota de crédito o débito sobre esa boleta o factura y la envía a SUNAT |
| GET | `/comprobantes/{id}/archivos/ticket` | `comprobante.list` | El impreso en PDF, ticket de 80 mm |
| GET | `/comprobantes/{id}/archivos/a4` | `comprobante.list` | El impreso en PDF, hoja A4 |
| GET | `/comprobantes/{id}/archivos/xml` | `comprobante.list` | El XML firmado |
| GET | `/comprobantes/{id}/archivos/cdr` | `comprobante.list` | La constancia de SUNAT (zip) |

`estado` de un comprobante: `emitido` (nota de venta), `pendiente`, `enviando`, `aceptado`, `observado` (aceptado con observaciones en `sunat_notas`), `rechazado` o `error` (SUNAT no respondió; se puede reenviar). `sunat_codigo` y `sunat_mensaje` traen la respuesta de SUNAT; `tiene_xml` y `tiene_cdr` dicen qué se puede descargar.

### Notas de crédito y débito

Corrigen una boleta o factura **aceptada** por SUNAT. Salen en la serie de su tipo que empieza con la letra del comprobante: `FC01`/`FD01` para facturas, `BC01`/`BD01` para boletas. Llevan el mismo cliente.

```json
{
  "tipo": "07",
  "motivo": "07",
  "descripcion": "Plato devuelto por el cliente",
  "items": [{ "linea_id": 15, "cantidad": "1", "precio_unitario": "25.00" }],
  "caja": true
}
```

- `tipo`: `07` crédito o `08` débito.
- `motivo` de crédito (catálogo 09): `01` anulación de la operación, `02` anulación por error en el RUC (solo facturas), `06` devolución total, `07` devolución por ítem, `05` descuento por ítem, `09` disminución en el valor. `01`, `02` y `06` anulan todo el comprobante y copian sus líneas; los demás piden `items`.
- `items` (crédito parcial): `linea_id` de las `lineas` del comprobante, `cantidad` (hasta la original) y `precio_unitario` con IGV (hasta el original; en descuentos, la rebaja por unidad).
- `motivo` de débito (catálogo 10): `01` intereses por mora, `02` aumento en el valor, `03` penalidades u otros conceptos. Pide `conceptos`: `[{ "descripcion": "Recargo", "monto": "10.00" }]`.
- `descripcion` (opcional): el sustento que va a SUNAT; si falta, el nombre del motivo.
- `caja` (opcional): registra en la caja abierta un egreso (crédito) o un ingreso (débito) por el total. Sin caja abierta: `422` en `caja`.
- O `cuenta_id` y `operacion` (opcionales): la devolución sale de esa cuenta (o el cobro entra), como movimiento `nota`. Pide `operacion`. No va junto con `caja` (`422` en `cuenta_id`).
- Las notas de crédito no pueden pasar del total del comprobante; una que lo anula entero solo se emite si no hay otras.
- Una venta al crédito que el cliente aún debe (cuenta por cobrar `pendiente`) no acepta notas de crédito: `422` en `tipo`. Primero se cobra o se anula su [cuenta por cobrar](#cuentas-por-cobrar).
- La nota trae `afectado_id`, `motivo_codigo` y `motivo_descripcion`, y se imprime como cualquier comprobante.

### Configuración (administrador)

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/facturacion` | `facturacion.config` | `200`, `{ data: emisor, listo, logo }`. `data` es `null` si no está configurada |
| PUT | `/facturacion` | `facturacion.config` | `200`, `{ data: emisor, listo }` |
| POST | `/facturacion/certificado` | `facturacion.config` | `201`, `{ data: emisor, listo }` |
| POST | `/facturacion/logo` | `facturacion.config` | `201`, `{ logo }`. `422` en `archivo` si aún no hay empresa o la imagen no sirve |
| DELETE | `/facturacion/logo` | `facturacion.config` | `204` |
| POST | `/sucursales/{id}/series` | `facturacion.config` | `201`, `{ data: serie }` |
| DELETE | `/series/{id}` | `facturacion.config` | `204`. `422` si la serie ya emitió comprobantes |

Empresa: `ruc`, `razon_social`, `nombre_comercial` (opcional), `direccion`, `ubigeo` (6 dígitos), `departamento`, `provincia`, `distrito`, `tasa_igv` (`"18"`), `entorno` (`beta` o `produccion`), `usuario_sol` y `clave_sol` (vacía conserva la guardada). La clave SOL y el certificado se guardan cifrados y nunca se devuelven. En beta sirven los datos de prueba de SUNAT: RUC `20000000001`, usuario `MODDATOS`, clave `moddatos`.

Certificado: `multipart/form-data` con `archivo` (.pem o .pfx, hasta 512 KB) y `clave` (la del .pfx). En beta, `{ "prueba": true }` genera un certificado de prueba.

Logo: `multipart/form-data` con `archivo` (PNG o JPG, hasta 1 MB). Sale en el ticket y en la hoja A4 de los comprobantes. `logo` se devuelve como data URL (`data:image/png;base64,...`) o `null`.

**Detracciones y retenciones**

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| PUT | `/facturacion/tributos` | `facturacion.config` | `200`, `{ data: emisor }`. `422` en `cuenta_detracciones` si aún no hay empresa |
| PUT | `/facturacion/gre` | `facturacion.config` | `200`, `{ data: emisor, listo_gre }`. `422` en `gre_client_id` si aún no hay empresa |

`{ "cuenta_detracciones": "00-099-025344", "agente_retencion": true, "retencion_tasa": "3", "retencion_minimo": "700" }`. `cuenta_detracciones` es la cuenta de la empresa en el Banco de la Nación (dígitos y guiones; `null` la quita); sin ella no se emiten facturas con detracción. `retencion_tasa` es obligatoria si `agente_retencion` es `true`.

**Guías de remisión (API REST de SUNAT):** `{ "gre_client_id": "…", "gre_client_secret": "…" }` (secreto vacío conserva el guardado; se guarda cifrado y nunca se devuelve). Son las credenciales de la aplicación registrada en SUNAT Operaciones en Línea (Empresa › Credenciales de API SUNAT); el usuario y la clave SOL son los de arriba. La empresa trae `gre_client_id`; `listo_gre` dice si ya se pueden emitir guías (empresa, clave SOL, certificado y estas credenciales).

### Catálogo de detracciones

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/detracciones` | (sesión) | `200`, `{ data: [codigo] }` por código |
| POST | `/detracciones` | `facturacion.config` | `201`, `{ data: codigo }` |
| PUT | `/detracciones/{id}` | `facturacion.config` | `200`, `{ data: codigo }` |
| DELETE | `/detracciones/{id}` | `facturacion.config` | `204`. `422` en `codigo` si ya se usó en compras o comprobantes (desactívalo) |

`{ "codigo": "037", "descripcion": "Demás servicios gravados con el IGV", "porcentaje": "12", "minimo": "700", "activo": true }`. `codigo` son 3 dígitos (catálogo 54 de SUNAT) y no se repite. Viene cargado con los códigos vigentes (por ejemplo `001` azúcar 10 %, `014` carnes 4 %, `022` intermediación laboral 12 %, `027` transporte de carga 4 % desde S/ 400, `037` demás servicios 12 %); los % cambian por resolución de SUNAT, así que se editan aquí. Solo los `activo` se pueden elegir.

Serie: `{ "tipo": "03", "serie": "B001", "ultimo": 0 }`. Factura `F` + 3 caracteres, boleta `B` + 3, notas de crédito (`07`) y débito (`08`) `F` o `B` + 3 (según lo que corrijan), nota de venta hasta 4, guía de remisión (`09`) `T` + 3 (`T001`). Una serie `09` usada por alguna guía tampoco se elimina. `ultimo` es el último número ya usado (para seguir la numeración de otro sistema).

## Libros electrónicos (PLE)

Los registros de ventas y de compras del mes, listos para el PLE de SUNAT o para el contador.

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/libros/ventas?periodo=2026-11&formato=txt&sucursales=1,2` | `ple.export` | El archivo (descarga) |
| GET | `/libros/compras?periodo=2026-11&formato=csv` | `ple.export` | El archivo (descarga) |

- `periodo`: `AAAA-MM`; por defecto el mes anterior. `formato`: `txt` (por defecto) o `csv`. `sucursales`: ids separados por coma; por defecto todas las del usuario. Otro libro: `404`.
- Sin datos de la empresa: `422` en `periodo`.
- `txt`: el formato del PLE, un registro por línea, campos separados y terminados en `|`, fin de línea CRLF, fechas `dd/mm/aaaa`, importes con 2 decimales. Nombre: `LE` + RUC + `AAAAMM` + `00` + libro (`140100` ventas, `080100` compras) + `00` + `1` + `1` con datos o `0` vacío + `1` (soles) + `1` + `.txt`; por ejemplo `LE2000000000120261100140100001111.txt`.
- `csv`: las mismas columnas con encabezado, separadas por `;`, en UTF-8 con BOM (se abre directo en Excel). Nombre `registro-ventas-2026-11.csv`.

**Ventas (14.1, 35 campos):** facturas, boletas y notas de crédito y débito emitidos en el mes (hora de Lima). No van las notas de venta. Un comprobante rechazado va con estado `2` e importes en cero; los demás con estado `1`. Las notas de crédito van en negativo y con la fecha, tipo, serie y número del comprobante que modifican. Una boleta a "CLIENTES VARIOS" va sin documento del cliente.

**Compras (8.1, 42 campos):** compras registradas (no anuladas) del mes con factura (`01`), boleta (`03`) o ticket (`12`); no van guías ni compras sin comprobante. La factura va como adquisición gravada con su `igv` (o, si no se escribió, el 18 % incluido en el total) y estado `1`; boletas y tickets como no gravadas y estado `0`. Llevan la fecha y el número de la constancia de depósito de la detracción (campos 32 y 33) y la marca de retención (`1`, campo 34).

**SIRE:** pendiente. Desde 2024 SUNAT reemplaza estos registros por el SIRE (propuesta de RVIE y RCE vía su API, con credenciales de la empresa y un formato propio); eso no se pudo implementar ni probar sin acceso a ese servicio. Los TXT del PLE sirven para los contribuyentes aún no obligados y como respaldo para el contador.

## Errores

| Código | Significado |
|---|---|
| `401` | Falta el token, es inválido o fue revocado. Hay que volver a iniciar sesión. |
| `403` | El usuario no tiene el permiso: `{ "message": "...", "permiso": "mesa.delete" }`. La app puede ofrecer pedirlo con `POST /solicitudes-permiso`. |
| `404` | El registro no existe. |
| `422` | Datos inválidos: `{ "message": "...", "errors": { "campo": ["mensaje"] } }` |
