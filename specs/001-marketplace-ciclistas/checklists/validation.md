# Registro de validación: Mercadito Biker v1

**Fecha**: 2026-11-27 · **Guía seguida**: [quickstart.md](../quickstart.md) §2, §4 y §5

## Resultado automático (verificado en esta máquina)

| Suite | Resultado |
|-------|-----------|
| Go: pruebas de integración con PostgreSQL 18 y Redis 8 reales (`tests/integration`) | ✅ pasan (US1–US10, privacidad, rendimiento) |
| Go: pruebas unitarias (`textnorm`, `storage` con EXIF/GPS, `trust.NextStatus`) | ✅ pasan |
| Frontend: Vitest (formato MXN y fechas) | ✅ 3/3 |
| Frontend: `tsc`, ESLint y `vite build` | ✅ sin errores |
| E2E Playwright contra `docker compose` (flujo completo + visitante) | ✅ 4/4 en **teléfono 390×844** y **escritorio 1280×800** |
| Rendimiento (SC-003): búsqueda con 1,000 publicaciones, sin caché | ✅ p95 ≈ 7 ms (meta interna: 300 ms; meta de la spec: 2 s) |

El E2E recorre: registro → desbloqueo por el administrador → publicar con foto → buscar con acento y mayúsculas → chat con aviso **en tiempo real** sin recargar → apartar → reactivar → vender → calificar ambos → perfil público sin correo ni teléfono. En cada página clave comprueba que **no hay desplazamiento horizontal**.

## Historias (quickstart §5)

| Historia | Cubierta por | Estado |
|----------|--------------|--------|
| US1 Registro y perfil | `us1_registration_test`, E2E | ✅ |
| US2 Buscar por zona | `us2_search_test`, E2E | ✅ |
| US3 Publicar | `us3_publish_test`, E2E | ✅ |
| US4 Chat en tiempo real | `us4_chat_test` (WebSocket real), E2E | ✅ |
| US5 Apartar / vender / cerrar | `us5_lifecycle_test`, E2E | ✅ |
| US6 Avales | `us6_endorsements_test`, `NextStatus` | ✅ |
| US7 Calificaciones | `us7_ratings_test`, E2E | ✅ |
| US8 Administración | `us8_admin_test` | ✅ |
| US9 Promoción de publicación (incl. vencimiento a 30 días con reloj simulado) | `us9_listing_promo_test` | ✅ |
| US10 Tiendas y promociones por palabra clave | `us10_shops_test` | ✅ |

## Revisión transversal

- [x] **Precios** con `$1,250.00 MXN`: toda la UI pasa por `formatMXN`; búsqueda en el código sin precios armados a mano (SC-011).
- [x] **Textos en es-MX**: revisión del código sin textos en inglés; se tradujeron los valores crudos del panel de administración (`active`, `rider`…) (FR-052).
- [x] **Sin desplazamiento horizontal** en 390 px (E2E).
- [x] **Fotos sin GPS/EXIF**: prueba unitaria con un JPEG que trae coordenadas.
- [x] **Correo real por SMTP**: el enlace de recuperación llegó a Mailpit desde el contenedor.
- [x] **SC-003**: `api seed-demo` + prueba de rendimiento.

## Defecto encontrado y corregido durante la validación

Al probar contra el contenedor real, **publicar con foto devolvía 500**: el volumen `/data/uploads` pertenecía a `root` y la app corre como no-root. Las pruebas con contenedores de base de datos no lo detectaban. Se corrigió en el `Dockerfile` y se documentó en [deploy/README.md](../../../deploy/README.md). Además, el log ahora registra los errores internos.

## Pendiente: requiere a una persona o a un entorno real

- **Revisión visual en un teléfono real** (la prueba automática comprueba el tamaño, no la estética ni la comodidad al tocar).
- **SC-008**: prueba de usabilidad con ~10 personas (90 % encuentra una pieza y escribe al vendedor sin ayuda).
- **SC-009 y SC-010**: se miden después del lanzamiento, en el panel `Administración › Métricas`.
- **Dominio público con HTTPS de Let's Encrypt y un PaaS real**: solo se probó Caddy con `localhost`.
- **SMTP de producción** (solo se probó Mailpit).
- **Cronómetro de SC-004** (chat < 3 s) con personas en dos teléfonos reales; la prueba automática exige < 3 s en el mismo equipo.
