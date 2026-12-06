import type { WalletStyle } from './types'

function hexDigits(s: string): string | null {
  let d = s.trim().replace(/^#/, '')
  if (d.length === 3) d = d[0] + d[0] + d[1] + d[1] + d[2] + d[2]
  if (d.length === 8) d = d.slice(0, 6)
  if (!/^[0-9a-fA-F]{6}$/.test(d)) return null
  return '#' + d.toLowerCase()
}

export function walletColorToHex(raw: string): string | null {
  const trimmed = raw.trim()
  if (!trimmed) return null
  const fromHex = hexDigits(trimmed)
  if (fromHex) return fromHex
  const m = /^rgb\(\s*(\d{1,3})\s*,\s*(\d{1,3})\s*,\s*(\d{1,3})\s*\)$/i.exec(trimmed)
  if (m) {
    return (
      '#' +
      [m[1], m[2], m[3]]
        .map((x) => Math.min(255, Number(x)).toString(16).padStart(2, '0'))
        .join('')
    )
  }
  const named: Record<string, string> = { white: '#ffffff', black: '#000000' }
  return named[trimmed.toLowerCase()] ?? null
}

export function normalizeWalletStyle(w: WalletStyle, color1: string, color2: string): WalletStyle {
  const defBg = walletColorToHex(color1) ?? '#0288d1'
  const defFg = '#ffffff'
  const defLbl = walletColorToHex(color2) ?? '#e0e0e0'
  return {
    theme: w.theme,
    background_color: walletColorToHex(w.background_color) ?? defBg,
    foreground_color: walletColorToHex(w.foreground_color) ?? defFg,
    label_color: walletColorToHex(w.label_color) ?? defLbl,
  }
}

export type WalletColorField = 'background_color' | 'foreground_color' | 'label_color'

export function walletFieldError(message: string): Partial<Record<WalletColorField, string>> {
  if (message.includes('(fond)')) return { background_color: message }
  if (message.includes('(texte)')) return { foreground_color: message }
  if (message.includes('(libellés)')) return { label_color: message }
  return {}
}