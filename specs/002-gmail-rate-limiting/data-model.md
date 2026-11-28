# Data Model: Envío de correo con Gmail y límite de peticiones

**Feature**: [spec.md](spec.md) · **Plan**: [plan.md](plan.md)

Esta feature **no cambia la base de datos**: no hay migraciones nuevas ni columnas nuevas. Las
entidades son configuración (variables de entorno) y contadores temporales en Redis.

---

## 1. Configuración de correo (`config.Config`)

Sustituye a los campos `SMTPHost`, `SMTPPort`, `SMTPUser`, `SMTPPass` y `SMTPFrom`, que se
eliminan.

| Campo | Variable | Obligatorio | Defecto | Reglas |
|-------|----------|-------------|---------|--------|
| `GmailAddress` | `GMAIL_ADDRESS` | Sí en producción | vacío | Debe parecer un correo (`algo@dominio`). Se recortan espacios. |
| `GmailAppPassword` | `GMAIL_APP_PASSWORD` | Sí en producción | vacío | Se quitan **todos** los espacios. Aviso si no queda de 16 caracteres. Secreto: nunca se registra ni se imprime. |
| `MailFromName` | `MAIL_FROM_NAME` | No | `Mercadito Biker` | Texto libre. Se recortan espacios. Si queda vacío, se usa el defecto. |

**Reglas de arranque** (`config.Load`):

- `APP_ENV=production` y falta `GMAIL_ADDRESS` → error "falta la variable GMAIL_ADDRESS (correo de
  Gmail desde el que se envían los correos)".
- `APP_ENV=production` y falta `GMAIL_APP_PASSWORD` → error "falta la variable GMAIL_APP_PASSWORD
  (contraseña de aplicación de Gmail; ver deploy/README.md)".
- Solo uno de los dos presente, fuera de producción → error con el mismo texto. Una configuración a
  medias siempre es un error (FR-006).
- Hay alguna variable `SMTP_*` → aviso de que ya no se usan, sin detener el arranque (FR-022).

**Estados del remitente** (`mail.Mailer`):

```text
sin GMAIL_ADDRESS y APP_ENV=development      ──► "registro": escribe asunto y cuerpo en el log
sin GMAIL_ADDRESS y otro entorno (no prod.)  ──► "registro": escribe solo el asunto (nunca el enlace)
con GMAIL_ADDRESS + GMAIL_APP_PASSWORD       ──► "gmail": envía por smtp.gmail.com:587 (STARTTLS)
```

## 2. Configuración de límites (`config.RateLimits`)

| Campo | Variable | Defecto | Ventana (fija) | Sujeto |
|-------|----------|---------|----------------|--------|
| `UserPerMin` | `RATE_LIMIT_USER_PER_MIN` | 120 | 1 min | cuenta |
| `AnonPerMin` | `RATE_LIMIT_ANON_PER_MIN` | 300 | 1 min | IP real |
| `LoginPer15Min` | `RATE_LIMIT_LOGIN_PER_15MIN` | 10 | 15 min | IP real + correo normalizado |
| `ForgotPerHour` | `RATE_LIMIT_FORGOT_PER_HOUR` | 20 | 1 h | IP real |
| `ResetEmailPerHour` | `RATE_LIMIT_RESET_EMAIL_PER_HOUR` | 3 | 1 h | correo normalizado |
| `RegisterPerHour` | `RATE_LIMIT_REGISTER_PER_HOUR` | 20 | 1 h | IP real |

"Correo normalizado" = en minúsculas y sin espacios al inicio ni al final, como ya hace
`ForgotPassword` en la spec 001.

**Reglas**:

- `config.Load` rechaza un valor no entero o ≤ 0 con "RATE_LIMIT_X debe ser un número entero mayor
  a 0".
- `RateLimits.WithDefaults()` completa con el defecto cualquier campo en cero. La usa `app.New`, de
  modo que una `Config` construida a mano (pruebas) nunca deja la app sin límites por accidente.

## 3. Proxies de confianza (`config.Config.TrustedProxies`)

| Campo | Variable | Defecto | Reglas |
|-------|----------|---------|--------|
| `TrustedProxies` | `TRUSTED_PROXIES` | vacío (no confiar en nadie) | Lista separada por comas de IP o CIDR. Si una entrada es inválida, la app no arranca. |

`APP_BIND` (publicación del puerto en Compose) **no** es un campo de la app. Solo lo usa
`docker-compose.yml`, con defecto `0.0.0.0`.

## 4. Contador de límite (Redis, temporal)

| Atributo | Descripción |
|----------|-------------|
| Clave | `rl:{tipo}:{sujeto}`. Exactamente: `rl:api:u:{userID}`, `rl:api:ip:{ip}`, `rl:login:{ip}:{correo}`, `rl:forgot:{ip}`, `rl:reset:{correo}`, `rl:register:{ip}` (ver [research.md §10](research.md)). |
| Valor | Entero: peticiones en la ventana actual. |
| Vencimiento | Se fija **solo en la primera petición** de la ventana (`EXPIRE NX`). Al vencer, la clave desaparece y la siguiente petición abre una ventana nueva. |
| Contenido | Solo el conteo. No se guardan rutas, cuerpos ni datos personales. El correo como clave ya se usaba en la spec 001 (`reset`) y ahora también en `login`. Vive como mucho 15 min o 1 h y no sale de Redis. |

**Ciclo de vida**:

```text
(no existe) ──1ª petición──► conteo=1, vence en `ventana`
conteo ≤ límite ──petición──► conteo+1, se permite
conteo > límite ──petición──► conteo+1, se rechaza (429 o silencioso para `reset`)
cualquier estado ──vence──► (no existe)
```

**Resultado de contar** (`cache.Counter`, nuevo): `{ Count int64, Limit int, ResetIn time.Duration,
OK bool }`. `OK=false` indica que Redis no respondió y la petición se deja pasar
([research.md §9](research.md)).

## 5. Error de API (extensión)

`httpx.Error` agrega `RetryAfter int` (segundos). Si es mayor a cero, `Fail` lo incluye como
`error.retryAfter` en el cuerpo. Catálogo:

| Código | Estado | Mensaje (es-MX) | Uso |
|--------|--------|-----------------|-----|
| `RATE_LIMITED` | 429 | Demasiados intentos. Espera unos minutos e inténtalo de nuevo. | Sin cambios. Login, restablecer por red, registro. |
| `TOO_MANY_REQUESTS` | 429 | Estás haciendo demasiadas acciones muy rápido. Espera un momento e inténtalo de nuevo. | **Nuevo.** Límite general. |
