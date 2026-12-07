/**
 * Vérifie que l’aperçu signature reste visible après scroll (CSS grille + sticky).
 *
 *   cd e2e && npm install && npx playwright install chromium
 *   node sig-preview-sticky-scroll.mjs
 */
import { chromium } from 'playwright'
import { readFileSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { dirname, join } from 'node:path'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const sigCss = readFileSync(join(root, 'frontend/src/app/tools/signature.css'), 'utf8')

const pageHtml = `<!doctype html>
<html lang="fr">
<head>
<meta charset="utf-8" />
<style>
:root {
  --color-canvas: #f8fafc;
  --color-line: #e2e8f0;
  --color-surface: #fff;
  --color-ink: #0f172a;
  --color-muted: #64748b;
  --color-brand-600: #2563eb;
  --color-brand-700: #1d4ed8;
}
body { margin: 0; font-family: system-ui, sans-serif; background: var(--color-canvas); }
${sigCss}
.sig-preview-column { display: block !important; }
.sig-filler { min-height: 2800px; background: linear-gradient(#fff,#f1f5f9); }
</style>
</head>
<body>
<div class="sig-page">
  <header class="sig-page-toolbar"><div>Personnaliser | Exporter</div></header>
  <div class="sig-workspace">
    <section class="sig-customize"><div class="sig-filler">Personnalisation</div></section>
    <aside class="sig-preview-column">
      <div class="sig-preview-sticky" data-testid="signature-preview-sticky">
        <div style="padding:1rem;border:1px solid var(--color-line);border-radius:12px;background:var(--color-surface)">
          <strong>Aperçu</strong>
          <p>Signature preview panel</p>
        </div>
      </div>
    </aside>
  </div>
  <section id="export" class="sig-export" data-testid="signature-export" style="min-height:400px;padding:1rem;background:var(--color-surface)">
    <h2>Exporter</h2>
  </section>
</div>
</body>
</html>`

const fail = (msg) => {
  console.error('FAIL:', msg)
  process.exitCode = 1
}

async function checkViewport(page, label) {
  await page.evaluate(() => window.scrollTo(0, 1500))
  await page.waitForTimeout(100)
  const box = await page.getByTestId('signature-preview-sticky').boundingBox()
  const vh = page.viewportSize().height
  const toolbarOffset = await page.evaluate(() => {
    const v = getComputedStyle(document.querySelector('.sig-page')).getPropertyValue('--sig-sticky-toolbar-offset').trim()
    const n = parseFloat(v)
    return Number.isFinite(n) ? n * 16 : 72
  })
  if (!box) fail(`${label}: preview sticky node missing`)
  else if (box.y < toolbarOffset - 8 || box.y + box.height > vh + 8) {
    fail(`${label}: preview out of viewport after scroll (y=${box.y}, h=${box.height}, vh=${vh}, toolbar=${toolbarOffset})`)
  } else {
    console.log(`${label}: preview in viewport y=${box.y.toFixed(0)} h=${box.height.toFixed(0)}`)
  }
  await page.evaluate(() => document.getElementById('export')?.scrollIntoView({ block: 'start' }))
  await page.waitForTimeout(100)
  const exportVisible = await page.getByTestId('signature-export').isVisible()
  if (!exportVisible) fail(`${label}: export section not reachable`)
}

const browser = await chromium.launch()
for (const size of [
  { width: 1280, height: 800, label: '1280x800' },
  { width: 1024, height: 768, label: '1024x768' },
]) {
  const page = await browser.newPage({ viewport: size })
  await page.setContent(pageHtml, { waitUntil: 'load' })
  await checkViewport(page, size.label)
  await page.close()
}
await browser.close()
console.log(process.exitCode ? 'FAILED' : 'OK')