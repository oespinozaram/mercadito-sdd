# Contrato: cambios en la API

Extiende [001/contracts/api.md](../../001-marketplace-ciclistas/contracts/api.md) y
[002/contracts/rate-limits.md](../../002-gmail-rate-limiting/contracts/rate-limits.md). Lo que no
aparece aquí no cambia.

## Rutas nuevas

| Ruta | Acceso | Entrada | Respuesta | FR |
|------|--------|---------|-----------|----|
| `POST /auth/verification/confirm` | Público | `{ token }` | 200 `{ alreadyVerified: boolean }` · 400 `VERIFICATION_LINK_INVALID` | 007, 008, 009 |
| `POST /auth/verification/resend` | Sesión (verificada o no) | — | 204 (si ya está verificada, no envía) · 401 · 429 `RATE_LIMITED` con `retryAfter` | 010 |

## Rutas que cambian

| Ruta | Cambio | FR |
|------|--------|----|
| `POST /auth/register/rider`, `POST /auth/register/shop` | Nuevo campo obligatorio `passwordConfirm`. 400 `VALIDATION` con `fields.passwordConfirm`. El 201 llega con `emailVerified: false` y se envía el correo | 001, 002, 005, 006 |
| `GET /auth/me`, `POST /auth/login` y los registros | `Me` agrega `emailVerified: boolean` (siempre `true` para administradores) | 005, 017 |
| `GET /listings` | `zones` deja de ser obligatorio para algunos; ver la tabla siguiente | 012, 013 |
| `GET /users/{id}`, `/users/{id}/history`, `/users/{id}/ratings`, `/shops/{id}/promotions` | Con sesión sin verificar: 403 `EMAIL_NOT_VERIFIED`. Visitante y verificado: sin cambios | 014 |
| Toda otra ruta con sesión | Con sesión sin verificar: 403 `EMAIL_NOT_VERIFIED` | 014 |
| `GET /ws` | Con sesión sin verificar: 403, antes de abrir el canal | 014 |

**Siguen disponibles sin verificar**: `GET /listings` (sin `q` ni `zones`), `GET /listings/{id}`,
`GET /zones`, `GET /auth/me`, `POST /auth/logout`, `POST /auth/login`, los registros,
`POST /auth/password/*` y `POST /auth/verification/*`.

### `GET /listings`

| Quién | Con `q` o `zones` | Sin ellos |
|-------|-------------------|-----------|
| Verificado o administrador | 200, como hoy | 400 `VALIDATION`, como hoy |
| Sesión sin verificar | 403 `EMAIL_NOT_VERIFIED` | 200: su zona y vecinas |
| Visitante | 401 `AUTH_REQUIRED` | 200: todas las zonas |

Mismo cuerpo, orden y paginación (`page`) que hoy. Sin texto, `shopPromotions` es `[]`. Un `q` de solo
espacios o un `zones` vacío cuentan como ausentes.

## Errores nuevos

| Código | Estado | Mensaje |
|--------|--------|---------|
| `EMAIL_NOT_VERIFIED` | 403 | Verifica tu correo para poder hacer esto. Revisa tu bandeja o pide que te reenviemos el enlace. |
| `VERIFICATION_LINK_INVALID` | 400 | Este enlace de verificación ya no sirve. Entra a tu cuenta y pide uno nuevo. |

## Límites nuevos

| Qué | Dónde | Sujeto | Límite | Al superarlo |
|-----|-------|--------|--------|--------------|
| Reenvío (cuenta) | `POST /auth/verification/resend` | cuenta | 3 / h | 429 `RATE_LIMITED` |
| Reenvío (red) | `POST /auth/verification/resend` | IP real | 20 / h | 429 `RATE_LIMITED` |
| Correos de verificación (día) | Reenvío y registros | toda la app | 150 / 24 h | Reenvío: 429 `RATE_LIMITED`. Registro: 201 y no se envía el correo |

Se evalúan en ese orden. Un 429 no invalida el enlace anterior. No afectan a `/auth/password/*`.

| Variable (opcional; entero mayor a 0 o la app no arranca) | Defecto |
|-----------------------------------------------------------|---------|
| `RATE_LIMIT_VERIFY_EMAIL_PER_HOUR` | 3 |
| `RATE_LIMIT_VERIFY_IP_PER_HOUR` | 20 |
| `RATE_LIMIT_VERIFY_EMAILS_PER_DAY` | 150 |

## Correo

- **Asunto**: `Verifica tu correo de Mercadito Biker`
- **Cuerpo** (texto plano):

```text
Hola,

Gracias por crear tu cuenta en Mercadito Biker. Para usar la app completa, verifica tu correo.

Abre este enlace y pulsa "Verificar mi correo" (vale por 24 horas):
{APP_URL}/verificar?token={token}

Si no fuiste tú quien creó la cuenta, ignora este correo.
```

## Pantallas

| Ruta web | Qué muestra |
|----------|-------------|
| `/registro`, `/registro/tienda` | Campo "Confirmar contraseña" después de "Contraseña" |
| `/verifica-tu-correo` | "Revisa tu correo", la dirección, "Reenviar correo" y "Cerrar sesión" |
| `/verificar?token=` | Botón "Verificar mi correo" y su resultado |
| `/` y `/buscar` sin uso completo | Listado con paginación, sin buscador ni filtro, y la invitación: verificar (con sesión) o entrar/registrarse (visitante) |
| Pantallas bloqueadas | El mismo contenido de `/verifica-tu-correo` |
| Todas, con sesión sin verificar | Aviso fijo con "Reenviar correo" |
