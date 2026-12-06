import type { Card, PublicCard } from '../lib/types'
import { ClassicCard } from './ClassicCard'
import { ModernCard, type CardMode } from './ModernCard'

export function CardView({ card, mode = 'public' }: { card: PublicCard; mode?: CardMode }) {
  if (card.theme === 'legacy') return <ClassicCard card={card} mode={mode} />
  return <ModernCard card={card} mode={mode} />
}

/** Builds the public representation of a card being edited, for the live preview. */
export function previewOf(c: Card, consentText: string, wallet: { apple: boolean; google: boolean }): PublicCard {
  return {
    public_id: c.public_id,
    slug: c.slug,
    url: c.url,
    theme: c.theme,
    color_mode: c.color_mode,
    color1: c.color1,
    color2: c.color2,
    accent_color: c.accent_color,
    font_family: c.font_family,
    profile: c.profile,
    video_url: c.video_url,
    data: c.data,
    assets: c.assets,
    wallet: c.data.show_wallet === false ? {} : wallet,
    lead_form: c.data.leads_enabled ? { consent_text: consentText, consent_version: '' } : undefined,
    brand: c.brand?.legal_footer ? { legal_footer: c.brand.legal_footer, company: c.brand.company } : undefined,
    links: { vcard: `/${c.public_id}/vcard.vcf`, qr: `/${c.public_id}/qr.png?v=${Date.parse(c.updated_at) / 1000 || 0}` },
  }
}
