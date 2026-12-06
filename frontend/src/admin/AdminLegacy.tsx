import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconExternal, IconX } from '../components/icons'
import { Alert, Badge, ErrorBox, Loading, PageHeader, Panel, Table } from '../components/ui'
import { api } from '../lib/api'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import type { LegacyStatus } from '../lib/types'

function Ok({ v }: { v: boolean }) {
  return v ? <IconCheck size={16} className="text-emerald-600" /> : <IconX size={16} className="text-red-600" />
}

export default function AdminLegacy() {
  const { t } = useTranslation()
  useDocumentTitle(t('admin.nav.legacy') + ' · WebCard')
  const res = useAsync(() => api.get<{ cards: LegacyStatus[]; static_files: Record<string, boolean> }>('/admin/legacy'), [])
  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  const { cards, static_files } = res.data
  const problems = cards.filter((c) => !c.live || (c.has_original_vcard && !c.original_readable) || !c.avatar_ok).length
  return (
    <>
      <PageHeader title={t('admin.legacy.title')} description={t('admin.legacy.subtitle')} />
      {problems > 0 ? <Alert tone="warning">{t('admin.legacy.problems', { count: problems })}</Alert> : cards.length > 0 && <Alert tone="success">{t('admin.legacy.allGood', { count: cards.length })}</Alert>}
      <Panel className="mt-4" title={t('admin.legacy.cards')}>
        {cards.length === 0 ? (
          <p className="text-sm text-muted">{t('admin.legacy.none')}</p>
        ) : (
          <Table>
            <thead>
              <tr>
                <th>{t('leads.card')}</th>
                <th>{t('admin.legacy.live')}</th>
                <th>{t('admin.legacy.vcard')}</th>
                <th className="hidden md:table-cell">{t('admin.legacy.images')}</th>
                <th className="hidden lg:table-cell">{t('admin.legacy.content')}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {cards.map((c) => (
                <tr key={c.id}>
                  <td>
                    <Link to={`/admin/cards/${c.id}`} className="font-medium hover:underline">
                      {c.name || '—'}
                    </Link>
                    <p className="font-mono text-[11px] text-muted">{c.public_id}</p>
                    <p className="text-xs text-muted">{c.organization}</p>
                  </td>
                  <td>
                    <Ok v={c.live} />
                  </td>
                  <td>
                    {c.has_original_vcard ? (
                      <div className="flex flex-col items-start gap-1">
                        {c.original_readable ? <Badge tone={c.vcard_pristine ? 'success' : 'info'}>{c.vcard_pristine ? t('settings.pristine') : t('settings.regenerated')}</Badge> : <Badge tone="danger">{t('admin.legacy.unreadable')}</Badge>}
                      </div>
                    ) : (
                      <Badge>{t('admin.legacy.generated')}</Badge>
                    )}
                  </td>
                  <td className="hidden md:table-cell">
                    <span className="inline-flex items-center gap-2 text-xs">
                      <Ok v={c.avatar_ok} /> {t('editor.images.avatar')}
                      <Ok v={c.welcome_ok} /> {t('editor.images.welcome')}
                    </span>
                  </td>
                  <td className="hidden text-xs lg:table-cell">{t('admin.legacy.counts', { phones: c.phones, emails: c.emails, addresses: c.addresses })}{c.has_note && ' · NOTE'}</td>
                  <td className="text-right">
                    <a className="icon-btn" href={c.url} target="_blank" rel="noopener noreferrer" aria-label={t('workspace.viewPublic')}>
                      <IconExternal size={16} />
                    </a>
                  </td>
                </tr>
              ))}
            </tbody>
          </Table>
        )}
      </Panel>
      <Panel className="mt-4" title={t('admin.legacy.static')} description={t('admin.legacy.staticHint')}>
        <ul className="grid gap-2">
          {Object.entries(static_files).map(([f, ok]) => (
            <li key={f} className="flex items-center gap-2 text-sm">
              <Ok v={ok} />
              <a className="font-mono hover:underline" href={`/${f}`} target="_blank" rel="noopener noreferrer">
                /{f}
              </a>
              {!ok && <span className="text-xs text-red-700">{t('admin.legacy.missing')}</span>}
            </li>
          ))}
        </ul>
      </Panel>
    </>
  )
}
