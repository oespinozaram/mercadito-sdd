# Contrato: límite de peticiones de la API

**Aplica a**: toda ruta que empiece con `/api/` (existan o no) y `GET /ws`. Extiende las convenciones de
[001/contracts/api.md](../../001-marketplace-ciclistas/contracts/api.md#convenciones). No cambia
ningún endpoint, cuerpo ni código existente, salvo lo que se indica aquí.

## Encabezados en toda respuesta (límite general)

Se envían en **cada** respuesta de `/api/*` y `/ws`, incluidos los errores (403, 404 y demás),
siempre que Redis esté disponible.

| Encabezado | Valor | Ejemplo |
|------------|-------|---------|
| `RateLimit-Limit` | Máximo de peticiones en la ventana del sujeto (cuenta o IP) | `120` |
| `RateLimit-Remaining` | Peticiones que quedan en la ventana actual (mínimo 0) | `87` |
| `RateLimit-Reset` | Segundos hasta que empieza una ventana nueva (mínimo 1) | `34` |

Los límites sensibles (login, restablecer, registro) **no** publican sus encabezados. Solo
informan al rechazar, para no dar pistas a quien intenta abusar.

## Respuesta de rechazo

Estado `429 Too Many Requests` y encabezado `Retry-After: {segundos}`.

```json
{ "error": { "code": "TOO_MANY_REQUESTS", "message": "Estás haciendo demasiadas acciones muy rápido. Espera un momento e inténtalo de nuevo.", "retryAfter": 34 } }
```

```json
{ "error": { "code": "RATE_LIMITED", "message": "Demasiados intentos. Espera unos minutos e inténtalo de nuevo.", "retryAfter": 2712 } }
```

- `retryAfter` es un entero en segundos (mínimo 1) e igual a `Retry-After`.
- Un cliente DEBE esperar al menos `retryAfter` segundos antes de repetir la petición rechazada.
  No DEBE reintentar automáticamente en bucle.
- El 429 de `/ws` llega como respuesta HTTP antes de la actualización a WebSocket (sin cuerpo
  garantizado). El cliente lo trata como un fallo de conexión y aplica su espera de reconexión.

## Límites por defecto

| Qué | Rutas | Sujeto | Límite | Código | Visible |
|-----|-------|--------|--------|--------|---------|
| General con sesión | `/api/*` (incluidas rutas inexistentes), `GET /ws` | cuenta | 120 / min | `TOO_MANY_REQUESTS` | Sí (429) |
| General sin sesión | `/api/*` (incluidas rutas inexistentes), `GET /ws` | IP real | 300 / min | `TOO_MANY_REQUESTS` | Sí (429) |
| Inicio de sesión | `POST /auth/login` | IP real + correo | 10 / 15 min | `RATE_LIMITED` | Sí (429) |
| Restablecer (red) | `POST /auth/password/forgot` | IP real | 20 / h | `RATE_LIMITED` | Sí (429) |
| Restablecer (correo) | `POST /auth/password/forgot` | correo destinatario | 3 / h | — | **No**: responde `202` como siempre y no envía correo (FR-020) |
| Registro | `POST /auth/register/rider`, `POST /auth/register/shop` (contador compartido) | IP real | 20 / h | `RATE_LIMITED` | Sí (429) |

Una misma petición puede contar en el límite general y en uno sensible. El general se evalúa
primero, antes incluso del control anti-CSRF: una petición rechazada por falta de
`X-Requested-With` (403) también cuenta.

**No cuentan**: `/healthz`, `/uploads/*` y cualquier ruta del frontend (`/`, `/assets/*`, rutas de
la SPA).

## Cambios respecto a la spec 001

| Antes | Ahora |
|-------|-------|
| Inicio de sesión: 10 cada 15 min por IP | 10 cada 15 min por IP + correo |
| Restablecer por correo: 3 cada 15 min | 3 por hora |
| Sin límite de restablecer por red | 20 por hora |
| Sin límite de registro | 20 por hora |
| Sin límite general | 120 (con sesión) / 300 (sin sesión) por minuto, con encabezados `RateLimit-*` |
| 429 sin `retryAfter` ni `Retry-After` | Siempre con ambos |
| La IP se tomaba de `X-Forwarded-For` sin verificar quién lo envía | Solo se acepta de los proxies en `TRUSTED_PROXIES` |

## Tabla de errores (actualiza 001/contracts/api.md)

| Código HTTP | Cuándo |
|-------------|--------|
| 429 | `RATE_LIMITED` (acciones sensibles) · `TOO_MANY_REQUESTS` (límite general). Siempre con `retryAfter`. |
