import { describe, expect, it } from 'vitest'
import { pickLogo } from './logo'

describe('pickLogo', () => {
  it('uses the dark logo on dark backgrounds only', () => {
    expect(pickLogo('l', 'd', '#ffffff')).toBe('l')
    expect(pickLogo('l', 'd', '#0f172a')).toBe('d')
    expect(pickLogo('l', 'd', '#1d4ed8')).toBe('d')
    expect(pickLogo('l', 'd', '#fde047')).toBe('l')
  })
  it('falls back to the regular logo', () => {
    expect(pickLogo('l', undefined, '#000000')).toBe('l')
    expect(pickLogo(undefined, 'd', '#ffffff')).toBe('d')
    expect(pickLogo(undefined, undefined, '#ffffff')).toBeUndefined()
  })
})
