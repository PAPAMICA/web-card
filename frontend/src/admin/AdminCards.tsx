import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconSearch } from '../components/icons'
import { ErrorBox, Input, Loading, PageHeader, Select, Table } from '../components/ui'
import { api, qs } from '../lib/api'
import { displayName } from '../lib/card'
import { useAsync, useDebounced, useDocumentTitle } from '../lib/hooks'
import { formatDate, formatNumber } from '../lib/site'
import type { Card, Organization } from '../lib/types'
import { CardBadges } from '../app/CardTile'

export default function AdminCards() {
  const { t, i18n } = useTranslation()
  const nav = useNavigate()
  useDocumentTitle(t('admin.nav.cards') + ' · WebCard')
  const [q, setQ] = useState('')
  const [source, setSource] = useState('')
  const [status, setStatus] = useState('')
  const [org, setOrg] = useState('')
  const dq = useDebounced(q, 250)
  const orgs = useAsync(() => api.get<Organization[]>('/admin/orgs'), [])
  const res = useAsync(() => api.get<Card[]>(`/admin/cards${qs({ q: dq, source, status, org })}`), [dq, source, status, org])
  const list = res.data ?? []
  return (
    <>
      <PageHeader title={t('admin.cards.title')} description={t('admin.cards.subtitle', { count: list.length })} />
      <div className="mb-5 flex flex-wrap gap-3">
        <div className="relative w-full max-w-xs">
          <IconSearch size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
          <Input className="pl-9" placeholder={t('admin.cards.search')} aria-label={t('common.search')} value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <Select
          className="w-auto"
          aria-label={t('admin.cards.source')}
          value={source}
          onChange={(e) => setSource(e.target.value)}
          options={[
            { value: '', label: t('admin.cards.allSources') },
            { value: 'app', label: t('admin.cards.sources.app') },
            { value: 'legacy_import', label: t('admin.cards.sources.legacy_import') },
            { value: 'csv_import', label: t('admin.cards.sources.csv_import') },
          ]}
        />
        <Select
          className="w-auto"
          aria-label={t('admin.cards.status')}
          value={status}
          onChange={(e) => setStatus(e.target.value)}
          options={[
            { value: '', label: t('admin.cards.notDeleted') },
            { value: 'live', label: t('cards.status.live') },
            { value: 'disabled', label: t('cards.status.disabled') },
            { value: 'deleted', label: t('cards.status.deleted') },
          ]}
        />
        <Select className="w-auto" aria-label={t('settings.organization')} value={org} onChange={(e) => setOrg(e.target.value)} options={[{ value: '', label: t('admin.cards.allOrgs') }, ...(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))]} />
      </div>
      <ErrorBox error={res.error} onRetry={res.reload} />
      {res.loading && !res.data ? (
        <Loading />
      ) : (
        <Table>
          <thead>
            <tr>
              <th>{t('leads.card')}</th>
              <th className="hidden md:table-cell">{t('settings.organization')}</th>
              <th className="hidden lg:table-cell">{t('settings.owner')}</th>
              <th className="hidden lg:table-cell">{t('analytics.views')}</th>
              <th className="hidden xl:table-cell">{t('settings.updated')}</th>
              <th>{t('invitations.statusLabel')}</th>
            </tr>
          </thead>
          <tbody>
            {list.map((c) => (
              <tr key={c.id} className="cursor-pointer" onClick={() => nav(`/admin/cards/${c.id}`)}>
                <td>
                  <Link to={`/admin/cards/${c.id}`} className="font-medium hover:underline">
                    {c.label || displayName(c.data) || t('card.unnamed')}
                  </Link>
                  <p className="max-w-[16rem] truncate font-mono text-xs text-muted">{c.slug ? `/card/${c.slug}` : `/${c.public_id}`}</p>
                </td>
                <td className="hidden md:table-cell">{c.organization_name || '—'}</td>
                <td className="hidden lg:table-cell">{c.owner_email || '—'}</td>
                <td className="hidden lg:table-cell">{formatNumber(c.view_count, i18n.language)}</td>
                <td className="hidden whitespace-nowrap xl:table-cell">{formatDate(c.updated_at, i18n.language)}</td>
                <td>
                  <CardBadges card={c} />
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
    </>
  )
}
