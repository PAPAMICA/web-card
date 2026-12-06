import { useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconArrowLeft, IconSearch } from '../components/icons'
import { Badge, Button, ErrorBox, Input, Loading, PageHeader, Panel, Table, Toggle, useConfirm, useErrorMessage, useToast } from '../components/ui'
import { api, qs } from '../lib/api'
import { useAuth } from '../lib/auth'
import { displayName } from '../lib/card'
import { useAsync, useDebounced, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { Card, Organization, User, UserRow } from '../lib/types'
import { RoleBadge } from '../app/OrgPage'
import { CardBadges } from '../app/CardTile'

export default function AdminUsers() {
  const { userId } = useParams()
  return userId ? <UserDetail id={userId} /> : <UserList />
}

function UserList() {
  const { t, i18n } = useTranslation()
  const nav = useNavigate()
  useDocumentTitle(t('admin.nav.users') + ' · WebCard')
  const [q, setQ] = useState('')
  const dq = useDebounced(q, 250)
  const res = useAsync(() => api.get<UserRow[]>(`/admin/users${qs({ q: dq })}`), [dq])
  return (
    <>
      <PageHeader title={t('admin.users.title')} description={t('admin.users.subtitle')} />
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
              <th>{t('account.email')}</th>
              <th className="hidden md:table-cell">{t('admin.users.orgs')}</th>
              <th className="hidden md:table-cell">{t('admin.users.cards')}</th>
              <th className="hidden lg:table-cell">{t('org.lastLogin')}</th>
              <th>{t('invitations.statusLabel')}</th>
            </tr>
          </thead>
          <tbody>
            {(res.data ?? []).map((u) => (
              <tr key={u.id} className="cursor-pointer" onClick={() => nav(`/admin/users/${u.id}`)}>
                <td>
                  <Link to={`/admin/users/${u.id}`} className="font-medium hover:underline">
                    {u.email}
                  </Link>
                  {u.display_name && <p className="text-xs text-muted">{u.display_name}</p>}
                </td>
                <td className="hidden md:table-cell">{u.org_count}</td>
                <td className="hidden md:table-cell">{u.card_count}</td>
                <td className="hidden whitespace-nowrap lg:table-cell">{u.last_login_at ? formatDate(u.last_login_at, i18n.language) : t('org.never')}</td>
                <td>
                  <div className="flex flex-wrap gap-1">
                    {u.is_super_admin && <Badge tone="danger">{t('admin.badge')}</Badge>}
                    {u.disabled_at ? <Badge tone="warning">{t('admin.users.disabled')}</Badge> : <Badge tone="success">{t('admin.users.active')}</Badge>}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
    </>
  )
}

function UserDetail({ id }: { id: string }) {
  const { t, i18n } = useTranslation()
  const { me } = useAuth()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const res = useAsync(() => api.get<{ user: User; organizations: Organization[]; cards: Card[] }>(`/admin/users/${id}`), [id])
  const [name, setName] = useState('')
  const [admin, setAdmin] = useState(false)
  const [disabled, setDisabled] = useState(false)
  const [busy, setBusy] = useState(false)
  useDocumentTitle((res.data?.user.email ?? t('admin.nav.users')) + ' · WebCard')
  useEffect(() => {
    if (!res.data) return
    setName(res.data.user.display_name)
    setAdmin(res.data.user.is_super_admin)
    setDisabled(Boolean(res.data.user.disabled_at))
  }, [res.data])

  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  const u = res.data.user
  const self = u.id === me?.user.id

  async function save() {
    if (disabled && !u.disabled_at && !(await confirm({ title: t('admin.users.disableTitle'), message: t('admin.users.disableText'), danger: true }))) return
    setBusy(true)
    try {
      await api.put(`/admin/users/${id}`, { display_name: name, is_super_admin: admin, disabled })
      toast(t('common.saved'))
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
      <PageHeader
        back={
          <Link to="/admin/users" className="mb-2 inline-flex items-center gap-1 text-sm text-muted hover:text-ink">
            <IconArrowLeft size={16} />
            {t('admin.nav.users')}
          </Link>
        }
        title={u.email}
        description={t('admin.users.since', { date: formatDate(u.created_at, i18n.language), login: u.last_login_at ? formatDate(u.last_login_at, i18n.language, true) : t('org.never') })}
      />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1.4fr)]">
        <Panel title={t('account.profile')}>
          <div className="grid gap-4">
            <Input label={t('account.name')} value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
            <div className="divide-y divide-line">
              <Toggle label={t('admin.users.superAdmin')} hint={t('admin.users.superAdminHint')} checked={admin} disabled={self} onChange={setAdmin} />
              <Toggle label={t('admin.users.disable')} hint={t('admin.users.disableHint')} checked={disabled} disabled={self} onChange={setDisabled} />
            </div>
            {self && <p className="text-xs text-muted">{t('admin.users.selfHint')}</p>}
            <div>
              <Button onClick={save} loading={busy}>
                {t('common.save')}
              </Button>
            </div>
          </div>
        </Panel>
        <div className="grid content-start gap-6">
          <Panel title={t('admin.users.orgs')}>
            {res.data.organizations.length === 0 ? (
              <p className="text-sm text-muted">{t('admin.users.noOrgs')}</p>
            ) : (
              <ul className="divide-y divide-line">
                {res.data.organizations.map((o) => (
                  <li key={o.id} className="flex items-center justify-between gap-3 py-2.5">
                    <Link to={`/admin/organizations/${o.id}`} className="truncate text-sm font-medium hover:underline">
                      {o.name}
                    </Link>
                    {o.role && <RoleBadge role={o.role} />}
                  </li>
                ))}
              </ul>
            )}
          </Panel>
          <Panel title={t('admin.users.cards')}>
            {res.data.cards.length === 0 ? (
              <p className="text-sm text-muted">{t('cards.empty')}</p>
            ) : (
              <ul className="divide-y divide-line">
                {res.data.cards.map((c) => (
                  <li key={c.id} className="flex items-center justify-between gap-3 py-2.5">
                    <Link to={`/admin/cards/${c.id}`} className="truncate text-sm font-medium hover:underline">
                      {c.label || displayName(c.data) || c.public_id}
                    </Link>
                    <CardBadges card={c} />
                  </li>
                ))}
              </ul>
            )}
          </Panel>
        </div>
      </div>
    </>
  )
}
