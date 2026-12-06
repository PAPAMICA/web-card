import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconArrowLeft, IconMail, IconPlus, IconTrash, IconUpload } from '../components/icons'
import { Badge, Button, ErrorBox, Input, Loading, Modal, PageHeader, Panel, Select, Table, Tabs, Toggle, useConfirm, useErrorMessage, useToast } from '../components/ui'
import { api } from '../lib/api'
import { displayName } from '../lib/card'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { Brand, Card, Invitation, Member, Organization, Role } from '../lib/types'
import { BrandEditor, InvitationsTable, InviteModal } from '../app/OrgPage'
import { CardBadges } from '../app/CardTile'
import { ImportCsvModal } from '../app/ImportCsv'

type Detail = { organization: Organization; members: Member[]; cards: Card[]; invitations: Invitation[]; brand: Brand | null }
const ROLES: Role[] = ['owner', 'editor', 'member']

export default function AdminOrg() {
  const { orgId = '' } = useParams()
  const { t, i18n } = useTranslation()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const res = useAsync(() => api.get<Detail>(`/admin/orgs/${orgId}`), [orgId])
  const [tab, setTab] = useState<'members' | 'cards' | 'brand' | 'settings'>('members')
  const [inviteOpen, setInviteOpen] = useState(false)
  const [addOpen, setAddOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const [name, setName] = useState('')
  const [disabled, setDisabled] = useState(false)
  useDocumentTitle((res.data?.organization.name ?? t('admin.nav.organizations')) + ' · WebCard')
  useEffect(() => {
    if (!res.data) return
    setName(res.data.organization.name)
    setDisabled(Boolean(res.data.organization.disabled_at))
  }, [res.data])

  async function act(fn: () => Promise<unknown>, ok: string) {
    try {
      await fn()
      toast(ok)
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  const d = res.data
  return (
    <>
      <PageHeader
        back={
          <Link to="/admin/organizations" className="mb-2 inline-flex items-center gap-1 text-sm text-muted hover:text-ink">
            <IconArrowLeft size={16} />
            {t('admin.nav.organizations')}
          </Link>
        }
        title={
          <span className="flex items-center gap-3">
            {d.organization.name}
            {d.organization.disabled_at && <Badge tone="warning">{t('admin.users.disabled')}</Badge>}
          </span>
        }
        description={t('org.subtitle', { members: d.members.length, cards: d.cards.length })}
      />
      <Tabs
        value={tab}
        onChange={setTab}
        items={[
          { id: 'members' as const, label: t('org.tabs.members') },
          { id: 'cards' as const, label: t('admin.users.cards') },
          { id: 'brand' as const, label: t('org.tabs.brand') },
          { id: 'settings' as const, label: t('org.tabs.settings') },
        ]}
      />
      {tab === 'members' && (
        <div className="grid gap-6">
          <Panel
            title={t('org.members')}
            actions={
              <>
                <Button variant="secondary" onClick={() => setAddOpen(true)}>
                  <IconPlus size={16} />
                  {t('admin.orgs.addExisting')}
                </Button>
                <Button onClick={() => setInviteOpen(true)}>
                  <IconMail size={16} />
                  {t('invitations.new')}
                </Button>
              </>
            }
          >
            {d.members.length === 0 ? (
              <p className="text-sm text-muted">{t('admin.orgs.noMembers')}</p>
            ) : (
              <Table>
                <thead>
                  <tr>
                    <th>{t('account.email')}</th>
                    <th>{t('invitations.role')}</th>
                    <th className="hidden md:table-cell">{t('org.lastLogin')}</th>
                    <th />
                  </tr>
                </thead>
                <tbody>
                  {d.members.map((m) => (
                    <tr key={m.user_id}>
                      <td>
                        <Link to={`/admin/users/${m.user_id}`} className="font-medium hover:underline">
                          {m.email}
                        </Link>
                        {m.display_name && <p className="text-xs text-muted">{m.display_name}</p>}
                      </td>
                      <td>
                        <Select
                          className="w-auto"
                          aria-label={t('invitations.role')}
                          value={m.role}
                          onChange={(e) => void act(() => api.put(`/orgs/${orgId}/members/${m.user_id}`, { role: e.target.value }), t('org.roleChanged'))}
                          options={ROLES.map((r) => ({ value: r, label: t('roles.' + r) }))}
                        />
                      </td>
                      <td className="hidden whitespace-nowrap md:table-cell">{m.last_login_at ? formatDate(m.last_login_at, i18n.language) : t('org.never')}</td>
                      <td className="text-right">
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-red-600"
                          aria-label={t('org.remove')}
                          onClick={async () => {
                            if (await confirm({ title: t('org.removeTitle', { name: m.email }), message: t('org.removeText'), danger: true, confirm: t('org.remove') }))
                              void act(() => api.del(`/orgs/${orgId}/members/${m.user_id}`), t('org.removed'))
                          }}
                        >
                          <IconTrash size={16} />
                        </Button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </Table>
            )}
          </Panel>
          <Panel title={t('invitations.title')}>
            <InvitationsTable
              list={d.invitations.filter((i) => i.status !== 'accepted')}
              onResend={(i) => void act(() => api.post(`/admin/invitations/${i.id}/resend`), t('invitations.resent'))}
              onRevoke={async (i) => {
                if (await confirm({ title: t('invitations.revokeTitle'), message: i.email, danger: true, confirm: t('invitations.revoke') })) void act(() => api.del(`/admin/invitations/${i.id}`), t('invitations.revoked'))
              }}
            />
          </Panel>
        </div>
      )}
      {tab === 'cards' && (
        <Panel
          title={t('admin.users.cards')}
          actions={
            <Button variant="secondary" onClick={() => setImportOpen(true)}>
              <IconUpload size={16} />
              {t('cards.import')}
            </Button>
          }
        >
          {d.cards.length === 0 ? (
            <p className="text-sm text-muted">{t('cards.empty')}</p>
          ) : (
            <Table>
              <thead>
                <tr>
                  <th>{t('leads.card')}</th>
                  <th className="hidden md:table-cell">{t('settings.owner')}</th>
                  <th>{t('invitations.statusLabel')}</th>
                </tr>
              </thead>
              <tbody>
                {d.cards.map((c) => (
                  <tr key={c.id}>
                    <td>
                      <Link to={`/admin/cards/${c.id}`} className="font-medium hover:underline">
                        {c.label || displayName(c.data) || c.public_id}
                      </Link>
                      <p className="font-mono text-xs text-muted">{c.slug || c.public_id}</p>
                    </td>
                    <td className="hidden md:table-cell">{c.owner_email || '—'}</td>
                    <td>
                      <CardBadges card={c} />
                    </td>
                  </tr>
                ))}
              </tbody>
            </Table>
          )}
        </Panel>
      )}
      {tab === 'brand' && <BrandEditor orgId={orgId} />}
      {tab === 'settings' && (
        <Panel title={t('org.settings')}>
          <div className="grid max-w-md gap-4">
            <Input label={t('org.name')} value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
            <Toggle label={t('admin.orgs.disable')} hint={t('admin.orgs.disableHint')} checked={disabled} onChange={setDisabled} />
            <div>
              <Button
                onClick={async () => {
                  if (disabled && !d.organization.disabled_at && !(await confirm({ title: t('admin.orgs.disableTitle'), message: t('admin.orgs.disableHint'), danger: true }))) return
                  void act(() => api.put(`/admin/orgs/${orgId}`, { name: name.trim(), disabled }), t('common.saved'))
                }}
              >
                {t('common.save')}
              </Button>
            </div>
          </div>
        </Panel>
      )}
      <InviteModal
        open={inviteOpen}
        onClose={() => setInviteOpen(false)}
        onSubmit={async (email, role, lang) => {
          await api.post('/admin/invitations', { organization_id: orgId, email, role, lang })
          res.reload()
        }}
      />
      {addOpen && <AddMemberModal orgId={orgId} onClose={() => setAddOpen(false)} onDone={res.reload} />}
      <ImportCsvModal open={importOpen} orgId={orgId} onClose={() => setImportOpen(false)} onDone={res.reload} />
    </>
  )
}

function AddMemberModal({ orgId, onClose, onDone }: { orgId: string; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<Role>('member')
  const [busy, setBusy] = useState(false)
  return (
    <Modal
      open
      onClose={onClose}
      title={t('admin.orgs.addExisting')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button
            loading={busy}
            disabled={!email.trim()}
            onClick={async () => {
              setBusy(true)
              try {
                await api.post(`/admin/orgs/${orgId}/members`, { email: email.trim(), role })
                toast(t('admin.orgs.added'))
                onDone()
                onClose()
              } catch (e) {
                toast(errMsg(e), 'danger')
              } finally {
                setBusy(false)
              }
            }}
          >
            {t('common.add')}
          </Button>
        </>
      }
    >
      <p className="text-sm text-muted">{t('admin.orgs.addExistingHint')}</p>
      <Input label={t('site.forms.email')} type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
      <Select label={t('invitations.role')} value={role} onChange={(e) => setRole(e.target.value as Role)} options={ROLES.map((r) => ({ value: r, label: t('roles.' + r) }))} />
    </Modal>
  )
}
