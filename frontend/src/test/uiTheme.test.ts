import { describe, expect, it } from 'vitest'
import { effectiveUiTheme } from '../lib/uiTheme'

describe('effectiveUiTheme', () => {
  it('respects explicit light and dark', () => {
    expect(effectiveUiTheme('light', true)).toBe('light')
    expect(effectiveUiTheme('dark', false)).toBe('dark')
  })

  it('follows system preference in auto mode', () => {
    expect(effectiveUiTheme('system', true)).toBe('dark')
    expect(effectiveUiTheme('system', false)).toBe('light')
  })
})