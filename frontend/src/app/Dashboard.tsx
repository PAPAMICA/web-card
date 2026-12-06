import { useMemo, useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconArrowRight, IconCard, IconChart, IconDownload, IconEye, IconImage, IconInbox, IconPlus, IconQr, IconSignature, IconUsers } from '../components/icons'
import { Button, ErrorBox, Spinner } from '../components/ui'
import { api } from '../lib/api'
import { canManageOrg, useAuth } from '../lib/auth'
import { compareWindows, sparklineValues, sumDaily, trendOf } from '../lib/analyticsDash'
import { displayName, str } from '../lib/card'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate, formatNumber } from '../lib/site'
import { dashboardGreetingName } from '../lib/user'
import type { Analytics, Card, Contact } from '../lib/types'
import { cardStatus } from './CardTile'
import { NewCardModal } from './CardsList'
import { CardPreview, NewCardTile } from './dashboard/CardPreview'
import { GettingStarted } from './dashboard/GettingStarted'
import { AreaSparkline, KpiTile, TrendBadge } from './dashboard/KpiTile'
import './dashboard/dashboard.css'

const TOOL_IDS = ['share', 'signature', 'backgrounds', 'analytics'] as const
const TOOL_ICONS = { share: IconQr, signature: IconSignature, backgrounds: IconImage, analytics: IconChart } as const
const MAX_PREVIEWS = 5

function DashPanel({ title, description, actions, children, className }: { title: ReactNode; description?: ReactNode; actions?: ReactNode; children: ReactNode; className?: string }) {
  return (
    <section className={className ? `dash-panel ${className}` : 'dash-panel'}>
      <header className="dash-panel-head">
        <div className="min-w-0">
          <h2 className="dash-panel-title">{title}</h2>
          {description && <p className="dash-panel-desc">{description}</p>}
        </div>
        {actions && <div className="dash-panel-actions">{actions}</div>}
      </header>
      {children}
    </section>
  )
}

function DashEmpty({ icon, title, text, action }: { icon: ReactNode; title: ReactNode; text: ReactNode; action?: ReactNode }) {
  return (
    <div className="dash-empty">
      <span className="dash-empty-icon">{icon}</span>
      <div className="min-w-0">
        <p className="dash-empty-title">{title}</p>
        <p className="dash-empty-text">{text}</p>
        {action && <div className="mt-3">{action}</div>}
      </div>
    </div>
  )
}

function leadInitials(l: Contact): string {
  const src = (l.data.name || l.data.email || '?').trim()
  const parts = src.split(/[\s@._-]+/).filter(Boolean)
  return ((parts[0]?.[0] ?? '?') + (parts[1]?.[0] ?? '')).toUpperCase()
}

function cardOptionLabel(c: Card): string {
  return c.label || displayName(c.data) || c.public_id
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

  const myCards = useMemo(() => (cards.data ?? []).filter((c) => !c.deleted_at && (!org || c.organization_id === org.id)), [cards.data, org])
  const ownCards = myCards.filter((c) => me && c.owner_user_id === me.user.id)
  const primary = ownCards[0] ?? myCards[0]
  const toolCard = myCards.find((c) => c.id === toolCardId) ?? primary
  const greetName = dashboardGreetingName(me?.user, { cardFirstNames: ownCards.map((c) => str(c.data.firstname)), orgName: org?.name })
  const liveCount = myCards.filter((c) => cardStatus(c) === 'live').length

  const daily = stats.data?.summary.daily
  const { current, previous } = useMemo(() => compareWindows(daily ?? [], 30), [daily])
  const n = (v: number) => formatNumber(v, i18n.language)
  const leadList = leads.data ?? []

  function metric(field: 'views' | 'saves' | 'leads', label: string, icon: ReactNode) {
    const cur = sumDaily(current, field)
    const ready = Boolean(stats.data)
    return (
      <KpiTile
        label={label}
        icon={icon}
        value={ready ? n(cur) : <span className="dash-skeleton" />}
        meta={ready ? <TrendBadge trend={trendOf(cur, sumDaily(previous, field))} current={cur} /> : null}
        chart={ready ? <AreaSparkline values={sparklineValues(current, field)} /> : null}
      />
    )
  }

  return (
    <div className="dash">
      <header className="dash-hero">
        <div className="min-w-0">
          <h1 className="page-title">{greetName ? t('dashboard.hello', { name: greetName }) : t('dashboard.helloNeutral')}</h1>
          <p className="page-desc">{org ? t('dashboard.subtitle', { org: org.name }) : t('dashboard.noOrg')}</p>
        </div>
        {org && (
          <div className="dash-hero-actions">
            <Link to="/app/analytics" className="btn btn-secondary btn-md">
              <IconChart size={16} />
              {t('dashboard.viewStats')}
            </Link>
            <Button onClick={() => setNewOpen(true)}>
              <IconPlus size={16} />
              {t('cards.new')}
            </Button>
          </div>
        )}
      </header>

      {org && (
        <section aria-labelledby="dash-activity" className="dash-section">
          <div className="dash-section-head">
            <h2 id="dash-activity" className="dash-section-title">
              {t('dashboard.activity')}
            </h2>
            <span className="dash-section-period">{t('dashboard.activityPeriod')}</span>
          </div>
          <div className="dash-kpis">
            <KpiTile
              label={t('dashboard.kpi.cards')}
              icon={<IconCard size={16} />}
              value={cards.data ? n(myCards.length) : <span className="dash-skeleton" />}
              meta={
                cards.data ? (
                  <span className="dash-kpi-note">
                    <span className="dash-dot dash-dot-live" aria-hidden="true" />
                    {t('dashboard.cardsLive', { count: liveCount })}
                    {myCards.length > liveCount && <> · {t('dashboard.cardsHidden', { count: myCards.length - liveCount })}</>}
                  </span>
                ) : null
              }
              chart={
                cards.data && myCards.length > 0 ? (
                  <div className="dash-kpi-bar" role="presentation">
                    {myCards.slice(0, 24).map((c) => (
                      <span key={c.id} className={cardStatus(c) === 'live' ? 'dash-kpi-bar-seg dash-kpi-bar-live' : 'dash-kpi-bar-seg'} />
                    ))}
                  </div>
                ) : null
              }
            />
            {metric('views', t('dashboard.kpi.views'), <IconEye size={16} />)}
            {metric('saves', t('dashboard.kpi.saves'), <IconDownload size={16} />)}
            {metric('leads', t('dashboard.kpi.leads'), <IconInbox size={16} />)}
          </div>
          <ErrorBox error={stats.error} onRetry={stats.reload} />
        </section>
      )}

      <div className="dash-layout">
        <div className="dash-main">
          <DashPanel
            title={
              <>
                {t('dashboard.myCards')}
                {myCards.length > 0 && <span className="dash-count">{myCards.length}</span>}
              </>
            }
            actions={
              myCards.length > 0 && (
                <Link to="/app/cards" className="dash-link">
                  {t('dashboard.seeAll')}
                  <IconArrowRight size={14} />
                </Link>
              )
            }
          >
            <ErrorBox error={cards.error} onRetry={cards.reload} />
            {cards.loading ? (
              <div className="dash-loading">
                <Spinner />
              </div>
            ) : myCards.length === 0 && !org ? (
              <DashEmpty icon={<IconCard size={20} />} title={t('cards.noOrg')} text={t('cards.noOrgText')} />
            ) : (
              <div className="dash-cards">
                {myCards.slice(0, MAX_PREVIEWS).map((c) => (
                  <CardPreview key={c.id} card={c} />
                ))}
                {org && <NewCardTile onClick={() => setNewOpen(true)} />}
              </div>
            )}
          </DashPanel>

          {toolCard && (
            <DashPanel
              title={t('dashboard.tools')}
              description={myCards.length > 1 ? t('dashboard.toolsHintPick') : t('dashboard.toolsHint')}
              actions={
                myCards.length > 1 && (
                  <select className="input select dash-select" aria-label={t('dashboard.toolsCard')} value={toolCard.id} onChange={(e) => setToolCardId(e.target.value)}>
                    {myCards.map((c) => (
                      <option key={c.id} value={c.id}>
                        {cardOptionLabel(c)}
                      </option>
                    ))}
                  </select>
                )
              }
            >
              <div className="dash-tools">
                {TOOL_IDS.map((id) => {
                  const Icon = TOOL_ICONS[id]
                  return (
                    <Link key={id} to={`/app/cards/${toolCard.id}/${id}`} className="dash-tool">
                      <span className="dash-tool-icon">
                        <Icon size={20} />
                      </span>
                      <span className="min-w-0 flex-1">
                        <span className="dash-tool-title">{t('dashboard.toolsItems.' + id + '.title')}</span>
                        <span className="dash-tool-desc">{t('dashboard.toolsItems.' + id + '.desc')}</span>
                      </span>
                      <IconArrowRight size={16} className="dash-tool-arrow" />
                    </Link>
                  )
                })}
              </div>
            </DashPanel>
          )}
        </div>

        <aside className="dash-side">
          {primary && <GettingStarted card={primary} />}

          {org && (
            <DashPanel
              title={t('dashboard.recentLeads')}
              actions={
                leadList.length > 0 && (
                  <Link to="/app/leads" className="dash-link">
                    {t('dashboard.seeAll')}
                    <IconArrowRight size={14} />
                  </Link>
                )
              }
            >
              <ErrorBox error={leads.error} onRetry={leads.reload} />
              {leads.loading ? (
                <div className="dash-loading">
                  <Spinner />
                </div>
              ) : leadList.length === 0 ? (
                <DashEmpty
                  icon={<IconInbox size={20} />}
                  title={t('dashboard.noLeadsTitle')}
                  text={t('dashboard.noLeadsText')}
                  action={
                    toolCard && (
                      <Link to={`/app/cards/${toolCard.id}/share`} className="btn btn-secondary btn-sm">
                        <IconQr size={14} />
                        {t('dashboard.noLeadsCta')}
                      </Link>
                    )
                  }
                />
              ) : (
                <ul className="dash-leads">
                  {leadList.slice(0, 5).map((l) => (
                    <li key={l.id}>
                      <Link to="/app/leads" className="dash-lead">
                        <span className="dash-lead-avatar" aria-hidden="true">
                          {leadInitials(l)}
                        </span>
                        <span className="min-w-0 flex-1">
                          <span className="dash-lead-name">{l.data.name || l.data.email || '—'}</span>
                          <span className="dash-lead-sub">{[l.data.company, l.card_name].filter(Boolean).join(' · ') || l.data.email || '—'}</span>
                        </span>
                        <time className="dash-lead-date" dateTime={l.created_at}>
                          {formatDate(l.created_at, i18n.language)}
                        </time>
                      </Link>
                    </li>
                  ))}
                </ul>
              )}
            </DashPanel>
          )}

          {org && canManageOrg(org, me?.user) && (
            <DashPanel title={t('dashboard.team')} description={t('dashboard.teamHint', { count: org.member_count })}>
              {org.member_count <= 1 ? (
                <DashEmpty
                  icon={<IconUsers size={20} />}
                  title={t('dashboard.teamEmptyTitle')}
                  text={t('dashboard.teamEmptyText')}
                  action={
                    <Link to="/app/organization" className="btn btn-primary btn-sm">
                      <IconUsers size={14} />
                      {t('dashboard.teamEmptyCta')}
                    </Link>
                  }
                />
              ) : (
                <Link to="/app/organization" className="btn btn-secondary btn-sm">
                  <IconUsers size={14} />
                  {t('dashboard.manageTeam')}
                </Link>
              )}
            </DashPanel>
          )}
        </aside>
      </div>
      <NewCardModal open={newOpen} onClose={() => setNewOpen(false)} />
    </div>
  )
}
