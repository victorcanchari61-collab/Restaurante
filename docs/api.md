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

## Sucursales

| Método | Ruta | Permiso | Respuesta |
|---|---|---|---|
| GET | `/sucursales` | `sucursal.list` | `200` `{ "data": [ ... ] }` |
| GET | `/sucursales/{id}` | `sucursal.list` | `200` `{ "data": { ... } }` |
| POST | `/sucursales` | `sucursal.create` | `201` `{ "data": { ... } }` |
| PUT | `/sucursales/{id}` | `sucursal.edit` | `200` `{ "data": { ... } }` |
| DELETE | `/sucursales/{id}` | `sucursal.delete` | `204` |

Campos: `nombre` (obligatorio), `direccion` (obligatorio), `telefono`, `horarios`,
`impuesto` (obligatorio, de 0 a 100, enviado como texto, por ejemplo `"18.00"`) y `activo` (booleano).

## Errores

| Código | Significado |
|---|---|
| `401` | Falta el token, es inválido o fue revocado. Hay que volver a iniciar sesión. |
| `403` | El usuario no tiene el permiso. |
| `404` | El registro no existe. |
| `422` | Datos inválidos: `{ "message": "...", "errors": { "campo": ["mensaje"] } }` |
