import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { ErrorBox, Loading, Panel } from '../../components/ui'
import { api } from '../../lib/api'
import { useAsync } from '../../lib/hooks'
import { formatNumber } from '../../lib/site'
import type { Analytics, Card } from '../../lib/types'
import { AnalyticsView, PeriodPicker, type Period } from '../AnalyticsView'

export function CardAnalyticsTab({ card }: { card: Card }) {
  const { t, i18n } = useTranslation()
  const [days, setDays] = useState<Period>('30')
  const res = useAsync(() => api.get<{ summary: Analytics; totals: { views: number; downloads: number } }>(`/cards/${card.id}/analytics?days=${days}`), [card.id, days])
  return (
    <div className="grid gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <PeriodPicker value={days} onChange={setDays} />
        {res.data && (
          <p className="text-sm text-muted">
            {t('analytics.allTime', { views: formatNumber(res.data.totals.views, i18n.language), downloads: formatNumber(res.data.totals.downloads, i18n.language) })}
          </p>
        )}
      </div>
      <ErrorBox error={res.error} onRetry={res.reload} />
      {res.loading && !res.data ? (
        <Loading />
      ) : (
        res.data && (
          <AnalyticsView
            summary={res.data.summary}
            extra={
              <Panel title={t('analytics.privacy')}>
                <p className="text-sm text-muted">{t('analytics.privacyText')}</p>
              </Panel>
            }
          />
        )
      )}
    </div>
  )
}
