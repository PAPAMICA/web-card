import { describe, expect, it } from 'vitest'
import type { Card } from '../../lib/types'
import { SIG_LAYOUTS, encodeCfg, migrateSig, move, sigConfig, sigDefaults } from './signatureOptions'

const card = {
  id: 'c1',
  color1: '#1d4ed8',
  color2: '#0f172a',
  accent_color: '',
  data: {
    firstname: 'Ada',
    phones: [
      { type: 'mobile', value: '+33 6 00 00 00 00' },
      { type: 'work', value: '+33 4 50 00 00 00' },
    ],
    emails: [{ type: 'work', value: 'ada@example.com' }],
    website: 'https://example.com',
    code: { channels: [{ name: 'LinkedIn', link: 'https://linkedin.com/in/ada', label: '', input_prefix_label: '' }] },
  },
} as unknown as Card

const labels = { phone: (k: string) => k.toUpperCase(), card: 'Ma carte' }

describe('migrateSig', () => {
  it('maps retired layouts to the closest design', () => {
    expect(SIG_LAYOUTS).toHaveLength(6)
    expect(migrateSig(card, { layout: 'block' }).layout).toBe('executive')
    expect(migrateSig(card, { layout: 'photo-right' })).toMatchObject({ layout: 'corporate', photo_pos: 'right', logo_pos: 'right' })
    expect(migrateSig(card, { layout: 'minimal' })).toMatchObject({ layout: 'compact', photo_pos: 'none' })
    expect(migrateSig(card, { layout: 'stacked' })).toMatchObject({ layout: 'centered', photo_pos: 'top' })
  })
  it('converts the previous options', () => {
    const o = migrateSig(card, { color: '#ff0000', social_style: 'text', show: { photo: false, email: false, mobile: false, phone: true, qr: true } })
    expect(o.accent).toBe('#ff0000')
    expect(o.icon_style).toBe('none')
    expect(o.photo_pos).toBe('none')
    expect(o.show.emails).toBe(false)
    expect(o.show.qr).toBe(true)
    expect(o.phones?.map((p) => p.kind)).toEqual(['office'])
  })
  it('ignores values of the wrong type', () => {
    expect(migrateSig(card, { photo_size: 'big', phones: 'x' })).toMatchObject({ photo_size: 88, phones: null })
  })
})

describe('sigConfig', () => {
  it('sends card phones with translated labels and leaves synced lists to the server', () => {
    const cfg = sigConfig(sigDefaults(card), card, labels)
    expect(cfg.phones).toEqual([
      { kind: 'mobile', label: 'MOBILE', value: '+33 6 00 00 00 00' },
      { kind: 'office', label: 'OFFICE', value: '+33 4 50 00 00 00' },
    ])
    expect(cfg.emails).toBeUndefined()
    expect(cfg.disclaimer).toBeUndefined()
    expect(cfg.card_label).toBe('Ma carte')
  })
  it('keeps custom lists, order and selection', () => {
    const o = { ...sigDefaults(card), socials: [{ name: 'A', url: 'https://a.example', on: false }, { name: 'B', url: 'https://b.example', on: true }], emails: [], disclaimer: 'Confidentiel' }
    const cfg = sigConfig(o, card, labels)
    expect(cfg.socials).toEqual([{ name: 'B', url: 'https://b.example' }])
    expect(cfg.emails).toEqual([])
    expect(cfg.disclaimer).toBe('Confidentiel')
  })
})

describe('helpers', () => {
  it('encodes UTF-8 JSON as base64url', () => {
    const s = encodeCfg({ a: 'é+/?' })
    expect(s).not.toMatch(/[+/=]/)
    const bin = atob(s.replace(/-/g, '+').replace(/_/g, '/'))
    expect(JSON.parse(new TextDecoder().decode(Uint8Array.from(bin, (c) => c.charCodeAt(0))))).toEqual({ a: 'é+/?' })
  })
  it('moves list items', () => {
    expect(move([1, 2, 3], 0, 1)).toEqual([2, 1, 3])
    expect(move([1, 2, 3], 0, -1)).toEqual([1, 2, 3])
  })
})
