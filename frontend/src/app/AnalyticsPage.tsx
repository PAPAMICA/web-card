import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconChart } from '../components/icons'
import { EmptyState, ErrorBox, Loading, PageHeader, Panel } from '../components/ui'
import { api } from '../lib/api'
import { canManageCards, useAuth } from '../lib/auth'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import type { Analytics } from '../lib/types'
import { AnalyticsView, PeriodPicker, type Period } from './AnalyticsView'

export default function AnalyticsPage() {
  const { t } = useTranslation()
  const { org, me } = useAuth()
  useDocumentTitle(t('app.nav.analytics') + ' · WebCard')
  const [days, setDays] = useState<Period>('30')
  const res = useAsync(() => (org ? api.get<{ summary: Analytics }>(`/orgs/${org.id}/analytics?days=${days}`) : Promise.resolve(null)), [org?.id, days])
  return (
    <>
      <PageHeader title={t('analytics.title')} description={canManageCards(org, me?.user) ? t('analytics.subtitleOrg') : t('analytics.subtitleMine')} actions={org && <PeriodPicker value={days} onChange={setDays} />} />
      {!org ? (
        <div className="panel">
          <EmptyState icon={<IconChart />} title={t('cards.noOrg')} description={t('cards.noOrgText')} />
        </div>
      ) : (
        <>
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
        </>
      )}
    </>
  )
}
