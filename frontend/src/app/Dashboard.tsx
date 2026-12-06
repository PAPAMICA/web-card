import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconArrowRight, IconCard, IconChart, IconImage, IconInbox, IconPlus, IconQr, IconSignature, IconUsers } from '../components/icons'
import { Button, EmptyState, ErrorBox, Loading, Panel, Select, StatCard, cx } from '../components/ui'
import { api } from '../lib/api'
import { canManageOrg, useAuth } from '../lib/auth'
import { compareWindows, sparklineValues, sumDaily, trendPct } from '../lib/analyticsDash'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate, formatNumber } from '../lib/site'
import { userGreetingFirst } from '../lib/user'
import type { Analytics, Card, Contact } from '../lib/types'
import { CardTile } from './CardTile'
import { NewCardModal } from './CardsList'

const TOOL_IDS = ['share', 'signature', 'backgrounds', 'analytics'] as const
const TOOL_ICONS = { share: IconQr, signature: IconSignature, backgrounds: IconImage, analytics: IconChart } as const

function DashboardTrend({ pct }: { pct: number | null }) {
  const { t } = useTranslation()
  if (pct === null) return <span className="text-muted">{t('dashboard.trendNone')}</span>
  const up = pct >= 0
  const sign = up ? '+' : '−'
  return (
    <span className={cx(up ? 'stat-trend-up' : 'stat-trend-down')}>
      {t('dashboard.trend', { sign, pct: String(Math.abs(Math.round(pct))) })}
    </span>
  )
}

export default function Dashboard() {
  const { t, i18n } = useTranslation()
  const { me, org } = useAuth()
  const [newOpen, setNewOpen] = useState(false)
  const [toolCardId, setToolCardId] = useState('')
  useDocumentTitle(t('app.nav.dashboard') + ' · WebCard')
  const cards = useAsync(() => api.get<Card[]>('/cards'), [])
  const stats = useAsync(() => (org ? api.get<{ summary: Analytics }>(`/orgs/${org.id}/analytics?days=60`) : Promise.resolve(null)), [org?.id])
  const leads = useAsync(() => (org ? api.get<Contact[]>(`/orgs/${org.id}/contacts`) : Promise.resolve([] as Contact[])), [org?.id])

  const firstName = me ? userGreetingFirst(me.user) : ''
  const myCards = (cards.data ?? []).filter((c) => !org || c.organization_id === org.id)
  const toolCard = myCards.find((c) => c.id === toolCardId) ?? myCards[0]
  const daily = stats.data?.summary.daily
  const { current: cur30, previous: prev30 } = useMemo(() => compareWindows(daily ?? [], 30), [daily])
  const sViews = sumDaily(cur30, 'views')
  const sSaves = sumDaily(cur30, 'saves')
  const sLeads = sumDaily(cur30, 'leads')
  const n = (v: number) => formatNumber(v, i18n.language)

  return (
    <>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="page-title">{firstName ? t('dashboard.hello', { name: firstName }) : t('dashboard.welcome')}</h1>
          <p className="page-desc">{org ? t('dashboard.subtitle', { org: org.name }) : t('dashboard.noOrg')}</p>
        </div>
        {org && (
          <Button onClick={() => setNewOpen(true)}>
            <IconPlus size={16} />
            {t('cards.new')}
          </Button>
        )}
      </div>

      {org && (
        <div className="mb-8 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
          <StatCard label={t('dashboard.cards')} value={cards.data ? n(myCards.length) : '…'} icon={<IconCard size={18} />} hint={t('dashboard.cardsHint')} />
          <StatCard
            label={t('dashboard.views30')}
            value={stats.data ? n(sViews) : '…'}
            icon={<IconChart size={18} />}
            trend={<DashboardTrend pct={trendPct(sViews, sumDaily(prev30, 'views'))} />}
            sparkline={stats.data ? sparklineValues(cur30, 'views') : undefined}
          />
          <StatCard
            label={t('dashboard.saves30')}
            value={stats.data ? n(sSaves) : '…'}
            icon={<IconArrowRight size={18} />}
            trend={<DashboardTrend pct={trendPct(sSaves, sumDaily(prev30, 'saves'))} />}
            sparkline={stats.data ? sparklineValues(cur30, 'saves') : undefined}
          />
          <StatCard
            label={t('dashboard.leads30')}
            value={stats.data ? n(sLeads) : '…'}
            icon={<IconInbox size={18} />}
            trend={<DashboardTrend pct={trendPct(sLeads, sumDaily(prev30, 'leads'))} />}
            sparkline={stats.data ? sparklineValues(cur30, 'leads') : undefined}
          />
        </div>
      )}

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_minmax(18rem,22rem)]">
        <div className="grid content-start gap-6">
          <Panel
            title={t('dashboard.myCards')}
            actions={
              myCards.length > 0 && (
                <Link to="/app/cards" className="text-sm font-medium text-brand-700 hover:underline">
                  {t('dashboard.seeAll')}
                </Link>
              )
            }
          >
            <ErrorBox error={cards.error} onRetry={cards.reload} />
            {cards.loading ? (
              <Loading />
            ) : myCards.length === 0 ? (
              <EmptyState
                icon={<IconCard />}
                title={org ? t('cards.empty') : t('cards.noOrg')}
                description={org ? t('cards.emptyText') : t('cards.noOrgText')}
                action={
                  org && (
                    <Button onClick={() => setNewOpen(true)}>
                      <IconPlus size={16} />
                      {t('cards.new')}
                    </Button>
                  )
                }
              />
            ) : (
              <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
                {myCards.slice(0, 6).map((c) => (
                  <CardTile key={c.id} card={c} to={`/app/cards/${c.id}`} quickActions />
                ))}
              </div>
            )}
          </Panel>

          {toolCard && (
            <Panel title={t('dashboard.tools')} description={myCards.length > 1 ? t('dashboard.toolsHintPick') : t('dashboard.toolsHint')}>
              {myCards.length > 1 && (
                <div className="mb-4 max-w-md">
                  <Select
                    label={t('dashboard.toolsCard')}
                    value={toolCard.id}
                    onChange={(e) => setToolCardId(e.target.value)}
                    options={myCards.map((c) => ({
                      value: c.id,
                      label: c.label || [c.data.firstname, c.data.lastname].filter(Boolean).join(' ') || c.public_id,
                    }))}
                  />
                </div>
              )}
              <div className="grid gap-3 sm:grid-cols-2">
                {TOOL_IDS.map((id) => {
                  const Icon = TOOL_ICONS[id]
                  return (
                    <Link key={id} to={`/app/cards/${toolCard.id}/${id}`} className="tool-tile">
                      <span className="tool-tile-icon">
                        <Icon size={22} />
                      </span>
                      <span className="min-w-0">
                        <span className="block font-medium text-ink">{t('dashboard.toolsItems.' + id + '.title')}</span>
                        <span className="mt-0.5 block text-sm text-muted">{t('dashboard.toolsItems.' + id + '.desc')}</span>
                      </span>
                    </Link>
                  )
                })}
              </div>
            </Panel>
          )}
        </div>

        <div className="grid content-start gap-6">
          <Panel
            title={t('dashboard.recentLeads')}
            actions={
              (leads.data ?? []).length > 0 && (
                <Link to="/app/leads" className="text-sm font-medium text-brand-700 hover:underline">
                  {t('dashboard.seeAll')}
                </Link>
              )
            }
          >
            {leads.loading ? (
              <Loading />
            ) : (leads.data ?? []).length === 0 ? (
              <EmptyState
                icon={<IconInbox />}
                title={t('dashboard.noLeadsTitle')}
                description={t('dashboard.noLeadsText')}
                action={
                  toolCard ? (
                    <Link to={`/app/cards/${toolCard.id}/share`} className="btn btn-secondary btn-sm">
                      <IconQr size={16} />
                      {t('dashboard.noLeadsCta')}
                    </Link>
                  ) : org ? (
                    <Button size="sm" onClick={() => setNewOpen(true)}>
                      <IconPlus size={16} />
                      {t('cards.new')}
                    </Button>
                  ) : null
                }
              />
            ) : (
              <ul className="divide-y divide-line">
                {(leads.data ?? []).slice(0, 5).map((l) => (
                  <li key={l.id} className="py-2.5">
                    <p className="truncate text-sm font-medium">{l.data.name || l.data.email || '—'}</p>
                    <p className="truncate text-xs text-muted">
                      {[l.data.company, l.card_name, formatDate(l.created_at, i18n.language)].filter(Boolean).join(' · ')}
                    </p>
                  </li>
                ))}
              </ul>
            )}
          </Panel>
          {org && canManageOrg(org, me?.user) && (
            <Panel title={t('dashboard.team')} description={t('dashboard.teamHint', { count: org.member_count })}>
              {org.member_count <= 1 ? (
                <EmptyState
                  icon={<IconUsers size={28} />}
                  title={t('dashboard.teamEmptyTitle')}
                  description={t('dashboard.teamEmptyText')}
                  action={
                    <Link to="/app/organization" className="btn btn-primary btn-sm">
                      <IconUsers size={16} />
                      {t('dashboard.teamEmptyCta')}
                    </Link>
                  }
                />
              ) : (
                <Link to="/app/organization" className="btn btn-secondary btn-sm">
                  <IconUsers size={16} />
                  {t('dashboard.manageTeam')}
                </Link>
              )}
            </Panel>
          )}
        </div>
      </div>
      <NewCardModal open={newOpen} onClose={() => setNewOpen(false)} />
    </>
  )
}