import { useTranslation } from 'react-i18next'
import { Badge } from '../components/ui'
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