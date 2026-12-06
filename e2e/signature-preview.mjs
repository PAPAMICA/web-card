// End-to-end check of the signature preview and the saved virtual background.
//
//   cd e2e && npm install && npx playwright install chromium
//   BASE=http://localhost:8080 ADMIN_EMAIL=admin@example.com LOG=/tmp/smoke.log CARD=<card uuid> node signature-preview.mjs
//
// The server must run with SMTP disabled so the magic link is written to LOG.
// Set VIDEO=<dir> to record the run.
import { chromium } from 'playwright'
import { readFileSync } from 'node:fs'

const BASE = process.env.BASE ?? 'http://localhost:8080'
const LOG = process.env.LOG ?? '/tmp/smoke.log'
const CARD = process.env.CARD
const EMAIL = process.env.ADMIN_EMAIL ?? 'admin@example.com'
if (!CARD) throw new Error('CARD is required')

const fail = (msg) => {
  console.error('FAIL:', msg)
  process.exitCode = 1
}

const browser = await chromium.launch()
const size = { width: 1440, height: 1000 }
const context = await browser.newContext({ viewport: size, ...(process.env.VIDEO ? { recordVideo: { dir: process.env.VIDEO, size } } : {}) })
await context.addInitScript(() => {
  // Visible cursor for the recording; it never intercepts clicks.
  window.addEventListener('DOMContentLoaded', () => {
    const dot = document.createElement('div')
    dot.setAttribute('aria-hidden', 'true')
    Object.assign(dot.style, { position: 'fixed', width: '18px', height: '18px', borderRadius: '50%', background: 'rgba(37,99,235,.55)', border: '2px solid #fff', pointerEvents: 'none', zIndex: 99999, transform: 'translate(-50%,-50%)', left: '-40px', top: '-40px' })
    document.body.appendChild(dot)
    window.addEventListener('mousemove', (e) => Object.assign(dot.style, { left: e.clientX + 'px', top: e.clientY + 'px' }), true)
  })
})
const page = await context.newPage()

await page.goto(BASE + '/login')
await page.getByLabel(/e-mail/i).first().fill(EMAIL)
await page.getByRole('button', { name: /Recevoir mon lien|Send me a link/ }).click()
await page.waitForTimeout(800)
const link = [...readFileSync(LOG, 'utf8').matchAll(/link="?([^"\s]+)/g)].pop()[1]
await page.goto(link)
await page.locator('button[type=submit]').click()
await page.waitForURL(/\/(app|admin)/)

// Give the card a photo, a logo and a dark-background logo, uploaded from the page itself.
await page.goto(`${BASE}/admin/cards/${CARD}`)
const uploaded = await page.evaluate(async (id) => {
  const make = (fill, w, h) =>
    new Promise((resolve) => {
      const c = document.createElement('canvas')
      c.width = w
      c.height = h
      const g = c.getContext('2d')
      g.fillStyle = fill
      g.beginPath()
      g.arc(w / 2, h / 2, Math.min(w, h) / 2, 0, Math.PI * 2)
      g.fill()
      c.toBlob(resolve, 'image/png')
    })
  const out = []
  for (const [kind, fill, w, h] of [
    ['avatar', '#dc2626', 200, 200],
    ['logo', '#0f172a', 300, 100],
    ['logo_dark', '#f8fafc', 300, 100],
  ]) {
    const fd = new FormData()
    fd.append('file', await make(fill, w, h), kind + '.png')
    const r = await fetch(`/api/cards/${id}/images/${kind}`, { method: 'POST', body: fd, credentials: 'same-origin' })
    out.push(kind + ':' + r.status)
  }
  return out
}, CARD)
console.log('uploads', uploaded.join(' '))

async function checkPreview(label) {
  const frameEl = page.getByTestId('signature-preview')
  await frameEl.waitFor()
  const frame = await (await frameEl.elementHandle()).contentFrame()
  await frame.waitForLoadState('load')
  await page.waitForTimeout(600)
  const imgs = await frame.$$eval('img', (list) => list.map((i) => ({ src: i.src, w: i.naturalWidth, done: i.complete })))
  if (imgs.length < 2) fail(`${label}: expected the photo and the logo, got ${imgs.length} images`)
  for (const i of imgs) if (!i.done || i.w === 0) fail(`${label}: image not loaded ${i.src}`)
  const box = await frameEl.evaluate((el) => ({ h: el.clientHeight, doc: el.contentDocument.documentElement.scrollHeight }))
  if (Math.abs(box.h - box.doc) > 2) fail(`${label}: frame ${box.h}px for ${box.doc}px of content (inner scroll)`)
  console.log(`${label}: ${imgs.length} images loaded (${imgs.map((i) => i.w).join(',')}px wide), frame ${box.h}px = content ${box.doc}px`)
  return imgs
}

await page.goto(`${BASE}/admin/cards/${CARD}/signature`)
await page.waitForLoadState('networkidle')
await checkPreview('light preview')
await page.getByRole('radio', { name: 'Sombre' }).hover()
await page.getByRole('radio', { name: 'Sombre' }).click()
await checkPreview('dark preview')
for (const layout of ['Corporate', 'Direction', 'Deux colonnes', 'Centrée']) {
  const btn = page.getByRole('button', { name: new RegExp(layout) })
  await btn.hover()
  await btn.click()
  await page.waitForTimeout(500)
  await checkPreview('layout ' + layout)
}
await page.getByText('Couleurs et icônes', { exact: true }).click().catch(() => {})
const bg = page.getByRole('switch', { name: 'Fond coloré' })
await bg.scrollIntoViewIfNeeded()
await bg.click()
await page.waitForTimeout(500)
const withBg = await checkPreview('coloured background')
if (!withBg.some((i) => i.src.includes('/assets/logo_dark.'))) fail('dark logo not used on a dark signature background')

// Virtual background: preview, save, reload.
await page.goto(`${BASE}/admin/cards/${CARD}/backgrounds`)
await page.waitForLoadState('networkidle')
await page.waitForTimeout(800)
const corner = page.getByRole('button', { name: 'Cadre architecte' })
await corner.hover()
await corner.click()
await page.getByRole('radio', { name: 'Sombre' }).click()
await page.waitForTimeout(600)
const painted = await page.getByTestId('vbg-preview').evaluate((c) => {
  const d = c.getContext('2d').getImageData(0, 0, c.width, c.height).data
  const colours = new Set()
  for (let i = 0; i < d.length; i += 4 * 997) colours.add(`${d[i]},${d[i + 1]},${d[i + 2]}`)
  return { w: c.width, h: c.height, colours: colours.size }
})
if (painted.colours < 4) fail('virtual background preview looks blank')
console.log('vbg preview', painted)
const save = page.getByRole('button', { name: 'Enregistrer ce fond' })
await save.hover()
await save.click()
await page.waitForTimeout(800)
await page.reload()
await page.waitForLoadState('networkidle')
await page.waitForTimeout(800)
const state = await page.getByRole('button', { name: /^Enregistré$/ }).count()
const active = await page.locator('.vbg-template-active').innerText()
if (!state || !active.includes('Cadre architecte')) fail(`saved background not reloaded (${active})`)
console.log('vbg reloaded with', active.trim())
const [download] = await Promise.all([page.waitForEvent('download'), page.getByRole('button', { name: 'Télécharger' }).click()])
console.log('download', download.suggestedFilename())
await page.waitForTimeout(500)

const video = page.video()
await context.close()
if (video) console.log('video', await video.path())
await browser.close()
console.log(process.exitCode ? 'FAILED' : 'OK')
