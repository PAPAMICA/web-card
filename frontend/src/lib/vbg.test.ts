import { describe, expect, it } from 'vitest'
import { VBG_TEMPLATES, logoBackground, migrateVbgOptions, normalizeVbgTemplate, placements, type VbgOptions } from './vbg'

const base: VbgOptions = {
  template: 'studio',
  tone: 'light',
  color1: '#1d4ed8',
  color2: '#1d4ed8',
  accent: '#f59e0b',
  gradient: false,
  side: 'left',
  font: 'inter',
  plate: 'photo',
  showName: true,
  showJob: true,
  showCompany: true,
  showPhone: false,
  showEmail: false,
  showWebsite: false,
  tagline: '',
  qr: true,
  qrPos: 'text',
  qrLabel: true,
  logoPos: 'tl',
  logoSize: 120,
}

describe('normalizeVbgTemplate', () => {
  it('offers six designs', () => {
    expect(VBG_TEMPLATES).toHaveLength(6)
  })
  it('maps every retired id to a current design', () => {
    for (const old of ['minimal', 'gradient', 'blur', 'block', 'geometric', 'corporate', 'mono', 'watermark', 'lowerthird', 'qrcorner', 'dark', 'light', 'brand']) {
      expect(VBG_TEMPLATES).toContain(normalizeVbgTemplate(old))
    }
    expect(normalizeVbgTemplate('lowerthird')).toBe('nameplate')
    expect(normalizeVbgTemplate('block')).toBe('panel')
    expect(normalizeVbgTemplate('nope')).toBe('studio')
  })
})

describe('migrateVbgOptions', () => {
  it('keeps the meaning of saved legacy options', () => {
    expect(migrateVbgOptions({ style: 'dark' })).toMatchObject({ template: 'studio', tone: 'dark' })
    expect(migrateVbgOptions({ template: 'qrcorner' })).toMatchObject({ template: 'frame', qrPos: 'corner' })
    expect(migrateVbgOptions({ template: 'minimal', showContact: true })).toMatchObject({ showPhone: true, showEmail: true, showWebsite: true })
  })
})

describe('placements', () => {
  it('keeps the text corner free and avoids the QR corner', () => {
    expect(placements({ ...base, logoPos: 'bl' }).logo).toBe('tl')
    expect(placements({ ...base, logoPos: 'tl', qrPos: 'corner' })).toEqual({ logo: 'tr', qrCorner: 'tl' })
    expect(placements({ ...base, side: 'right', logoPos: 'br' }).logo).toBe('tr')
    expect(placements({ ...base, logoPos: 'none' }).logo).toBe('none')
  })
})

describe('logoBackground', () => {
  it('follows the tone on neutral templates', () => {
    expect(logoBackground(base)).toBe('#f6f6f4')
    expect(logoBackground({ ...base, tone: 'dark' })).toBe('#1b1e24')
  })
  it('uses the colour behind the logo', () => {
    expect(logoBackground({ ...base, template: 'brand' })).toBe('#1d4ed8')
    expect(logoBackground({ ...base, template: 'panel', logoPos: 'tl' })).toBe('#1d4ed8')
    expect(logoBackground({ ...base, template: 'panel', logoPos: 'tr' })).toBe('#f6f6f4')
  })
})
