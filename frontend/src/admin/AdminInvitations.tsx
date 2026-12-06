import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconMail } from '../components/icons'
import { Button, ErrorBox, Input, Loading, Modal, PageHeader, Select, useConfirm, useErrorMessage, useToast } from '../components/ui'
import { api } from '../lib/api'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import type { Card, Invitation, Organization, Role } from '../lib/types'
import { CardPicker } from './AssignCardsModal'
import { InvitationsTable } from '../app/OrgPage'

export default function AdminInvitations() {
  const { t } = useTranslation()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  useDocumentTitle(t('admin.nav.invitations') + ' · WebCard')
  const [open, setOpen] = useState(false)
  const [filter, setFilter] = useState('pending')
  const res = useAsync(() => api.get<Invitation[]>('/admin/invitations'), [])

  async function act(fn: () => Promise<unknown>, ok: string) {
    try {
      await fn()
      toast(ok)
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  const list = (res.data ?? []).filter((i) => !filter || i.status === filter)
  return (
    <>
      <PageHeader
        title={t('admin.invitations.title')}
        description={t('admin.invitations.subtitle')}
        actions={
          <Button onClick={() => setOpen(true)}>
            <IconMail size={16} />
            {t('invitations.new')}
          </Button>
        }
      />
      <div className="mb-5">
        <Select
          className="w-auto"
          aria-label={t('invitations.statusLabel')}
          value={filter}
          onChange={(e) => setFilter(e.target.value)}
          options={[
            { value: '', label: t('admin.invitations.all') },
            ...(['pending', 'accepted', 'expired', 'revoked'] as const).map((s) => ({ value: s, label: t('invitations.status.' + s) })),
          ]}
        />
      </div>
      <ErrorBox error={res.error} onRetry={res.reload} />
      {res.loading && !res.data ? (
        <Loading />
      ) : (
        <InvitationsTable
          showOrg
          list={list}
          onResend={(i) => void act(() => api.post(`/admin/invitations/${i.id}/resend`), t('invitations.resent'))}
          onRevoke={async (i) => {
            if (await confirm({ title: t('invitations.revokeTitle'), message: i.email, danger: true, confirm: t('invitations.revoke') })) void act(() => api.del(`/admin/invitations/${i.id}`), t('invitations.revoked'))
          }}
        />
      )}
      {open && <AdminInviteModal onClose={() => setOpen(false)} onDone={res.reload} />}
    </>
  )
}

function AdminInviteModal({ onClose, onDone }: { onClose: () => void; onDone: () => void }) {
  const { t, i18n } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const orgs = useAsync(() => api.get<Organization[]>('/admin/orgs'), [])
  const [org, setOrg] = useState('')
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<Role>('owner')
  const [lang, setLang] = useState(i18n.language === 'en' ? 'en' : 'fr')
  const [cards, setCards] = useState<Card[]>([])
  const [busy, setBusy] = useState(false)
  const orgId = org || orgs.data?.[0]?.id || ''
  return (
    <Modal
      open
      onClose={onClose}
      title={t('invitations.new')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button
            loading={busy}
            disabled={!orgId || !email.trim()}
            onClick={async () => {
              setBusy(true)
              try {
                await api.post('/admin/invitations', { organization_id: orgId, email: email.trim(), role, lang, card_ids: cards.map((c) => c.id) })
                toast(t('invitations.sent', { email }))
                onDone()
                onClose()
              } catch (e) {
                toast(errMsg(e), 'danger')
              } finally {
                setBusy(false)
              }
            }}
          >
            {t('invitations.send')}
          </Button>
        </>
      }
    >
      {orgs.loading ? (
        <Loading />
      ) : (
        <>
          <Select label={t('settings.organization')} value={orgId} onChange={(e) => setOrg(e.target.value)} options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))} />
          <Input label={t('site.forms.email')} type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          <div className="grid gap-4 sm:grid-cols-2">
            <Select label={t('invitations.role')} value={role} onChange={(e) => setRole(e.target.value as Role)} options={(['owner', 'editor', 'member'] as Role[]).map((r) => ({ value: r, label: t('roles.' + r) }))} />
            <Select
              label={t('invitations.lang')}
              value={lang}
              onChange={(e) => setLang(e.target.value)}
              options={[
                { value: 'fr', label: 'Français' },
                { value: 'en', label: 'English' },
              ]}
            />
          </div>
          <CardPicker value={cards} onChange={setCards} />
        </>
      )}
    </Modal>
  )
}
