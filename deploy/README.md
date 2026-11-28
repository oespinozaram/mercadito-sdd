# Despliegue de Mercadito Biker

Una sola imagen (`Dockerfile` en la raíz) contiene la API en Go y el frontend ya compilado. Se acompaña de PostgreSQL y Redis.
Guía de comandos y validación: [specs/001-marketplace-ciclistas/quickstart.md](../specs/001-marketplace-ciclistas/quickstart.md).

## Probado en esta máquina

| Qué | Resultado |
|-----|-----------|
| `docker compose --profile dev up -d --build` | La imagen se construye y los 4 servicios arrancan sanos |
| `GET /healthz` | `{"cache":"ok","db":"ok"}` |
| `api seed-admin` / `api seed-demo` | Crean el administrador y 50 publicaciones de demostración |
| Frontend embebido y rutas de la SPA | `/` y `/publicar` responden 200; `/api/...` desconocida responde 404 JSON |
| Perfil `vps` (Caddy) con `APP_DOMAIN=localhost` | HTTPS funciona (certificado interno) y HTTP redirige con 308 |
| Correo de recuperación por SMTP real | Llega a Mailpit con el enlace |
| Fotos | Se guardan y se sirven (ver la nota del volumen abajo) |

**No se pudo probar aquí:** un dominio público con certificado de Let's Encrypt, ni un PaaS real (Railway, Render, Fly.io). Los pasos de abajo siguen la misma imagen, pero conviene confirmarlos al publicar.

## Variables de entorno

Copia `deploy/.env.example` a `deploy/.env` y **cambia todos los valores** (contraseñas de PostgreSQL y del administrador, SMTP). `deploy/.env` está en `.gitignore`: no lo subas.

En producción: `APP_ENV=production` y `SESSION_SECURE=true` (la app se niega a arrancar si falta lo segundo).

## Opción A: VPS (DigitalOcean, Hetzner…)

1. Instala Docker y apunta el DNS de tu dominio a la IP del servidor.
2. En `deploy/.env`: `APP_DOMAIN=tudominio.mx`, `APP_URL=https://tudominio.mx`, `APP_ENV=production`, `SESSION_SECURE=true` y tu SMTP real.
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
4. Define las demás variables de `.env.example` en el panel del proveedor.
5. Ejecuta `/app/api seed-admin` una vez desde la consola del proveedor.

> **Permisos del volumen de fotos.** El contenedor corre como usuario no-root (uid `65532`). La imagen ya crea `/data/uploads` con ese dueño, y Docker lo copia a un volumen nuevo. Si tu proveedor monta un volumen que pertenece a `root`, las fotos fallarán con error 500: ajusta el dueño del volumen a `65532` (o su opción de `fsGroup`/`chown`). Un volumen creado antes de esta corrección debe recrearse o corregirse.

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
