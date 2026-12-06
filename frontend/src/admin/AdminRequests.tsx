import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconInbox, IconX } from '../components/icons'
import { Badge, Button, EmptyState, ErrorBox, Input, Loading, Modal, PageHeader, Segmented, Select, Textarea, Toggle, useErrorMessage, useToast } from '../components/ui'
import { api, qs } from '../lib/api'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { AccessRequest, Organization, Role } from '../lib/types'

export default function AdminRequests() {
  const { t, i18n } = useTranslation()
  useDocumentTitle(t('admin.nav.requests') + ' · WebCard')
  const [status, setStatus] = useState<'pending' | 'approved' | 'rejected' | ''>('pending')
  const [approve, setApprove] = useState<AccessRequest | null>(null)
  const [reject, setReject] = useState<AccessRequest | null>(null)
  const res = useAsync(() => api.get<AccessRequest[]>(`/admin/access-requests${qs({ status })}`), [status])
  const list = res.data ?? []
  return (
    <>
      <PageHeader title={t('admin.requests.title')} description={t('admin.requests.subtitle')} />
      <div className="mb-5">
        <Segmented
          value={status}
          onChange={setStatus}
          items={[
            { id: 'pending' as const, label: t('admin.requests.status.pending') },
            { id: 'approved' as const, label: t('admin.requests.status.approved') },
            { id: 'rejected' as const, label: t('admin.requests.status.rejected') },
            { id: '' as const, label: t('admin.invitations.all') },
          ]}
        />
      </div>
      <ErrorBox error={res.error} onRetry={res.reload} />
      {res.loading && !res.data ? (
        <Loading />
      ) : list.length === 0 ? (
        <div className="panel">
          <EmptyState icon={<IconInbox />} title={t('admin.requests.empty')} />
        </div>
      ) : (
        <div className="grid gap-4">
          {list.map((r) => (
            <article key={r.id} className="panel">
              <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="min-w-0">
                  <h2 className="font-semibold">
                    {r.name} · <span className="text-brand-700">{r.company}</span>
                  </h2>
                  <p className="text-sm text-muted">
                    <a href={`mailto:${r.email}`} className="underline">
                      {r.email}
                    </a>
                    {r.phone && <> · {r.phone}</>}
                    {r.team_size && <> · {t('admin.requests.teamSize', { size: r.team_size })}</>} · {r.locale.toUpperCase()}
                  </p>
                </div>
                <div className="flex items-center gap-2">
                  <span className="text-xs text-muted">{formatDate(r.created_at, i18n.language, true)}</span>
                  <Badge tone={r.status === 'pending' ? 'warning' : r.status === 'approved' ? 'success' : 'neutral'}>{t('admin.requests.status.' + r.status)}</Badge>
                </div>
              </div>
              {r.message && <p className="mt-3 whitespace-pre-wrap rounded-lg bg-canvas p-3 text-sm">{r.message}</p>}
              {r.status !== 'pending' && (
                <p className="mt-3 text-xs text-muted">
                  {t('admin.requests.handled', { by: r.handled_by || '—', date: formatDate(r.handled_at, i18n.language, true) })}
                  {r.admin_note && <> — « {r.admin_note} »</>}
                  {r.organization_id && (
                    <>
                      {' '}
                      ·{' '}
                      <Link className="underline" to={`/admin/organizations/${r.organization_id}`}>
                        {t('admin.requests.seeOrg')}
                      </Link>
                    </>
                  )}
                </p>
              )}
              {r.status === 'pending' && (
                <div className="mt-4 flex flex-wrap gap-2">
                  <Button onClick={() => setApprove(r)}>
                    <IconCheck size={16} />
                    {t('admin.requests.approve')}
                  </Button>
                  <Button variant="secondary" onClick={() => setReject(r)}>
                    <IconX size={16} />
                    {t('admin.requests.reject')}
                  </Button>
                </div>
              )}
            </article>
          ))}
        </div>
      )}
      {approve && <ApproveModal req={approve} onClose={() => setApprove(null)} onDone={res.reload} />}
      {reject && <RejectModal req={reject} onClose={() => setReject(null)} onDone={res.reload} />}
    </>
  )
}

function ApproveModal({ req, onClose, onDone }: { req: AccessRequest; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const orgs = useAsync(() => api.get<Organization[]>('/admin/orgs'), [])
  const [mode, setMode] = useState<'new' | 'existing'>('new')
  const [orgName, setOrgName] = useState(req.company)
  const [orgId, setOrgId] = useState('')
  const [role, setRole] = useState<Role>('owner')
  const [note, setNote] = useState('')
  const [busy, setBusy] = useState(false)
  const existing = orgId || orgs.data?.[0]?.id || ''
  const match = (orgs.data ?? []).find((o) => o.name.trim().toLowerCase() === req.company.trim().toLowerCase())

  async function submit() {
    setBusy(true)
    try {
      await api.post(`/admin/access-requests/${req.id}/approve`, mode === 'existing' ? { organization_id: existing, role, note } : { organization_name: orgName.trim(), role, note })
      toast(t('admin.requests.approved', { email: req.email }))
      onDone()
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open
      onClose={onClose}
      title={t('admin.requests.approveTitle', { name: req.name })}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={submit} loading={busy} disabled={mode === 'new' ? !orgName.trim() : !existing}>
            {t('admin.requests.approveAndInvite')}
          </Button>
        </>
      }
    >
      <p className="text-sm text-muted">{t('admin.requests.approveHint', { email: req.email })}</p>
      <Segmented
        value={mode}
        onChange={setMode}
        items={[
          { id: 'new', label: t('admin.requests.newOrg') },
          { id: 'existing', label: t('admin.requests.existingOrg') },
        ]}
      />
      {match && mode === 'new' && <p className="text-xs text-amber-700">{t('admin.requests.orgExists', { name: match.name })}</p>}
      {mode === 'new' ? (
        <Input label={t('org.name')} value={orgName} maxLength={120} onChange={(e) => setOrgName(e.target.value)} />
      ) : (
        <Select label={t('settings.organization')} value={existing} onChange={(e) => setOrgId(e.target.value)} options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))} />
      )}
      <Select label={t('invitations.role')} hint={t('roles.' + role + 'Hint')} value={role} onChange={(e) => setRole(e.target.value as Role)} options={(['owner', 'editor', 'member'] as Role[]).map((r) => ({ value: r, label: t('roles.' + r) }))} />
      <Textarea label={t('admin.requests.note')} hint={t('admin.requests.noteHint')} rows={2} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
    </Modal>
  )
}

function RejectModal({ req, onClose, onDone }: { req: AccessRequest; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [note, setNote] = useState('')
  const [notify, setNotify] = useState(true)
  const [busy, setBusy] = useState(false)
  return (
    <Modal
      open
      onClose={onClose}
      title={t('admin.requests.rejectTitle', { name: req.name })}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button
            variant="danger"
            loading={busy}
            onClick={async () => {
              setBusy(true)
              try {
                await api.post(`/admin/access-requests/${req.id}/reject`, { note, notify })
                toast(t('admin.requests.rejected'))
                onDone()
                onClose()
              } catch (e) {
                toast(errMsg(e), 'danger')
              } finally {
                setBusy(false)
              }
            }}
          >
            {t('admin.requests.reject')}
          </Button>
        </>
      }
    >
      <Textarea label={t('admin.requests.note')} hint={t('admin.requests.rejectNoteHint')} rows={3} maxLength={1000} value={note} onChange={(e) => setNote(e.target.value)} />
      <Toggle label={t('admin.requests.notify')} hint={t('admin.requests.notifyHint')} checked={notify} onChange={setNotify} />
    </Modal>
  )
}
