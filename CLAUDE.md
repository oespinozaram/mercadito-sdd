# Mercadito Biker

Marketplace web (mobile-first) donde ciclistas y mecánicos de zonas dadas de alta compran y venden
piezas de bicicleta de segunda mano, con confianza basada en avales y calificaciones.

## Stack y decisiones vigentes
- **Backend**: Go 1.26+ · Gin · GORM + pgx (sin capa de repositorios) · goose (migraciones SQL
  embebidas) · go-redis v9 · coder/websocket · bcrypt · go-mail (fijo a Gmail, spec 002).
- **Frontend**: React 19 + Vite + TypeScript · React Router · TanStack Query · Tailwind v4.
- **Datos**: PostgreSQL 18 (`unaccent`, `pg_trgm`) · Redis 8 (caché y límites; no es fuente de
  verdad: si cae, la app sigue y deja de limitar) · fotos en disco (`/data/uploads`, sin EXIF).
- **Despliegue**: una sola imagen (frontend embebido con `go:embed`), un dominio, sin CORS, cookie
  de sesión HttpOnly. `docker compose` con app + postgres + redis (+ Caddy en perfil `vps`).
  Una sola instancia: el chat usa un hub en memoria; los mensajes van por REST y el WS solo notifica.
- **Correo**: restablecer contraseña y verificar la cuenta (spec 003), por Gmail con contraseña de aplicación
  (`GMAIL_ADDRESS`, `GMAIL_APP_PASSWORD`), enviado en segundo plano. Sin Gmail y con
  `APP_ENV=development`, el correo se escribe en el registro.
- **Límites**: ventana fija en Redis (`rl:*`). General: 120/min por cuenta, 300/min por IP, en todo
  `/api/*` y `/ws`. Login: 10/15 min por IP+correo. Recuperar: 20/h por IP y 3/h por correo.
  Registro: 20/h por IP. Verificación: reenvíos 3/h por cuenta y 20/h por IP, y 150 correos cada 24 h
  en toda la app (`config.VerifyLimits`). La IP real solo se lee de `TRUSTED_PROXIES`.

- **Cuentas**: nacen sin verificar (`users.email_verified_at`). Sin verificar solo ven el listado y el
  detalle; buscar y filtrar exige cuenta verificada, también para el visitante. Toda ruta del grupo
  `session` lleva `RequireVerified`; las excepciones van en `account` (`internal/app`).

## Arrancar y probar en local
- Todo en Docker: `cp deploy/.env.example deploy/.env` y luego
  `docker compose -f deploy/docker-compose.yml up -d --build`. Admin:
  `MSYS_NO_PATHCONV=1 docker compose -f deploy/docker-compose.yml exec app /app/api seed-admin`.
- Sin reconstruir: `docker compose ... up -d postgres redis`, después `cd backend && go run ./cmd/api`
  (:8080) y `cd frontend && npm run dev` (:5173, con proxy a :8080).
- Pruebas: `cd backend && go test ./...` (integración con testcontainers: **requiere Docker**) ·
  `cd frontend && npm test` (ejecutar desde `C:\…` con mayúscula; con `c:\` Vitest falla) ·
  e2e: `npx playwright test` contra la app levantada, con `E2E_ADMIN_EMAIL`, `E2E_ADMIN_PASSWORD` y
  `COMPOSE_PROJECT_NAME`. **Solo en un proyecto de Compose aparte y con Gmail vacío** (registran correos
  `@e2e.mx`); ver `specs/003-account-verification/research.md` §13.

## Convenciones
- Flujo spec-first con Spec Kit: `/speckit-specify` → `/speckit-plan` → `/speckit-tasks` →
  `/speckit-analyze` → `/speckit-implement`. No se construye nada que no esté en una spec.
- Todo lo visible en es-MX. Dinero en centavos (`priceCents`), mostrado como `$1,250.00 MXN`.
  Errores de la API desde un solo catálogo (`httpx/errors.go`) con `{error:{code,message}}`.
- Cada paquete de dominio en `backend/internal/` tiene `model.go`, `service.go` y `handler.go`.
  Lo transversal va en `internal/platform/*`.
- Secretos solo por entorno (`deploy/.env`, nunca en el repo ni en el registro).
- Una prueba de integración por historia (`tests/integration/usN_*_test.go`). Las pruebas de una
  spec anterior no se modifican: si fallan, se corrige el código o el arnés.
- No reformatear ni tocar archivos fuera del alcance de la tarea (hay deuda previa de Prettier).
- Commits solo cuando se pidan, en rama por feature. `6de8f94` es la foto de la versión publicada.

Las reglas de producto viven en .specify/memory/constitution.md y el estado del producto en specs/README.md
