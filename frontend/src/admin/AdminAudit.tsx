import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconSearch } from '../components/icons'
import { Button, Input, Loading, PageHeader, Table, useErrorMessage } from '../components/ui'
import { api, qs } from '../lib/api'
import { useDebounced, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { AuditEntry } from '../lib/types'

export default function AdminAudit() {
  const { t, i18n } = useTranslation()
  const errMsg = useErrorMessage()
  useDocumentTitle(t('admin.nav.audit') + ' · WebCard')
  const [q, setQ] = useState('')
  const dq = useDebounced(q, 300)
  const [rows, setRows] = useState<AuditEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<unknown>(null)
  const [more, setMore] = useState(false)

  async function load(before?: number) {
    setLoading(true)
    setError(null)
    try {
      const list = await api.get<AuditEntry[]>(`/admin/audit${qs({ q: dq, before })}`)
      setRows((r) => (before ? [...r, ...list] : list))
      setMore(list.length >= 100)
    } catch (e) {
      setError(e)
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [dq])

  return (
    <>
      <PageHeader title={t('admin.audit.title')} description={t('admin.audit.subtitle')} />
      <div className="relative mb-5 w-full max-w-sm">
        <IconSearch size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
        <Input className="pl-9" placeholder={t('admin.audit.search')} aria-label={t('common.search')} value={q} onChange={(e) => setQ(e.target.value)} />
      </div>
      {error ? <p className="mb-4 text-sm text-red-700">{errMsg(error)}</p> : null}
      {loading && rows.length === 0 ? (
        <Loading />
      ) : (
        <>
          <Table>
            <thead>
              <tr>
                <th>{t('leads.date')}</th>
                <th>{t('admin.audit.actor')}</th>
                <th>{t('admin.audit.action')}</th>
                <th className="hidden lg:table-cell">{t('admin.audit.target')}</th>
                <th className="hidden xl:table-cell">IP</th>
              </tr>
            </thead>
            <tbody>
              {rows.map((a) => (
                <tr key={a.id}>
                  <td className="whitespace-nowrap text-xs">{formatDate(a.created_at, i18n.language, true)}</td>
                  <td className="max-w-[14rem] truncate">{a.actor_email || t('admin.audit.system')}</td>
                  <td>
                    <code className="font-mono text-xs">{a.action}</code>
                    {a.meta && Object.keys(a.meta).length > 0 && (
                      <p className="max-w-md truncate font-mono text-[11px] text-muted" title={JSON.stringify(a.meta)}>
                        {JSON.stringify(a.meta)}
                      </p>
                    )}
                  </td>
                  <td className="hidden font-mono text-xs lg:table-cell">
                    {a.target_type}
                    {a.target_id && <span className="text-muted"> · {a.target_id.slice(0, 13)}</span>}
                  </td>
                  <td className="hidden font-mono text-xs xl:table-cell">{a.ip || '—'}</td>
                </tr>
              ))}
            </tbody>
          </Table>
          {more && (
            <div className="mt-4 flex justify-center">
              <Button variant="secondary" loading={loading} onClick={() => void load(rows[rows.length - 1]?.id)}>
                {t('admin.audit.more')}
              </Button>
            </div>
          )}
        </>
      )}
    </>
  )
}
