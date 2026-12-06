import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconExternal, IconMail, IconSearch, IconUsers } from '../components/icons'
import { EmptyState, ErrorBox, Input, Loading, PageHeader } from '../components/ui'
import { api, qs } from '../lib/api'
import { useAuth } from '../lib/auth'
import { useAsync, useDebounced, useDocumentTitle } from '../lib/hooks'

type Entry = { public_id: string; name: string; job: string; company: string; email: string; url: string; avatar: string }

export default function Directory() {
  const { t } = useTranslation()
  const { org } = useAuth()
  useDocumentTitle(t('app.nav.directory') + ' · WebCard')
  const [q, setQ] = useState('')
  const dq = useDebounced(q, 250)
  const res = useAsync(() => (org ? api.get<Entry[]>(`/orgs/${org.id}/directory${qs({ q: dq })}`) : Promise.resolve([] as Entry[])), [org?.id, dq])
  const list = res.data ?? []
  return (
    <>
      <PageHeader title={t('directory.title')} description={org ? t('directory.subtitle', { org: org.name }) : undefined} />
      <div className="relative mb-5 w-full max-w-md">
        <IconSearch size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
        <Input className="pl-9" placeholder={t('directory.search')} aria-label={t('directory.search')} value={q} onChange={(e) => setQ(e.target.value)} />
      </div>
      <ErrorBox error={res.error} onRetry={res.reload} />
      {res.loading && !res.data ? (
        <Loading />
      ) : list.length === 0 ? (
        <div className="panel">
          <EmptyState icon={<IconUsers />} title={t('directory.empty')} description={t('directory.emptyText')} />
        </div>
      ) : (
        <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
          {list.map((p) => (
            <div key={p.public_id} className="panel flex items-center gap-3 p-4">
              <div className="grid size-12 shrink-0 place-items-center overflow-hidden rounded-full bg-brand-100 font-semibold text-brand-700">
                {p.avatar ? <img src={p.avatar} alt="" className="size-full object-cover" /> : (p.name || '?').charAt(0).toUpperCase()}
              </div>
              <div className="min-w-0 flex-1">
                <p className="truncate font-medium">{p.name || '—'}</p>
                <p className="truncate text-sm text-muted">{[p.job, p.company].filter(Boolean).join(' · ')}</p>
              </div>
              <div className="flex shrink-0 gap-1">
                {p.email && (
                  <a className="icon-btn" href={`mailto:${p.email}`} aria-label={t('card.email')}>
                    <IconMail size={18} />
                  </a>
                )}
                <a className="icon-btn" href={p.url} target="_blank" rel="noopener noreferrer" aria-label={t('workspace.viewPublic')}>
                  <IconExternal size={18} />
                </a>
              </div>
            </div>
          ))}
        </div>
      )}
    </>
  )
}
