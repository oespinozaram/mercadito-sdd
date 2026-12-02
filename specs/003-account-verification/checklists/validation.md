# Validación manual: feature 003 (T050)

**Guía**: [quickstart.md](../quickstart.md) · **Fecha**: 2026-12-01

- ✅ **auto**: lo cubren las pruebas automáticas.
- ✅ **app**: además se recorrió en la app, en un entorno aislado con Gmail vacío (enlace tomado del
  registro de la app).
- ⏳: pendiente del dueño del producto (Principio IV).

> **Antes de empezar**: cierra la prueba de Gmail de la 002 (T048) y crea las cuentas de la Historia 5
> (un ciclista, un mecánico y una tienda en revisión) **antes** de actualizar la app.

## Historia 1: verificar el correo

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1 | Registro: pantalla con la dirección y aviso fijo (SC-001) | ✅ app · ⏳ | Falta el cronómetro con correo real |
| 2 | 10 correos en menos de 2 min, de "Mercadito Biker" (SC-002) | ⏳ | Requiere Gmail real |
| 3–4 | Abrir sin pulsar no verifica; el botón sí, y la otra sesión busca al recargar (SC-007) | ✅ app | `us11 › VerificarCorreo`, `verifyEmail.test.tsx` |
| 5–6 | Enlace repetido e inventado | ✅ app | Igual. El inventado, solo auto |
| 7 | Registro de tienda (SC-010) | ✅ auto · ⏳ | `us11`, `registerConfirm.test.tsx` |
| — | Vence a las 24 h | ✅ auto | Reloj simulado |

## Historia 2: uso limitado

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1 | Listado de su zona y vecinas, sin buscador ni filtro (SC-005) | ✅ auto · ⏳ | En la app se vio sin publicaciones; falta verlo con datos |
| 2 | Detalle abierto; el chat pide verificar | ✅ auto (API) · ⏳ | Falta ver el botón en la app |
| 3 | Enlace con búsqueda o filtro: aviso, sin resultados (SC-005) | ✅ app | `exploreModes.test.tsx` |
| 4 | Pantallas bloqueadas | ✅ app (Publicar) · ⏳ las demás | `us11 › UsoLimitado` |
| 5–6 | Desbloqueo sin verificar; volver a entrar | ✅ auto · ⏳ | `us11 › UsoLimitado` |
| 7 | Visitante: todas las zonas, detalle e invitación (SC-005) | ✅ auto · ⏳ | `us11`, `exploreModes.test.tsx`, e2e |
| 8 | 10 cuentas `.invalid` no pueden nada (SC-003) | ✅ auto · ⏳ | Falta hacerlo con las 10 |
| 9 | Tienda: verificación y aprobación | ✅ auto · ⏳ | `us11 › UsoLimitado` |

## Historia 3: confirmar contraseña

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1 | Distintas: error, se conservan los datos, sin correo (SC-004) | ✅ app · ⏳ los 10 intentos | `us11 › ConfirmarContrasena`, `registerConfirm.test.tsx` |
| 2–4 | Vacía, cortas y corregir | ✅ auto (corregir: app) | Igual |

## Historia 4: reenviar

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1–2 | 3 reenvíos, espera en el 4º, solo sirve el último enlace (SC-006) | ✅ app · ⏳ con correo real | `us11 › Reenviar` |
| 3 | Verificada: sin aviso | ✅ app | `exploreModes.test.tsx` |
| 4 | Límite por red | ✅ auto · ⏳ | `us11 › Reenviar` |
| 5 | Tope diario (SC-011) | ✅ auto · ⏳ | `us11 › Reenviar`, `formatWaitHours.test.ts` |

## Historia 5: cuentas anteriores

| # | Qué | Estado | Cómo se comprobó / qué falta |
|---|-----|--------|------------------------------|
| 1–2 | Siguen igual, sin aviso (SC-009) | ✅ auto · ⏳ | `us11 › CuentasAnteriores` migra una base con datos |

## Regresión (SC-008)

| Qué | Estado |
|-----|--------|
| Backend: `go vet` y `go test -count=1 ./...` | ✅ todo pasa |
| Frontend: `tsc`, `eslint`, `npm run build` y Vitest | ✅ 40 pruebas |
| e2e en teléfono y escritorio, entorno aislado | ✅ 4 de 4 |
| Rendimiento de la búsqueda (001, SC-003) | ✅ p95 de 8.5 ms sin caché |
| Recorrido completo a mano con cuenta verificada y con administrador | ⏳ |

## Antes de publicar

- [ ] Confirmar la cuota diaria de la cuenta de Gmail y ajustar `RATE_LIMIT_VERIFY_EMAILS_PER_DAY`.
- [ ] T048 de la 002 cerrada.
- [ ] Filas ⏳ de este archivo.
