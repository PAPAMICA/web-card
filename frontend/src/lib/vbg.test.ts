import { describe, expect, it } from 'vitest'
import { logoBackground, normalizeVbgTemplate, type VbgOptions } from './vbg'

const base: VbgOptions = {
  template: 'minimal',
  tone: 'light',
  color1: '#1d4ed8',
  color2: '#0ea5e9',
  accent: '#f59e0b',
  gradient: true,
  side: 'left',
  font: 'inter',
  showName: true,
  showJob: true,
  showCompany: true,
  showContact: false,
  qr: true,
  logoPos: 'tl',
  logoSize: 120,
}

describe('normalizeVbgTemplate', () => {
  it('maps legacy API style ids', () => {
    expect(normalizeVbgTemplate('dark')).toBe('mono')
    expect(normalizeVbgTemplate('light')).toBe('minimal')
    expect(normalizeVbgTemplate('brand')).toBe('block')
    expect(normalizeVbgTemplate('corporate')).toBe('corporate')
  })
})

describe('logoBackground', () => {
  it('follows the tone on plain templates', () => {
    expect(logoBackground(base)).toBe('#f8fafc')
    expect(logoBackground({ ...base, tone: 'dark' })).toBe('#0b1120')
  })
  it('uses the colour block when the logo sits on it', () => {
    expect(logoBackground({ ...base, template: 'block', logoPos: 'tl' })).toBe('#1d4ed8')
    expect(logoBackground({ ...base, template: 'block', logoPos: 'tr' })).toBe('#f8fafc')
    expect(logoBackground({ ...base, template: 'corporate', logoPos: 'bl' })).toBe('#1d4ed8')
    expect(logoBackground({ ...base, template: 'gradient' })).toBe('#1d4ed8')
  })
})
