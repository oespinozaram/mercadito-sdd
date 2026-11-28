# Quickstart y guía de validación: Mercadito Biker v1

**Plan**: [plan.md](plan.md) · **Contratos**: [contracts/api.md](contracts/api.md), [contracts/websocket.md](contracts/websocket.md) · **Datos**: [data-model.md](data-model.md)

Esta guía explica cómo levantar la app y cómo comprobar, **usando la app**, que cada historia de la spec funciona (Principio IV).

---

## 1. Requisitos previos

- Docker Desktop (o Docker Engine) con Compose v2.
- Solo para desarrollar sin contenedores: Go 1.26+ y Node.js 24 LTS.
- Un navegador con herramientas de desarrollador, para simular un teléfono.

## 2. Levantar en local (todo en Docker)

```bash
cp deploy/.env.example deploy/.env      # define APP_URL, credenciales DB/Redis, Gmail (opcional en desarrollo) y ADMIN_EMAIL/ADMIN_PASSWORD
docker compose -f deploy/docker-compose.yml --profile dev up -d --build
MSYS_NO_PATHCONV=1 docker compose -f deploy/docker-compose.yml exec app /app/api seed-admin   # (MSYS_NO_PATHCONV solo en Git Bash de Windows) crea el primer administrador con los datos de .env
```

Qué debes ver:

- La app en `http://localhost:8080`.
- Los correos (recuperación de contraseña) se ven en el registro de la app (`docker compose logs app`), o en tu bandeja si configuraste Gmail.

> **Desde la spec 002** el correo se envía por Gmail y ya no hay Mailpit. Ver [002/quickstart.md](../002-gmail-rate-limiting/quickstart.md) y [deploy/README.md](../../deploy/README.md#correo-con-gmail).
- `http://localhost:8080/healthz` responde `{"db":"ok","cache":"ok"}`.

> En `.env` **nunca** se suben secretos reales al repositorio; `.env` está en `.gitignore` (Principio V).

## 3. Desarrollo sin reconstruir la imagen

```bash
docker compose -f deploy/docker-compose.yml --profile dev up -d postgres redis
cd backend  && go run ./cmd/api            # API en :8080
cd frontend && npm install && npm run dev  # Vite en :5173, con proxy /api, /ws y /uploads → :8080
```

## 4. Pruebas automáticas

```bash
cd backend  && go test ./...                         # unitarias + integración (testcontainers levanta PostgreSQL y Redis)
cd frontend && npm run test                          # Vitest
cd frontend && npx playwright test                   # E2E en perfil "telefono" (390×844) y "escritorio"
```

Resultado esperado: todas las pruebas en verde. Cada archivo `backend/tests/integration/usN_*_test.go` corresponde a la historia N de la spec.

---

## 5. Validación manual por historia

**Preparación** (como administrador, en `/admin`):

1. Crea las zonas **Tepic** y **Xalisco**, márcalas como vecinas y crea una tercera zona, **Compostela**, que **no** sea vecina.
2. En Configuración, deja el mínimo de avales en 3, los precios en $99.00 y $299.00, y escribe unas instrucciones de pago.

Prueba en modo teléfono: en las herramientas de desarrollador elige "iPhone 14" o el ancho de 390 px. Repite al menos las historias 1 a 4 en escritorio.

| # | Pasos | Resultado esperado | Spec |
|---|-------|--------------------|------|
| **US1** | Regístrate como "Ana", ciclista de Tepic. Intenta registrarte sin zona o con una zona inexistente. Edita tu foto. Cierra sesión, usa "¿Olvidaste tu contraseña?", abre el correo (o copia el enlace del registro de la app) y define una nueva contraseña. Desde otra ventana, abre el perfil público de Ana. | Ana entra a la app. El registro sin zona se rechaza con un mensaje en español. El enlace del correo funciona una sola vez. El perfil público **no** muestra teléfono ni correo. | FR-001, FR-003 a FR-006 |
| **US3** | Como Ana (todavía bloqueada), pulsa "Publicar". Luego el administrador la desbloquea desde su ficha y Ana publica "Cadena Shimano 11v" a $450 con 2 fotos. Edita el precio. Crea una segunda publicación y elimínala. | Primero ve "Te faltan 3 avales…". Después de desbloquearla, la publicación aparece en la búsqueda de Tepic con el precio **$450.00 MXN**. Se puede eliminar porque no tiene chats. | FR-009, FR-013, FR-014, FR-018, FR-022 |
| **US2** | Sin sesión, abre la app y elige Tepic y Xalisco. Busca "CADENA" y luego "cádena". Busca "manubrio". Quita Tepic del filtro. | Las dos búsquedas de cadena encuentran la publicación de Ana, con la zona visible. "manubrio" muestra "sin resultados" y ninguna sugerencia. Sin Tepic, la publicación no aparece. Al intentar escribirle a Ana, la app pide iniciar sesión. | FR-023 a FR-028, FR-030 |
| **US6** | El administrador desbloquea a 3 usuarios (Beto, Caro, Dani). Se registra "Eli", y Beto, Caro y Dani la avalan uno por uno. Después Caro retira su aval. | Eli queda desbloqueada con el tercer aval y puede publicar. Al retirarse el aval de Caro, Eli ya no puede crear publicaciones nuevas, pero las que tenía siguen. El contador de avales se ve en su perfil y en sus publicaciones. | FR-009 a FR-012, FR-029 |
| **US4** | Beto y Caro escriben a Ana sobre la cadena, cada uno en su propia ventana. Ana responde en una tercera ventana. | Los mensajes aparecen **sin recargar**, en menos de 3 s (mídelo con cronómetro). El contador de no leídos aparece y se limpia al abrir la conversación. Beto **no** ve la conversación de Caro. | FR-031 a FR-036, SC-004, SC-006 |
| **US5** | Ana aparta la cadena y busca de nuevo como visitante. Después la reactiva. Finalmente la marca "Vendida" y elige a Beto como comprador. | Apartada, la publicación no sale en la búsqueda, pero Beto puede seguir chateando. Reactivada, vuelve a salir. Vendida, sale de la búsqueda, aparece en el historial del perfil de Ana sin botón de chat y el chat de Beto queda en solo lectura. | FR-019 a FR-021, FR-035 |
| **US7** | Beto y Ana entran a la app. Beto califica a Ana con 5 estrellas y Ana califica a Beto con 4. Beto intenta calificar otra vez. Caro intenta calificar esa venta. | Los dos ven el aviso "Calificación pendiente". Los promedios se actualizan en los perfiles. Beto no puede calificar dos veces y Caro no ve la opción. | FR-037 a FR-039 |
| **US8** | Caro reporta una publicación de Eli. El administrador abre Reportes, oculta la publicación y resuelve el reporte como "estafa confirmada". Suspende a Eli. Abre la ficha de Ana. Intenta borrar Tepic. | La publicación oculta desaparece de la búsqueda. Eli no puede entrar a la app. La ficha de Ana muestra sus publicaciones, ventas, avales, calificaciones y conversaciones. Tepic no se puede borrar porque tiene usuarios. Las métricas muestran 1 venta calificada y 1 estafa confirmada. | FR-045 a FR-049, SC-009, SC-010 |
| **US9** | Ana publica otra pieza ("Llanta 29") y solicita promocionarla. El administrador activa la promoción. Busca "llanta" en Tepic. | Ana ve "$99.00 MXN" y las instrucciones de pago. Antes de la activación, la publicación sale en el orden normal; después, sale primero con la marca "Promocionado". La promoción vence a los 30 días. El vencimiento lo comprueba la prueba de integración `us9_*` con un reloj simulado; en la app no existe una función para adelantar fechas. | FR-040, FR-042, FR-043, FR-026 |
| **US10** | Registra la tienda "Bici Nayarit" en Xalisco. Antes de aprobarla, intenta chatear. El administrador la aprueba. La tienda solicita la promoción "Ajuste de cadena" con las palabras clave `cadena, ajuste` por 2 meses, y el administrador la activa. Un usuario busca "cadena" en Tepic + Xalisco y luego busca "llanta". La tienda intenta publicar una venta. | Antes de aprobarla aparece "Cuenta en revisión". La solicitud muestra un total de **$598.00 MXN**. La búsqueda de "cadena" muestra el recuadro "Promoción de tienda" aparte de los resultados; la de "llanta" no lo muestra. La tienda no tiene la opción "Publicar". | FR-002, FR-015, FR-041, FR-044, FR-047 |

Revisión transversal:

- [ ] **SC-003**: en el entorno de pruebas, el responsable técnico ejecuta `docker compose exec app /app/api seed-demo --listings=1000`. Después, el dueño del producto busca 5 términos distintos y mide con cronómetro que los resultados aparezcan en menos de 2 s.
- [ ] Todos los precios de todas las pantallas aparecen con el formato `$1,250.00 MXN` (SC-011).
- [ ] Todos los textos y errores están en español de México (FR-052).
- [ ] En el teléfono (390 px) no hay desplazamiento horizontal; la barra inferior muestra Explorar, Publicar, Mensajes (con contador) y Mi cuenta.
- [ ] Una foto subida con datos GPS se descarga desde la app **sin** metadatos de ubicación (se puede revisar con cualquier visor EXIF).

---

## 6. Publicar en internet

**Opción A: VPS (DigitalOcean, Hetzner, etc.)**

```bash
# en el servidor, con Docker instalado y el DNS del dominio apuntando a su IP
git clone <repo> && cd mercadito-biker
cp deploy/.env.example deploy/.env    # APP_DOMAIN=mercaditobiker.mx, Gmail, contraseñas fuertes
docker compose -f deploy/docker-compose.yml --profile vps up -d --build
docker compose -f deploy/docker-compose.yml exec app /app/api seed-admin
```

Caddy obtiene el certificado HTTPS automáticamente. Para verificar, abre `https://{dominio}/healthz`.

**Opción B: PaaS (Railway, Render, Fly.io)**

1. Despliega el `Dockerfile` de la raíz como servicio web en el puerto 8080.
2. Agrega PostgreSQL y Redis gestionados, y copia sus URLs a `DATABASE_URL` y `REDIS_URL`.
3. Monta un volumen persistente en `/data/uploads`.
4. Define las demás variables de `.env.example` en el panel del proveedor.
5. Ejecuta `api seed-admin` una vez, desde la consola del proveedor.

**Respaldo mínimo**: haz un `pg_dump` diario de la base de datos y copia el volumen `/data/uploads`.
