import { parseHex } from '../../lib/color'
import { isDarkBackground, pickLogo } from '../../lib/logo'
import type { Card } from '../../lib/types'

function midColor(a: string, b: string): string {
  const pa = parseHex(a)
  const pb = parseHex(b)
  if (!pa || !pb) return a || b || '#1d4ed8'
  const hex = (i: number) => Math.round((pa[i] + pb[i]) / 2).toString(16).padStart(2, '0')
  return `#${hex(0)}${hex(1)}${hex(2)}`
}

/**
 * Logo shown on the cover: the dark-background variant on dark covers when available; otherwise
 * the regular logo, placed on a light plate when the cover is dark so it always stays legible.
 */
export function coverLogo(card: Pick<Card, 'assets' | 'color1' | 'color2'>): { src: string; plate: boolean } | null {
  const cover = card.assets.banner || card.assets.welcome
  const bg = cover ? '#0f172a' : midColor(card.color1, card.color2)
  const src = pickLogo(card.assets.logo || undefined, card.assets.logo_dark || undefined, bg)
  if (!src) return null
  const dark = isDarkBackground(bg)
  return { src, plate: dark && src !== card.assets.logo_dark }
}

export const STEP_IDS = ['photo', 'logo', 'link', 'signature', 'qr'] as const
export type StepId = (typeof STEP_IDS)[number]

/** Completion of each onboarding step; signature/QR have no server state, so they count once opened from here. */
export function stepsDone(card: Pick<Card, 'assets' | 'slug'>, visited: readonly string[]): Record<StepId, boolean> {
  return {
    photo: Boolean(card.assets.avatar),
    logo: Boolean(card.assets.logo || card.assets.logo_dark),
    link: Boolean(card.slug?.trim()),
    signature: visited.includes('signature'),
    qr: visited.includes('qr'),
  }
}
