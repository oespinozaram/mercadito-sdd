# Despliegue de Mercadito Biker

Una sola imagen (`Dockerfile` en la raíz) contiene la API en Go y el frontend ya compilado. Se acompaña de PostgreSQL y Redis.
Guía de comandos y validación: [specs/001-marketplace-ciclistas/quickstart.md](../specs/001-marketplace-ciclistas/quickstart.md).

## Probado en esta máquina

| Qué | Resultado |
|-----|-----------|
| `docker compose --profile dev up -d --build` | La imagen se construye y los servicios arrancan sanos |
| `GET /healthz` | `{"cache":"ok","db":"ok"}` |
| `api seed-admin` / `api seed-demo` | Crean el administrador y 50 publicaciones de demostración |
| Frontend embebido y rutas de la SPA | `/` y `/publicar` responden 200; `/api/...` desconocida responde 404 JSON |
| Perfil `vps` (Caddy) con `APP_DOMAIN=localhost` | HTTPS funciona (certificado interno) y HTTP redirige con 308 |
| Correo de recuperación | Desde la spec 002 se envía por Gmail (ver "Correo con Gmail"); pendiente de probar con una cuenta real |
| Fotos | Se guardan y se sirven (ver la nota del volumen abajo) |

**No se pudo probar aquí:** un dominio público con certificado de Let's Encrypt, ni un PaaS real (Railway, Render, Fly.io). Los pasos de abajo siguen la misma imagen, pero conviene confirmarlos al publicar.

## Variables de entorno

Copia `deploy/.env.example` a `deploy/.env` y **cambia todos los valores** (contraseñas de PostgreSQL y del administrador, cuenta de Gmail). `deploy/.env` está en `.gitignore`: no lo subas.

En producción: `APP_ENV=production`, `SESSION_SECURE=true`, `GMAIL_ADDRESS` y `GMAIL_APP_PASSWORD` (la app se niega a arrancar si falta alguno).

> **¿Vienes de una versión anterior?** Las variables `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` y `SMTP_FROM` ya no se usan. Bórralas de tu `.env` y configura Gmail. Si siguen ahí, la app lo avisa al arrancar y las ignora.

## Correo con Gmail

La app envía dos tipos de correo: el de verificar la cuenta al registrarse y el de restablecer la contraseña. Los envía desde una cuenta de Gmail del proyecto usando una **contraseña de aplicación**: una clave de 16 letras que Google genera solo para esta app. No es la contraseña normal de la cuenta.

1. **Activa la verificación en dos pasos** en la cuenta de Gmail del proyecto (<https://myaccount.google.com/security>). Sin ella, Google no deja crear contraseñas de aplicación.
2. Abre <https://myaccount.google.com/apppasswords>.
3. Crea una contraseña de aplicación con el nombre **Mercadito Biker**.
4. Google muestra 16 letras **una sola vez**. Cópialas en `deploy/.env`. Los espacios no importan:

   ```dotenv
   GMAIL_ADDRESS=mercaditobiker@gmail.com
   GMAIL_APP_PASSWORD=abcd efgh ijkl mnop
   MAIL_FROM_NAME=Mercadito Biker
   ```

5. Reinicia la app y comprueba que funciona: en la app, usa "¿Olvidaste tu contraseña?" con un usuario tuyo. El correo debe llegar en menos de 2 minutos, con remitente "Mercadito Biker".

**Qué significa cada aviso del registro** (`docker compose -f deploy/docker-compose.yml logs app`):

| Aviso | Qué hacer |
|-------|-----------|
| `correo modo=gmail cuenta=…` | Todo bien: el correo se envía por Gmail. |
| `correo modo=registro` | No hay cuenta de Gmail configurada. Los correos no se envían; en desarrollo se muestran en el registro. |
| `Gmail rechazó las credenciales…` | La dirección o la contraseña de aplicación no son correctas, o la contraseña se revocó. Genera una nueva (pasos 2 a 4). |
| `Gmail rechazó el envío por cuota diaria…` | La cuenta superó su límite diario de envíos. Se normaliza solo al día siguiente. |
| `No se pudo conectar con Gmail…` | Problema de red, o el proveedor del servidor bloquea el puerto 587. |
| `GMAIL_APP_PASSWORD no tiene los 16 caracteres…` | Probablemente se copió incompleta. Vuelve a copiarla. |
| `se alcanzó el tope diario de correos de verificación…` | Se enviaron todos los correos de verificación permitidos en 24 horas. Las cuentas nuevas se crean, pero no reciben su correo hasta que termine la ventana y pidan el reenvío. Recuperar la contraseña sigue funcionando. |

**Elige el tope según la cuota de tu cuenta.** `RATE_LIMIT_VERIFY_EMAILS_PER_DAY` (150 por defecto) limita los correos de verificación cada 24 horas. Como la ventana es fija, en 24 horas pueden salir hasta **dos topes**: con 150 son 300, y de una cuota de 500 quedan unos 200 para recuperar contraseñas. Confirma la cuota de tu cuenta de Gmail y ajústalo si es otra.
| `Las variables SMTP_* ya no se usan…` | Borra esas líneas de tu `.env`. |

En estos avisos **nunca** aparecen la contraseña de aplicación, el destinatario ni el contenido del correo.

**Si la contraseña de aplicación se filtra**, revócala en <https://myaccount.google.com/apppasswords>, crea otra y reinicia la app. La contraseña normal de la cuenta no se ve afectada.

## Opción A: VPS (DigitalOcean, Hetzner…)

1. Instala Docker y apunta el DNS de tu dominio a la IP del servidor.
2. En `deploy/.env`: `APP_DOMAIN=tudominio.mx`, `APP_URL=https://tudominio.mx`, `APP_ENV=production`, `SESSION_SECURE=true`, tu cuenta de Gmail (ver "Correo con Gmail"), `TRUSTED_PROXIES=172.16.0.0/12,192.168.0.0/16,10.0.0.0/8` y `APP_BIND=127.0.0.1` (ver "Límites e IP real").
3. Levanta y crea al administrador:

   ```bash
   docker compose -f deploy/docker-compose.yml --profile vps up -d --build
   docker compose -f deploy/docker-compose.yml exec app /app/api seed-admin
   ```

4. Abre `https://tudominio.mx/healthz`. Caddy obtiene y renueva el certificado solo (puertos 80 y 443 abiertos).

## Opción B: PaaS (Railway, Render, Fly.io)

1. Despliega el `Dockerfile` de la raíz como servicio web en el puerto 8080.
2. Agrega PostgreSQL 18 y Redis gestionados; copia sus URLs a `DATABASE_URL` y `REDIS_URL`.
3. Monta un volumen persistente en `/data/uploads`.
4. Define las demás variables de `.env.example` en el panel del proveedor. En `TRUSTED_PROXIES` pon el rango de direcciones del balanceador del proveedor, según su documentación (ver "Límites e IP real").
5. Ejecuta `/app/api seed-admin` una vez desde la consola del proveedor.

> **Permisos del volumen de fotos.** El contenedor corre como usuario no-root (uid `65532`). La imagen ya crea `/data/uploads` con ese dueño, y Docker lo copia a un volumen nuevo. Si tu proveedor monta un volumen que pertenece a `root`, las fotos fallarán con error 500: ajusta el dueño del volumen a `65532` (o su opción de `fsGroup`/`chown`). Un volumen creado antes de esta corrección debe recrearse o corregirse.

## Límites e IP real

La app limita cuántas peticiones acepta para protegerse de abusos y de clientes con errores (por ejemplo, una futura app móvil que repita peticiones sin parar). Detalle: [specs/002-gmail-rate-limiting/contracts/rate-limits.md](../specs/002-gmail-rate-limiting/contracts/rate-limits.md).

| Límite | Por defecto | Se cuenta por |
|--------|-------------|---------------|
| Uso general con sesión | 120 por minuto | cuenta (web y móvil suman juntos) |
| Uso general sin sesión | 300 por minuto | red |
| Inicio de sesión | 10 cada 15 minutos | red + correo |
| Recuperar contraseña | 20 por hora por red, 3 por hora por correo | red / correo |
| Registro de cuentas | 20 por hora | red |

Los valores por red son amplios a propósito. En México, los operadores móviles comparten una misma dirección pública entre muchos clientes; un límite bajo bloquearía a personas que no hicieron nada. Por eso el inicio de sesión se cuenta por red **y** correo. Todos los valores se pueden cambiar con las variables `RATE_LIMIT_*` de `.env.example`.

**La app necesita conocer la dirección real de cada visitante.** Detrás de un intermediario (Caddy o el balanceador de un PaaS), todas las peticiones llegan desde la dirección del intermediario. La dirección real viaja en el encabezado `X-Forwarded-For`, pero ese encabezado lo puede inventar cualquiera; por eso la app solo lo acepta de los intermediarios listados en `TRUSTED_PROXIES`.

- **VPS con Caddy**: `TRUSTED_PROXIES=172.16.0.0/12,192.168.0.0/16,10.0.0.0/8` (las redes internas de Docker) y `APP_BIND=127.0.0.1`, para que el puerto 8080 solo se publique en el propio servidor. Así, lo único que puede llegar a la app con ese encabezado es Caddy.
- **PaaS**: el rango del balanceador del proveedor, según su documentación.
- **Sin intermediario** (desarrollo): déjalo vacío.

> ⚠️ Si dejas `TRUSTED_PROXIES` vacío **detrás** de un intermediario, todos los visitantes comparten un solo límite y se bloquean entre sí.

**Comprobar los límites a mano.** Con los valores por defecto, el uso normal nunca los alcanza. Para verlos funcionar, en un **entorno de pruebas** (nunca en producción) bájalos y reinicia:

```dotenv
RATE_LIMIT_USER_PER_MIN=20
RATE_LIMIT_ANON_PER_MIN=20
RATE_LIMIT_FORGOT_PER_HOUR=3
RATE_LIMIT_REGISTER_PER_HOUR=3
```

Navega rápido o repite la acción hasta ver el aviso "Estás haciendo demasiadas acciones muy rápido… Podrás continuar en N segundos." (o "Demasiados intentos…" en el registro y la recuperación). Pasos completos: [specs/002-gmail-rate-limiting/quickstart.md](../specs/002-gmail-rate-limiting/quickstart.md), Historias 2 y 3. Al terminar, borra esas líneas para volver a los valores por defecto.

Si Redis no está disponible, la app sigue funcionando y deja de limitar. El registro lo avisa como máximo una vez por minuto: `límite de peticiones desactivado: Redis no disponible`.

## Windows (Git Bash)

Git Bash convierte rutas como `/app/api` en rutas de Windows. Antepón `MSYS_NO_PATHCONV=1` a los comandos `docker compose exec`:

```bash
MSYS_NO_PATHCONV=1 docker compose -f deploy/docker-compose.yml exec app /app/api seed-admin
```

## Datos de demostración (solo desarrollo)

```bash
docker compose -f deploy/docker-compose.yml exec app /app/api seed-demo --listings=1000
```

Se niega a correr con `APP_ENV=production`. Sirve para validar el rendimiento de la búsqueda (SC-003).

## Respaldos

- Base de datos: `docker compose exec postgres pg_dump -U $POSTGRES_USER $POSTGRES_DB > respaldo.sql` (diario).
- Fotos: copia el volumen `uploads` (`/data/uploads`).

## Límites de esta versión

Una sola instancia de la app: el chat usa un hub en memoria. Para escalar a varias instancias hay que agregar comunicación entre ellas por Redis (ver `research.md §8`).
