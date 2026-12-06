import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconMail, IconMessage } from '../components/icons'
import { AButton, Badge, Button, EmptyState, ErrorBox, Loading, PageHeader, Segmented, useErrorMessage, useToast } from '../components/ui'
import { api, qs } from '../lib/api'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { ContactMessage } from '../lib/types'

export default function AdminMessages() {
  const { t, i18n } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  useDocumentTitle(t('admin.nav.messages') + ' · WebCard')
  const [status, setStatus] = useState<'new' | 'handled' | ''>('new')
  const res = useAsync(() => api.get<ContactMessage[]>(`/admin/messages${qs({ status })}`), [status])
  const list = res.data ?? []

  async function mark(m: ContactMessage, s: 'new' | 'handled') {
    try {
      await api.put(`/admin/messages/${m.id}`, { status: s })
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  return (
    <>
      <PageHeader title={t('admin.messages.title')} description={t('admin.messages.subtitle')} />
      <div className="mb-5">
        <Segmented
          value={status}
          onChange={setStatus}
          items={[
            { id: 'new' as const, label: t('admin.messages.status.new') },
            { id: 'handled' as const, label: t('admin.messages.status.handled') },
            { id: '' as const, label: t('admin.invitations.all') },
          ]}
        />
      </div>
      <ErrorBox error={res.error} onRetry={res.reload} />
      {res.loading && !res.data ? (
        <Loading />
      ) : list.length === 0 ? (
        <div className="panel">
          <EmptyState icon={<IconMessage />} title={t('admin.messages.empty')} />
        </div>
      ) : (
        <div className="grid gap-4">
          {list.map((m) => (
            <article key={m.id} className="panel">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                  <h2 className="font-semibold">{m.subject || t('admin.messages.noSubject')}</h2>
                  <p className="text-sm text-muted">
                    {m.name} · {m.email} · {m.locale.toUpperCase()}
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  <span className="text-xs text-muted">{formatDate(m.created_at, i18n.language, true)}</span>
                  <Badge tone={m.status === 'new' ? 'warning' : 'success'}>{t('admin.messages.status.' + m.status)}</Badge>
                </div>
              </div>
              <p className="mt-3 whitespace-pre-wrap rounded-lg bg-canvas p-3 text-sm">{m.message}</p>
              <div className="mt-4 flex flex-wrap gap-2">
                <AButton variant="secondary" size="sm" href={`mailto:${m.email}?subject=${encodeURIComponent('Re: ' + (m.subject || 'WebCard'))}`}>
                  <IconMail size={16} />
                  {t('admin.messages.reply')}
                </AButton>
                {m.status === 'new' ? (
                  <Button size="sm" onClick={() => void mark(m, 'handled')}>
                    <IconCheck size={16} />
                    {t('admin.messages.markHandled')}
                  </Button>
                ) : (
                  <Button size="sm" variant="ghost" onClick={() => void mark(m, 'new')}>
                    {t('admin.messages.markNew')}
                  </Button>
                )}
              </div>
            </article>
          ))}
        </div>
      )}
    </>
  )
}
