# Contrato: configuración del entorno

**Archivo**: `deploy/.env` (a partir de `deploy/.env.example`). Nunca se versiona (Principio V).

## Se eliminan

`SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS`, `SMTP_FROM`. Si siguen en el `.env`, la app
avisa al arrancar y las ignora.

## Correo (nuevo)

| Variable | Obligatoria | Defecto | Ejemplo | Descripción |
|----------|-------------|---------|---------|-------------|
| `GMAIL_ADDRESS` | En producción | — | `mercaditobiker@gmail.com` | Cuenta de Gmail desde la que se envían los correos. También es el remitente. |
| `GMAIL_APP_PASSWORD` | En producción | — | `abcd efgh ijkl mnop` | Contraseña de aplicación de esa cuenta. Puede pegarse con o sin espacios. **Secreto.** |
| `MAIL_FROM_NAME` | No | `Mercadito Biker` | `Mercadito Biker` | Nombre visible del remitente. |

Fuera de producción se pueden dejar ambas vacías: el correo no se envía, y se escribe en el
registro de la app (asunto y cuerpo con `APP_ENV=development`; solo el asunto en cualquier otro
entorno). Poner solo una de las dos es un error de arranque en cualquier entorno.

## Límites (nuevo)

| Variable | Defecto | Ventana |
|----------|---------|---------|
| `RATE_LIMIT_USER_PER_MIN` | `120` | 1 min, por cuenta |
| `RATE_LIMIT_ANON_PER_MIN` | `300` | 1 min, por IP |
| `RATE_LIMIT_LOGIN_PER_15MIN` | `10` | 15 min, por IP + correo |
| `RATE_LIMIT_FORGOT_PER_HOUR` | `20` | 1 h, por IP |
| `RATE_LIMIT_RESET_EMAIL_PER_HOUR` | `3` | 1 h, por correo |
| `RATE_LIMIT_REGISTER_PER_HOUR` | `20` | 1 h, por IP |

Todas son opcionales. Deben ser enteros mayores a 0.

## Red (nuevo)

| Variable | Defecto | Valor recomendado en VPS con Caddy | Descripción |
|----------|---------|------------------------------------|-------------|
| `TRUSTED_PROXIES` | vacío | `172.16.0.0/12,192.168.0.0/16,10.0.0.0/8` | Proxies cuyo `X-Forwarded-For` se acepta para conocer la IP real. Vacío = ninguno. |
| `APP_BIND` | `0.0.0.0` | `127.0.0.1` | Solo para `docker-compose.yml`: interfaz en la que se publica el puerto 8080. En el VPS, el tráfico público entra solo por Caddy. |

## Plantilla resultante (`deploy/.env.example`, sección de correo y límites)

```dotenv
# Correo: cuenta de Gmail con verificación en dos pasos y una contraseña de aplicación.
# Cómo obtenerla: deploy/README.md, sección "Correo con Gmail".
# En desarrollo puedes dejarlas vacías: el correo se muestra en el registro de la app.
GMAIL_ADDRESS=
GMAIL_APP_PASSWORD=
MAIL_FROM_NAME=Mercadito Biker

# Límites de peticiones (opcionales; estos son los valores por defecto)
RATE_LIMIT_USER_PER_MIN=120
RATE_LIMIT_ANON_PER_MIN=300
RATE_LIMIT_LOGIN_PER_15MIN=10
RATE_LIMIT_FORGOT_PER_HOUR=20
RATE_LIMIT_RESET_EMAIL_PER_HOUR=3
RATE_LIMIT_REGISTER_PER_HOUR=20

# Red. En un VPS con Caddy: TRUSTED_PROXIES=172.16.0.0/12,192.168.0.0/16,10.0.0.0/8 y APP_BIND=127.0.0.1
TRUSTED_PROXIES=
APP_BIND=0.0.0.0
```
