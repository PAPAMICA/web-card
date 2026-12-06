import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { Badge } from '../components/ui'
import { displayName, initials, str } from '../lib/card'
import { useCssVars } from '../lib/hooks'
import type { Card } from '../lib/types'

export function cardStatus(c: Card): 'live' | 'disabled' | 'deleted' {
  if (c.deleted_at) return 'deleted'
  if (c.disabled_at) return 'disabled'
  return 'live'
}

export function CardBadges({ card }: { card: Card }) {
  const { t } = useTranslation()
  const st = cardStatus(card)
  return (
    <div className="flex flex-wrap gap-1">
      <Badge tone={st === 'live' ? 'success' : st === 'disabled' ? 'warning' : 'danger'}>{t('cards.status.' + st)}</Badge>
      {card.source === 'legacy_import' && <Badge tone="info">{t('cards.legacy')}</Badge>}
      {card.source === 'csv_import' && <Badge>{t('cards.csv')}</Badge>}
      {card.profile === 'personal' && <Badge>{t('cards.personal')}</Badge>}
      {card.design_name && <Badge tone="brand">{t('designs.badge', { name: card.design_name })}</Badge>}
    </div>
  )
}

export function CardTile({ card, to }: { card: Card; to: string }) {
  const { t } = useTranslation()
  const ref = useCssVars<HTMLAnchorElement>({ '--c1': card.color1, '--c2': card.color2 })
  const name = displayName(card.data) || t('card.unnamed')
  return (
    <Link ref={ref} to={to} className="card-tile">
      <div className="tile-banner" />
      <div className="px-4 pb-4">
        <div className="tile-avatar">{card.assets.avatar ? <img src={card.assets.avatar} alt="" /> : initials(card.data)}</div>
        <p className="mt-2 truncate font-semibold">{card.label || name}</p>
        <p className="truncate text-sm text-muted">{[str(card.data.job), str(card.data.company)].filter(Boolean).join(' · ') || '—'}</p>
        <div className="mt-3 flex items-center justify-between gap-2">
          <CardBadges card={card} />
          <span className="text-xs text-muted">{t('cards.views', { count: card.view_count })}</span>
        </div>
      </div>
    </Link>
  )
}
