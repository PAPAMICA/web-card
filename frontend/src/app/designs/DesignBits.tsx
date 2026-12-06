import { useTranslation } from 'react-i18next'
import { cx } from '../../components/ui'
import { displayName, initials } from '../../lib/card'
import { useCssVars } from '../../lib/hooks'
import type { Card } from '../../lib/types'

export type Look = { theme: string; color1: string; color2: string; accent_color?: string; font_family: string; logo?: string; banner?: string }

/** Small visual of a card with a given look, used for before/after previews. */
export function MiniCard({ card, look, className }: { card: Card; look: Look; className?: string }) {
  const { t } = useTranslation()
  const ref = useCssVars<HTMLDivElement>({ '--c1': look.color1, '--c2': look.color2, '--accent': look.accent_color || look.color1 })
  const banner = look.banner ?? card.assets.banner
  const logo = look.logo ?? card.assets.logo
  return (
    <div ref={ref} className={cx('mini-card', 'mini-' + look.theme, 'font-' + look.font_family, className)}>
      <div className="mini-banner">{banner && <img src={banner} alt="" />}</div>
      <div className="mini-body">
        <div className="mini-avatar">{card.assets.avatar ? <img src={card.assets.avatar} alt="" /> : initials(card.data)}</div>
        <p className="mini-name">{displayName(card.data) || card.label || t('card.unnamed')}</p>
        <span className="mini-accent" />
        {logo && <img className="mini-logo" src={logo} alt="" />}
      </div>
    </div>
  )
}

export function lookOf(c: Card): Look {
  return { theme: c.theme, color1: c.color1, color2: c.color2, accent_color: c.accent_color, font_family: c.font_family }
}

export function DesignSwatch({ c1, c2, accent }: { c1: string; c2: string; accent?: string }) {
  const ref = useCssVars<HTMLSpanElement>({ '--c1': c1, '--c2': c2, '--accent': accent || c1 })
  return <span ref={ref} className="design-swatch" aria-hidden="true" />
}
