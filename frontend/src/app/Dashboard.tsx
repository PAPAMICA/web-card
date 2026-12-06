import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconArrowRight, IconCard, IconChart, IconImage, IconInbox, IconPlus, IconQr, IconSignature, IconUsers } from '../components/icons'
import { Button, EmptyState, ErrorBox, Loading, Panel, StatCard } from '../components/ui'
import { api } from '../lib/api'
import { canManageOrg, useAuth } from '../lib/auth'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate, formatNumber } from '../lib/site'
import type { Analytics, Card, Contact } from '../lib/types'
import { CardTile } from './CardTile'
import { NewCardModal } from './CardsList'

export default function Dashboard() {
  const { t, i18n } = useTranslation()
  const { me, org } = useAuth()
  const [newOpen, setNewOpen] = useState(false)
  useDocumentTitle(t('app.nav.dashboard') + ' · WebCard')
  const cards = useAsync(() => api.get<Card[]>('/cards'), [])
  const stats = useAsync(() => (org ? api.get<{ summary: Analytics }>(`/orgs/${org.id}/analytics?days=30`) : Promise.resolve(null)), [org?.id])
  const leads = useAsync(() => (org ? api.get<Contact[]>(`/orgs/${org.id}/contacts`) : Promise.resolve([] as Contact[])), [org?.id])

  const first = me?.user.display_name?.split(' ')[0]
  const myCards = (cards.data ?? []).filter((c) => !org || c.organization_id === org.id)
  const firstCard = myCards[0]
  const s = stats.data?.summary
  const n = (v: number) => formatNumber(v, i18n.language)

  return (
    <>
      <div className="mb-8 flex flex-wrap items-end justify-between gap-4">
        <div>
          <h1 className="page-title">{first ? t('dashboard.hello', { name: first }) : t('dashboard.welcome')}</h1>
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
          <StatCard label={t('dashboard.cards')} value={cards.data ? n(myCards.length) : '…'} icon={<IconCard size={18} />} />
          <StatCard label={t('dashboard.views30')} value={s ? n(s.views) : '…'} icon={<IconChart size={18} />} />
          <StatCard label={t('dashboard.saves30')} value={s ? n(s.vcard_saves + s.wallet_saves) : '…'} icon={<IconArrowRight size={18} />} />
          <StatCard label={t('dashboard.leads30')} value={s ? n(s.leads) : '…'} icon={<IconInbox size={18} />} />
        </div>
      )}

      <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_360px]">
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
              <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
                {myCards.slice(0, 6).map((c) => (
                  <CardTile key={c.id} card={c} to={`/app/cards/${c.id}`} />
                ))}
              </div>
            )}
          </Panel>

          {firstCard && (
            <Panel title={t('dashboard.tools')} description={t('dashboard.toolsHint')}>
              <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
                {[
                  { to: `/app/cards/${firstCard.id}/share`, icon: IconQr, label: t('workspace.tabs.share') },
                  { to: `/app/cards/${firstCard.id}/signature`, icon: IconSignature, label: t('workspace.tabs.signature') },
                  { to: `/app/cards/${firstCard.id}/backgrounds`, icon: IconImage, label: t('workspace.tabs.backgrounds') },
                  { to: `/app/cards/${firstCard.id}/analytics`, icon: IconChart, label: t('workspace.tabs.analytics') },
                ].map((x) => (
                  <Link key={x.to} to={x.to} className="tool-link">
                    <x.icon size={20} />
                    <span>{x.label}</span>
                  </Link>
                ))}
              </div>
            </Panel>
          )}
        </div>

        <div className="grid content-start gap-6">
          <Panel
            title={t('dashboard.recentLeads')}
            actions={
              <Link to="/app/leads" className="text-sm font-medium text-brand-700 hover:underline">
                {t('dashboard.seeAll')}
              </Link>
            }
          >
            {leads.loading ? (
              <Loading />
            ) : (leads.data ?? []).length === 0 ? (
              <p className="text-sm text-muted">{t('dashboard.noLeads')}</p>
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
              <Link to="/app/organization" className="btn btn-secondary btn-sm">
                <IconUsers size={16} />
                {t('dashboard.manageTeam')}
              </Link>
            </Panel>
          )}
        </div>
      </div>
      <NewCardModal open={newOpen} onClose={() => setNewOpen(false)} />
    </>
  )
}
