import { readFileSync, readdirSync, statSync } from 'node:fs'
import { join, relative } from 'node:path'
import { fr } from '../i18n/fr'
import { en } from '../i18n/en'

const root = join(__dirname, '..')

function walk(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const p = join(dir, name)
    return statSync(p).isDirectory() ? walk(p) : [p]
  })
}

const sources = walk(root).filter((f) => /\.(tsx?|css)$/.test(f) && !f.includes(`${join('src', 'test')}`))

function flatten(obj: unknown, prefix = ''): string[] {
  if (obj === null || typeof obj !== 'object') return [prefix]
  return Object.entries(obj as Record<string, unknown>).flatMap(([k, v]) => flatten(v, prefix ? `${prefix}.${k}` : k))
}

describe('CSP-safe sources', () => {
  it('never uses inline style attributes', () => {
    const offenders = sources
      .filter((f) => f.endsWith('.tsx'))
      .filter((f) => /\bstyle=\{|\bstyle="/.test(readFileSync(f, 'utf8')))
      .map((f) => relative(root, f))
    expect(offenders).toEqual([])
  })

  it('never loads resources from external origins', () => {
    const offenders = sources
      .filter((f) => f.endsWith('.css'))
      .filter((f) => /@import\s+url\(\s*['"]?https?:|url\(\s*['"]?https?:/.test(readFileSync(f, 'utf8')))
      .map((f) => relative(root, f))
    expect(offenders).toEqual([])
    const html = readFileSync(join(root, '..', 'index.html'), 'utf8')
    expect(html).not.toMatch(/(src|href)="https?:/)
    expect(html).not.toMatch(/\sstyle=/)
    expect(html).toContain('<!--webcard:head-->')
  })

  it('does not inject raw HTML', () => {
    const offenders = sources.filter((f) => /dangerouslySetInnerHTML|\.innerHTML\s*=|\.outerHTML\s*=|insertAdjacentHTML/.test(readFileSync(f, 'utf8'))).map((f) => relative(root, f))
    expect(offenders).toEqual([])
  })
})

describe('i18n dictionaries', () => {
  const frKeys = new Set(flatten(fr))
  const enKeys = new Set(flatten(en))

  it('have the same keys in French and English', () => {
    expect([...frKeys].filter((k) => !enKeys.has(k))).toEqual([])
    expect([...enKeys].filter((k) => !frKeys.has(k))).toEqual([])
  })

  it('have no empty translations', () => {
    const empty = (d: unknown) => flatten(d).filter((k) => k.split('.').reduce<unknown>((o, p) => (o as Record<string, unknown>)?.[p], d) === '')
    expect(empty(fr)).toEqual([])
    expect(empty(en)).toEqual([])
  })

  it('define every static key used in the code', () => {
    const missing = new Set<string>()
    const re = /\bt\(\s*'([A-Za-z0-9_.-]+)'\s*([,)])/g
    for (const f of sources.filter((x) => /\.tsx?$/.test(x))) {
      const src = readFileSync(f, 'utf8')
      for (const m of src.matchAll(re)) {
        const key = m[1]
        if (!key.includes('.') || key.endsWith('.')) continue
        const known = frKeys.has(key) || frKeys.has(`${key}_one`) || [...frKeys].some((k) => k.startsWith(`${key}.`))
        if (!known) missing.add(`${relative(root, f)}: ${key}`)
      }
    }
    expect([...missing]).toEqual([])
  })

  it('define every namespace used to build dynamic keys', () => {
    const missing = new Set<string>()
    const re = /\bt\(\s*(?:'([A-Za-z0-9_.]+)\.'\s*\+|`([A-Za-z0-9_.]+)\.\$\{)/g
    for (const f of sources.filter((x) => /\.tsx?$/.test(x))) {
      for (const m of readFileSync(f, 'utf8').matchAll(re)) {
        const prefix = m[1] ?? m[2]
        if (![...frKeys].some((k) => k.startsWith(`${prefix}.`))) missing.add(`${relative(root, f)}: ${prefix}`)
      }
    }
    expect([...missing]).toEqual([])
  })
})
