import { parseHex } from './color'
import { isDarkBackground, pickLogo } from './logo'
import type { Card } from './types'

function midColor(a: string, b: string): string {
  const pa = parseHex(a)
  const pb = parseHex(b)
  if (!pa || !pb) return a || b || '#1d4ed8'
  const hex = (i: number) => Math.round((pa[i] + pb[i]) / 2).toString(16).padStart(2, '0')
  return `#${hex(0)}${hex(1)}${hex(2)}`
}

/** Logo on the cover preview: dark variant on dark covers when available; light plate when needed. */
export function coverLogo(card: Pick<Card, 'assets' | 'color1' | 'color2'>): { src: string; plate: boolean } | null {
  const cover = card.assets.banner || card.assets.welcome
  const bg = cover ? '#0f172a' : midColor(card.color1, card.color2)
  const src = pickLogo(card.assets.logo || undefined, card.assets.logo_dark || undefined, bg)
  if (!src) return null
  const dark = isDarkBackground(bg)
  return { src, plate: dark && src !== card.assets.logo_dark }
}