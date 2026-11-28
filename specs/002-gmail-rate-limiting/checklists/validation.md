# Validación manual: feature 002 (T048)

**Guía**: [quickstart.md](../quickstart.md) · **Fecha**: 2026-11-28

Las filas marcadas ✅ se comprobaron durante la implementación. Las ⏳ necesitan a una persona
(Principio IV) o una cuenta de Gmail real, y quedan **pendientes del dueño del producto**.

## Historia 1: correo con Gmail

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1 | Arranca solo con `GMAIL_ADDRESS` y `GMAIL_APP_PASSWORD` | ⏳ | Requiere una cuenta de Gmail con contraseña de aplicación. La validación de configuración está cubierta por `config_test.go` |
| 2 | El correo llega en menos de 2 min, en español y de "Mercadito Biker" (SC-002) | ⏳ | Requiere Gmail real |
| 3 | El enlace funciona y la contraseña anterior deja de servir | ✅ | Integración `us1_registration_test.go` (sin cambios) |
| 4 | Con la contraseña incorrecta: mismo mensaje y el correo no llega (SC-008) | ⏳ | Requiere Gmail real. El motivo legible para el operador está cubierto por `explain_test.go` y `background_test.go` |
| 5 | En producción no arranca si falta un dato (FR-006) | ✅ | `config_test.go › TestGmailProductionRequired` |
| 6 | En desarrollo, sin Gmail, el enlace queda en el registro (FR-007) | ✅ | Stack aislado: `correo modo=registro` al arrancar; `mail_test.go` |
| — | Avisos de arranque (FR-022) | ✅ | Stack aislado con el `.env` real: aparecieron el aviso de `SMTP_*` y `correo modo=registro` |

## Historia 2: acciones sensibles

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1 | Login: el intento 11 muestra el aviso; otra persona en la misma red entra (FR-010) | ✅ auto · ⏳ en la app | `ratelimit_test.go`. Falta verlo en la app |
| 2–3 | Restablecer: máximo 3 correos por dirección, sin revelar nada (FR-011, FR-020) | ✅ auto · ⏳ en la app | `ratelimit_test.go` |
| 4–6 | Restablecer y registro por red, y recuperación al vencer la ventana | ✅ auto · ⏳ en la app | `ratelimit_test.go` |
| — | IP no falsificable sin proxies de confianza (FR-018) | ✅ | `ratelimit_test.go` |

## Historia 3: límite general

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1 | 30 min de uso a mano sin ver el aviso (SC-004) | ✅ parcial · ⏳ | Las 4 pruebas e2e (flujo completo en teléfono y escritorio) pasan con los límites por defecto. Faltan los 30 min a mano |
| 2–3 | Con límite 20: aviso único con cuenta regresiva; el chat conserva el texto (SC-005, FR-017) | ✅ auto · ⏳ en la app | `rateLimitNotice.test.tsx`, `chatKeepsText.test.tsx` |
| 4–5 | Otro usuario no se ve afectado; dos dispositivos suman (SC-006) | ✅ auto · ⏳ en la app | `ratelimit_test.go › TestGeneralLimit` |
| — | Encabezados `RateLimit-*`; `/healthz` no cuenta; ruta inexistente sí cuenta | ✅ | `curl` contra el stack aislado y `ratelimit_test.go` |

## Despliegue en VPS con Caddy

| Qué | Estado |
|-----|--------|
| `TRUSTED_PROXIES` + `APP_BIND=127.0.0.1` con un dominio real | ⏳ No hay VPS disponible en esta máquina |
