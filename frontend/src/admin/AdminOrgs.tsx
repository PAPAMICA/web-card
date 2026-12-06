import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconPlus, IconSearch } from '../components/icons'
import { Badge, Button, ErrorBox, Input, Loading, Modal, PageHeader, Select, Table, useErrorMessage, useToast } from '../components/ui'
import { api, qs } from '../lib/api'
import { useAsync, useDebounced, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { Organization, Role } from '../lib/types'

export function CreateOrgModal({ open, onClose, initial }: { open: boolean; onClose: () => void; initial?: { name?: string; email?: string } }) {
  const { t, i18n } = useTranslation()
  const nav = useNavigate()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [name, setName] = useState(initial?.name ?? '')
  const [email, setEmail] = useState(initial?.email ?? '')
  const [role, setRole] = useState<Role>('owner')
  const [lang, setLang] = useState(i18n.language === 'en' ? 'en' : 'fr')
  const [busy, setBusy] = useState(false)
  async function submit(e: { preventDefault: () => void }) {
    e.preventDefault()
    setBusy(true)
    try {
      const o = await api.post<Organization>('/admin/orgs', { name: name.trim(), owner_email: email.trim(), role, lang })
      toast(t('admin.orgs.created'))
      onClose()
      nav(`/admin/organizations/${o.id}`)
    } catch (err) {
      toast(errMsg(err), 'danger')
    } finally {
      setBusy(false)
    }
  }
  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('admin.orgs.new')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form="org-form" loading={busy}>
            {t('admin.orgs.create')}
          </Button>
        </>
      }
    >
      <form id="org-form" className="grid gap-4" onSubmit={submit}>
        <Input label={t('org.name')} required maxLength={120} value={name} onChange={(e) => setName(e.target.value)} />
        <Input label={t('admin.orgs.ownerEmail')} hint={t('admin.orgs.ownerEmailHint')} type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
        {email && (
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
        )}
      </form>
    </Modal>
  )
}

export default function AdminOrgs() {
  const { t, i18n } = useTranslation()
  const nav = useNavigate()
  useDocumentTitle(t('admin.nav.organizations') + ' · WebCard')
  const [q, setQ] = useState('')
  const [open, setOpen] = useState(false)
  const dq = useDebounced(q, 250)
  const res = useAsync(() => api.get<Organization[]>(`/admin/orgs${qs({ q: dq })}`), [dq])
  return (
    <>
      <PageHeader
        title={t('admin.orgs.title')}
        description={t('admin.orgs.subtitle')}
        actions={
          <Button onClick={() => setOpen(true)}>
            <IconPlus size={16} />
            {t('admin.orgs.new')}
          </Button>
        }
      />
      <div className="relative mb-5 w-full max-w-sm">
        <IconSearch size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
        <Input className="pl-9" placeholder={t('common.search')} aria-label={t('common.search')} value={q} onChange={(e) => setQ(e.target.value)} />
      </div>
      <ErrorBox error={res.error} onRetry={res.reload} />
      {res.loading && !res.data ? (
        <Loading />
      ) : (
        <Table>
          <thead>
            <tr>
              <th>{t('org.name')}</th>
              <th>{t('org.tabs.members')}</th>
              <th>{t('admin.users.cards')}</th>
              <th className="hidden md:table-cell">{t('settings.created')}</th>
              <th>{t('invitations.statusLabel')}</th>
            </tr>
          </thead>
          <tbody>
            {(res.data ?? []).map((o) => (
              <tr key={o.id} className="cursor-pointer" onClick={() => nav(`/admin/organizations/${o.id}`)}>
                <td>
                  <Link to={`/admin/organizations/${o.id}`} className="font-medium hover:underline">
                    {o.name}
                  </Link>
                </td>
                <td>{o.member_count}</td>
                <td>{o.card_count}</td>
                <td className="hidden whitespace-nowrap md:table-cell">{formatDate(o.created_at, i18n.language)}</td>
                <td>{o.disabled_at ? <Badge tone="warning">{t('admin.users.disabled')}</Badge> : <Badge tone="success">{t('admin.users.active')}</Badge>}</td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
      {open && <CreateOrgModal open onClose={() => setOpen(false)} />}
    </>
  )
}
