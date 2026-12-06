import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconArchive, IconBuilding, IconCard, IconInbox, IconMail, IconMessage, IconUsers } from '../components/icons'
import { ErrorBox, Loading, PageHeader, Panel, StatCard } from '../components/ui'
import { api } from '../lib/api'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatNumber } from '../lib/site'
import type { Analytics, GlobalStats } from '../lib/types'
import { AnalyticsView } from '../app/AnalyticsView'

export default function AdminHome() {
  const { t, i18n } = useTranslation()
  useDocumentTitle(t('admin.nav.overview') + ' · WebCard')
  const res = useAsync(() => api.get<{ stats: GlobalStats; analytics: Analytics }>('/admin/stats'), [])
  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  const s = res.data.stats
  const n = (v: number) => formatNumber(v, i18n.language)
  const todo = [
    { to: '/admin/requests', count: s.pending_access_requests, label: t('admin.home.pendingRequests'), icon: IconInbox },
    { to: '/admin/messages', count: s.new_messages, label: t('admin.home.newMessages'), icon: IconMessage },
    { to: '/admin/invitations', count: s.pending_invitations, label: t('admin.home.pendingInvitations'), icon: IconMail },
  ]
  return (
    <>
      <PageHeader title={t('admin.home.title')} description={t('admin.home.subtitle')} />
      <div className="mb-6 grid gap-3 sm:grid-cols-3">
        {todo.map((x) => (
          <Link key={x.to} to={x.to} className="tool-link justify-between">
            <span className="flex items-center gap-2">
              <x.icon size={18} />
              {x.label}
            </span>
            <span className={x.count > 0 ? 'badge badge-danger' : 'badge badge-neutral'}>{x.count}</span>
          </Link>
        ))}
      </div>
      <div className="mb-6 grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard label={t('admin.home.users')} value={n(s.users)} hint={t('admin.home.active30', { count: s.active_users_30d })} icon={<IconUsers size={18} />} />
        <StatCard label={t('admin.home.orgs')} value={n(s.organizations)} icon={<IconBuilding size={18} />} />
        <StatCard label={t('admin.home.cards')} value={n(s.cards)} hint={t('admin.home.live', { count: s.live_cards })} icon={<IconCard size={18} />} />
        <StatCard label={t('admin.home.legacy')} value={n(s.legacy_cards)} icon={<IconArchive size={18} />} />
      </div>
      <Panel title={t('admin.home.activity')} description={t('analytics.days', { count: 30 })}>
        <AnalyticsView summary={res.data.analytics} />
      </Panel>
    </>
  )
}
