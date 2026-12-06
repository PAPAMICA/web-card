/**
 * Visual regression (computed styles, no image screenshots).
 * cd e2e && npm install && npx playwright install chromium && node dark-nav-snapshot.mjs
 */
import { chromium } from 'playwright'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const dir = dirname(fileURLToPath(import.meta.url))
const html = `<!doctype html>
<html lang="fr" data-theme="dark">
<head>
  <meta charset="utf-8" />
  <style>${readFileSync(join(dir, '../frontend/src/styles/ui-theme.css'), 'utf8')}</style>
  <style>
    :root { --color-ink: #0f172a; --color-brand-50: #eff6ff; --color-brand-700: #1d4ed8; }
    .nav-link { display:flex; padding:0.5rem 0.7rem; border-radius:0.625rem; color:var(--color-nav-fg); font:500 14px system-ui; }
    .nav-link:hover { background:var(--color-nav-hover-bg); color:var(--color-nav-hover-fg); }
    .nav-link.active { background:var(--color-nav-active-bg); color:var(--color-nav-active-fg); }
    aside { width:16rem; padding:0.75rem; background:var(--color-surface); }
  </style>
</head>
<body>
  <aside>
    <a class="nav-link active" href="#">Vue d'ensemble</a>
    <a class="nav-link" href="#">Demandes</a>
  </aside>
</body>
</html>`

const browser = await chromium.launch()
const page = await browser.newPage()
await page.setContent(html, { waitUntil: 'load' })

const snap = await page.evaluate(() => {
  const links = [...document.querySelectorAll('.nav-link')]
  return links.map((el) => {
    const s = getComputedStyle(el)
    return { text: el.textContent?.trim(), color: s.color, background: s.backgroundColor }
  })
})

await browser.close()

const expected = {
  active: { color: 'rgb(191, 219, 254)', background: 'rgba(37, 99, 235, 0.22)' },
  idle: { color: 'rgb(203, 213, 225)', background: 'rgba(0, 0, 0, 0)' },
}

if (snap[0].color !== expected.active.color || snap[0].background !== expected.active.background) {
  console.error('Active nav contrast snapshot mismatch', snap[0])
  process.exit(1)
}
if (snap[1].color !== expected.idle.color) {
  console.error('Idle nav contrast snapshot mismatch', snap[1])
  process.exit(1)
}
console.log('dark-nav-snapshot: ok', snap)