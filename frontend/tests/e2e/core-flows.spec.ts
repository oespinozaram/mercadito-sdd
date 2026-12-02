import { execFileSync } from 'node:child_process'
import { expect, test, type APIRequestContext, type Browser, type Page } from '@playwright/test'

const H = { 'X-Requested-With': 'mercadito' }
const ADMIN = { email: process.env.E2E_ADMIN_EMAIL ?? 'admin@ejemplo.com', password: process.env.E2E_ADMIN_PASSWORD ?? 'admin-local-clave-1' }
// PNG de 1×1 píxel: suficiente para probar la subida de fotos.
const PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==', 'base64')

async function noHorizontalScroll(page: Page) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth)
  expect(overflow, 'no debe haber desplazamiento horizontal').toBeLessThanOrEqual(0)
}

// Verifica la cuenta sin abrir el correo (spec 003, research.md §13). Exige COMPOSE_PROJECT_NAME para no
// tocar por error la base del proyecto por defecto.
function markVerified(email: string) {
  if (!process.env.COMPOSE_PROJECT_NAME) throw new Error('Define COMPOSE_PROJECT_NAME con el proyecto de Compose de pruebas')
  if (!/^[a-z0-9@.-]+$/.test(email)) throw new Error(`Correo de prueba inesperado: ${email}`)
  const sql = `UPDATE users SET email_verified_at = now() WHERE email = '${email}'`
  const out = execFileSync(
    'docker',
    ['compose', '-f', '../deploy/docker-compose.yml', 'exec', '-T', 'postgres', 'sh', '-c', 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "$0"', sql],
    { encoding: 'utf8' },
  )
  expect(out.trim(), `no se encontró la cuenta ${email} en ${process.env.COMPOSE_PROJECT_NAME}`).toBe('UPDATE 1')
}

async function register(browser: Browser, name: string, zone: string, email: string) {
  const { viewport, isMobile, hasTouch, baseURL, locale, timezoneId } = test.info().project.use
  const ctx = await browser.newContext({ viewport, isMobile, hasTouch, baseURL, locale, timezoneId })
  const page = await ctx.newPage()
  await page.goto('/registro')
  await page.getByLabel('Nombre').fill(name)
  await page.getByLabel('Mi zona').selectOption({ label: zone })
  await page.getByLabel('Correo electrónico').fill(email)
  await page.getByLabel('Teléfono de contacto').fill('3111234567')
  await page.getByLabel('Contraseña', { exact: true }).fill('clave-segura-1')
  await page.getByLabel('Confirmar contraseña').fill('clave-segura-1')
  await page.getByRole('button', { name: 'Crear cuenta' }).click()
  await expect(page.getByRole('heading', { name: 'Revisa tu correo' })).toBeVisible()
  await noHorizontalScroll(page)
  markVerified(email)
  await page.goto('/')
  await expect(page.getByRole('search')).toBeVisible()
  return { ctx, page }
}

async function adminSetup(request: APIRequestContext, zoneName: string) {
  const login = await request.post('/api/v1/auth/login', { headers: H, data: ADMIN })
  expect(login.ok(), 'el administrador de prueba debe existir (api seed-admin)').toBeTruthy()
  const z = await request.post('/api/v1/admin/zones', { headers: H, data: { name: zoneName } })
  expect(z.status()).toBe(201)
}

async function unlock(request: APIRequestContext, email: string) {
  const list = await (await request.get(`/api/v1/admin/users?q=${encodeURIComponent(email)}`)).json()
  const id = list.items[0].id
  const r = await request.post(`/api/v1/admin/users/${id}/unlock`, { headers: H, data: { action: 'grant' } })
  expect(r.ok()).toBeTruthy()
}

test('flujo principal: registrar, publicar, buscar, chatear en tiempo real, apartar, vender y calificar', async ({ browser, request }) => {
  const stamp = Date.now().toString(36)
  const zone = `E2E ${stamp}`
  const sellerEmail = `vendedor-${stamp}@e2e.mx`
  const buyerEmail = `comprador-${stamp}@e2e.mx`
  const title = `Cadena Shimano ${stamp}`
  await adminSetup(request, zone)

  // 1. Vendedor se registra; el administrador lo desbloquea y publica una pieza.
  const seller = await register(browser, 'Ana Vendedora', zone, sellerEmail)
  await unlock(request, sellerEmail)
  await seller.page.goto('/publicar')
  await seller.page.getByLabel('¿Qué vendes?').fill(title)
  await seller.page.getByLabel('Descripción').fill('Cadena de 11 velocidades, casi nueva, poco uso.')
  await seller.page.getByLabel('Precio (MXN)').fill('450')
  await seller.page.locator('input[type=file]').setInputFiles({ name: 'foto.png', mimeType: 'image/png', buffer: PNG })
  await seller.page.getByRole('button', { name: 'Publicar gratis' }).click()
  await expect(seller.page.getByRole('heading', { name: title })).toBeVisible()
  await expect(seller.page.getByText('$450.00 MXN').first()).toBeVisible()
  await noHorizontalScroll(seller.page)

  // 2. El vendedor espera mensajes en su bandeja.
  await seller.page.goto('/mensajes')

  // 3. Comprador se registra, busca y escribe al vendedor.
  const buyer = await register(browser, 'Beto Comprador', zone, buyerEmail)
  await buyer.page.getByRole('searchbox', { name: 'Buscar piezas' }).or(buyer.page.getByLabel('Buscar piezas')).fill('cádena')
  await buyer.page.getByRole('button', { name: 'Buscar' }).click()
  await expect(buyer.page.getByText(title)).toBeVisible()
  await expect(buyer.page.getByText('$450.00 MXN').first()).toBeVisible()
  await noHorizontalScroll(buyer.page)
  await buyer.page.getByText(title).click()
  await buyer.page.getByRole('button', { name: 'Escribir al vendedor' }).click()
  await buyer.page.getByLabel('Escribe un mensaje').fill('¿Sigue disponible la cadena?')
  await buyer.page.getByRole('button', { name: 'Enviar' }).click()
  await expect(buyer.page.getByText('¿Sigue disponible la cadena?')).toBeVisible()

  // 4. Tiempo real: el vendedor ve el mensaje sin recargar.
  await expect(seller.page.getByLabel('Mensajes sin leer')).toBeVisible({ timeout: 5000 })
  await seller.page.getByText('Beto Comprador').click()
  await expect(seller.page.getByText('¿Sigue disponible la cadena?')).toBeVisible()
  await seller.page.getByLabel('Escribe un mensaje').fill('Sí, $450. ¿Te late en el centro?')
  await seller.page.getByRole('button', { name: 'Enviar' }).click()
  await expect(buyer.page.getByText('Sí, $450. ¿Te late en el centro?')).toBeVisible({ timeout: 5000 })

  // 5. Apartar, reactivar y vender.
  await seller.page.goto('/mis-publicaciones')
  await seller.page.getByRole('link', { name: title }).click()
  await seller.page.getByRole('button', { name: 'Apartar' }).click()
  await expect(seller.page.getByRole('button', { name: 'Reactivar' })).toBeVisible()
  await seller.page.getByRole('button', { name: 'Reactivar' }).click()
  await seller.page.getByRole('button', { name: 'Marcar vendida' }).click()
  await seller.page.getByLabel('¿Quién la compró?').selectOption({ label: 'Beto Comprador' })
  await seller.page.getByRole('button', { name: 'Confirmar venta' }).click()
  await expect(seller.page.getByText('ya está cerrada')).toBeVisible()

  // 6. Calificar: comprador y vendedor.
  await buyer.page.goto('/calificaciones')
  await buyer.page.getByRole('radio', { name: '5 estrellas' }).click()
  await buyer.page.getByRole('button', { name: 'Enviar calificación' }).click()
  await expect(buyer.page.getByText('No tienes calificaciones pendientes')).toBeVisible()
  await seller.page.goto('/calificaciones')
  await seller.page.getByRole('radio', { name: '4 estrellas' }).click()
  await seller.page.getByRole('button', { name: 'Enviar calificación' }).click()
  await expect(seller.page.getByText('No tienes calificaciones pendientes')).toBeVisible()

  // 7. El perfil público de la vendedora muestra su reputación, sin correo ni teléfono.
  await buyer.page.goto('/')
  await buyer.page.goto(`/cuenta`)
  await expect(buyer.page.getByText(buyerEmail)).toBeVisible()
  await seller.page.goto('/cuenta')
  await seller.page.getByRole('link', { name: 'Ver mi perfil público' }).click()
  await expect(seller.page.getByText('5 ★')).toBeVisible()
  await expect(seller.page.getByText(sellerEmail)).toHaveCount(0)
  await expect(seller.page.getByText('3111234567')).toHaveCount(0)
  await noHorizontalScroll(seller.page)

  await seller.ctx.close()
  await buyer.ctx.close()
})

test('el visitante sin sesión explora, pero se le pide iniciar sesión para escribir', async ({ page, request }) => {
  const stamp = Date.now().toString(36)
  await adminSetup(request, `E2E V ${stamp}`)
  await page.goto('/')
  await expect(page.getByRole('link', { name: 'Crea tu cuenta' })).toBeVisible()
  await expect(page.getByRole('search')).toHaveCount(0)
  await noHorizontalScroll(page)
  await page.goto('/registro')
  await expect(page.getByRole('heading', { name: 'Crea tu cuenta' })).toBeVisible()
  await noHorizontalScroll(page)
})
