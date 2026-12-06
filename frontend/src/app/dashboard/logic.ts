export { coverLogo } from '../../lib/coverLogo'
import type { Card } from '../../lib/types'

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
