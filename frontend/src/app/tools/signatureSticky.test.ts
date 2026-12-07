import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

const cssPath = resolve(import.meta.dirname, 'signature.css')

describe('signature sticky preview layout', () => {
  it('stretches the preview grid column so sticky can track page scroll', () => {
    const css = readFileSync(cssPath, 'utf8')
    const desktopWorkspace = css.match(/@media \(min-width: 1024px\)\s*\{[^}]*\.sig-workspace\s*\{[^}]*\}/s)?.[0] ?? ''
    expect(desktopWorkspace).not.toContain('align-items: start')
    expect(css).toContain('.sig-preview-column')
    expect(css).toMatch(/\.sig-preview-sticky[\s\S]*top:\s*var\(--sig-sticky-toolbar-offset/)
  })
})