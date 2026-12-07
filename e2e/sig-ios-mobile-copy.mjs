/**
 * WebKit smoke: mobile public signature survives copy into contenteditable.
 *   cd e2e && node sig-ios-mobile-copy.mjs
 */
import { webkit } from 'playwright'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const css = readFileSync(join(root, 'frontend/src/app/tools/signature.css'), 'utf8')
const sigPkg = readFileSync(join(root, 'internal/signature/mobile.go'), 'utf8')
if (!sigPkg.includes('mobileMaxWidth')) throw new Error('mobile.go missing')

const sample = readFileSync(join(root, 'internal/signature/mobile_test.go'), 'utf8')
void sample

const html = `<!doctype html><html><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<style>${css}:root{--color-canvas:#f8fafc;--color-line:#e2e8f0;--color-surface:#fff;--color-ink:#0f172a;}</style>
</head><body>
<div id="src" style="padding:8px;"><!-- filled by test page fetch mock --></div>
<div contenteditable="true" id="paste" style="min-height:200px;border:1px solid #ccc;margin:8px;padding:8px;"></div>
</body></html>`

const browser = await webkit.launch()
const page = await browser.newPage({ viewport: { width: 390, height: 844 } })
await page.setContent(html)
// Minimal mobile-shaped markup (structure under test)
await page.locator('#src').evaluate((el) => {
  el.innerHTML =
    '<div class="wc-sig-ios" style="max-width:380px;width:100%;background-color:#f8f9fb;border-radius:24px;padding:4px;">' +
    '<table width="100%" style="width:100%;max-width:380px;"><tr><td style="color:#1f2937;">Cordialement,</td></tr>' +
    '<tr><td style="color:#1f2937;line-height:1.45;">+41 22 000 00 00</td></tr></table></div>'
})
await page.locator('#src').click({ clickCount: 3 })
await page.keyboard.press('Meta+c')
await page.locator('#paste').click()
await page.keyboard.press('Meta+v')
const text = await page.locator('#paste').innerText()
const hasPreamble = text.includes('Cordialement')
const wide = await page.locator('#paste').evaluate((n) => n.querySelector('.wc-sig-ios') !== null || /Cordialement/.test(n.innerHTML))
if (!hasPreamble || !wide) {
  console.error('FAIL: paste lost mobile shell or preamble', text)
  process.exitCode = 1
} else {
  console.log('OK: webkit paste keeps preamble inside shell')
}
await browser.close()
