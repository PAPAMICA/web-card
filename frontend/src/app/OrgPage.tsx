import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconBuilding, IconMail, IconPalette, IconPlus, IconRefresh, IconSettings, IconTrash, IconUpload, IconUsers, IconLink } from '../components/icons'
import {
  Alert,
  Badge,
  Button,
  ColorField,
  CopyField,
  EmptyState,
  ErrorBox,
  FileButton,
  Input,
  Loading,
  Modal,
  PageHeader,
  Panel,
  Select,
  Table,
  Tabs,
  Textarea,
  Toggle,
  useConfirm,
  useErrorMessage,
  useToast,
} from '../components/ui'
import { api } from '../lib/api'
import { canManageOrg, useAuth } from '../lib/auth'
import { FONTS, THEMES } from '../lib/card'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { Brand, Invitation, Member, Organization, Role, WebhookDelivery } from '../lib/types'

const ROLES: Role[] = ['owner', 'editor', 'member']

export function RoleBadge({ role }: { role: Role }) {
  const { t } = useTranslation()
  return <Badge tone={role === 'owner' ? 'brand' : role === 'editor' ? 'info' : 'neutral'}>{t('roles.' + role)}</Badge>
}

export function InvitationStatus({ inv }: { inv: Invitation }) {
  const { t } = useTranslation()
  const tone = inv.status === 'pending' ? 'warning' : inv.status === 'accepted' ? 'success' : 'neutral'
  return <Badge tone={tone}>{t('invitations.status.' + inv.status)}</Badge>
}

export function InviteModal({ open, onClose, onSubmit, title }: { open: boolean; onClose: () => void; onSubmit: (email: string, role: Role, lang: string) => Promise<void>; title?: string }) {
  const { t, i18n } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<Role>('member')
  const [lang, setLangState] = useState(i18n.language === 'en' ? 'en' : 'fr')
  const [busy, setBusy] = useState(false)
  useEffect(() => {
    if (open) setEmail('')
  }, [open])
  async function submit(e: { preventDefault: () => void }) {
    e.preventDefault()
    setBusy(true)
    try {
      await onSubmit(email.trim(), role, lang)
      toast(t('invitations.sent', { email }))
      onClose()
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
      title={title ?? t('invitations.new')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button type="submit" form="invite-form" loading={busy}>
            <IconMail size={16} />
            {t('invitations.send')}
          </Button>
        </>
      }
    >
      <form id="invite-form" className="grid gap-4" onSubmit={submit}>
        <Input label={t('site.forms.email')} type="email" required autoFocus value={email} onChange={(e) => setEmail(e.target.value)} />
        <Select label={t('invitations.role')} hint={t('roles.' + role + 'Hint')} value={role} onChange={(e) => setRole(e.target.value as Role)} options={ROLES.map((r) => ({ value: r, label: t('roles.' + r) }))} />
        <Select
          label={t('invitations.lang')}
          value={lang}
          onChange={(e) => setLangState(e.target.value)}
          options={[
            { value: 'fr', label: 'Français' },
            { value: 'en', label: 'English' },
          ]}
        />
      </form>
    </Modal>
  )
}

export function InvitationsTable({ list, onResend, onRevoke, showOrg }: { list: Invitation[]; onResend: (i: Invitation) => void; onRevoke: (i: Invitation) => void; showOrg?: boolean }) {
  const { t, i18n } = useTranslation()
  if (list.length === 0) return <p className="text-sm text-muted">{t('invitations.empty')}</p>
  return (
    <Table>
      <thead>
        <tr>
          <th>{t('site.forms.email')}</th>
          {showOrg && <th>{t('settings.organization')}</th>}
          <th>{t('invitations.role')}</th>
          <th>{t('invitations.statusLabel')}</th>
          <th className="hidden md:table-cell">{t('invitations.expires')}</th>
          <th />
        </tr>
      </thead>
      <tbody>
        {list.map((i) => (
          <tr key={i.id}>
            <td>
              <span className="font-medium">{i.email}</span>
              {(i.cards?.length ?? 0) > 0 && <p className="text-xs text-muted">{t('invitations.withCards', { count: i.cards.length, list: i.cards.map((c) => c.label || c.public_id).join(', ') })}</p>}
              {i.locale && <span className="text-xs uppercase text-muted">{i.locale}</span>}
            </td>
            {showOrg && <td>{i.organization_name}</td>}
            <td>
              <RoleBadge role={i.role} />
            </td>
            <td>
              <InvitationStatus inv={i} />
            </td>
            <td className="hidden whitespace-nowrap md:table-cell">{formatDate(i.expires_at, i18n.language)}</td>
            <td className="whitespace-nowrap text-right">
              {(i.status === 'pending' || i.status === 'expired') && (
                <Button variant="ghost" size="sm" onClick={() => onResend(i)}>
                  <IconRefresh size={14} />
                  {t('invitations.resend')}
                </Button>
              )}
              {i.status === 'pending' && (
                <Button variant="ghost" size="sm" className="text-red-600" onClick={() => onRevoke(i)}>
                  {t('invitations.revoke')}
                </Button>
              )}
            </td>
          </tr>
        ))}
      </tbody>
    </Table>
  )
}

type Tab = 'members' | 'brand' | 'webhook' | 'settings'

export default function OrgPage() {
  const { t } = useTranslation()
  const { org, me, refresh } = useAuth()
  const { tab = 'members' } = useParams()
  const nav = useNavigate()
  useDocumentTitle(t('app.nav.organization') + ' · WebCard')
  if (!org || !me) {
    return (
      <>
        <PageHeader title={t('org.title')} />
        <div className="panel">
          <EmptyState icon={<IconBuilding />} title={t('cards.noOrg')} description={t('cards.noOrgText')} />
        </div>
      </>
    )
  }
  const manage = canManageOrg(org, me.user)
  const current: Tab = manage && ['brand', 'webhook', 'settings'].includes(tab) ? (tab as Tab) : 'members'
  return (
    <>
      <PageHeader title={org.name} description={t('org.subtitle', { members: org.member_count, cards: org.card_count })} />
      {manage && (
        <Tabs
          value={current}
          onChange={(v) => nav(v === 'members' ? '/app/organization' : `/app/organization/${v}`)}
          items={[
            { id: 'members' as const, label: t('org.tabs.members'), icon: <IconUsers size={16} /> },
            { id: 'brand' as const, label: t('org.tabs.brand'), icon: <IconPalette size={16} /> },
            { id: 'webhook' as const, label: t('org.tabs.webhook'), icon: <IconLink size={16} /> },
            { id: 'settings' as const, label: t('org.tabs.settings'), icon: <IconSettings size={16} /> },
          ]}
        />
      )}
      {current === 'members' && <MembersTab org={org} manage={manage} />}
      {current === 'brand' && <BrandEditor orgId={org.id} />}
      {current === 'webhook' && <WebhookTab orgId={org.id} />}
      {current === 'settings' && <OrgSettings org={org} onSaved={refresh} />}
    </>
  )
}

function MembersTab({ org, manage }: { org: Organization; manage: boolean }) {
  const { t, i18n } = useTranslation()
  const { me, refresh } = useAuth()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const [inviteOpen, setInviteOpen] = useState(false)
  const res = useAsync(() => api.get<{ members: Member[]; invitations?: Invitation[] }>(`/orgs/${org.id}/members`), [org.id])

  async function act(fn: () => Promise<unknown>, ok: string) {
    try {
      await fn()
      toast(ok)
      res.reload()
      void refresh()
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  const invitations = (res.data.invitations ?? []).filter((i) => i.status !== 'accepted')
  return (
    <div className="grid gap-6">
      <Panel
        title={t('org.members')}
        actions={
          manage && (
            <Button onClick={() => setInviteOpen(true)}>
              <IconPlus size={16} />
              {t('invitations.new')}
            </Button>
          )
        }
      >
        <Table>
          <thead>
            <tr>
              <th>{t('account.name')}</th>
              <th>{t('invitations.role')}</th>
              <th className="hidden md:table-cell">{t('org.lastLogin')}</th>
              {manage && <th />}
            </tr>
          </thead>
          <tbody>
            {res.data.members.map((m) => (
              <tr key={m.user_id}>
                <td>
                  <p className="font-medium">{m.display_name || m.email}</p>
                  {m.display_name && <p className="text-xs text-muted">{m.email}</p>}
                </td>
                <td>
                  {manage ? (
                    <Select
                      aria-label={t('invitations.role')}
                      className="w-auto"
                      value={m.role}
                      onChange={(e) => void act(() => api.put(`/orgs/${org.id}/members/${m.user_id}`, { role: e.target.value }), t('org.roleChanged'))}
                      options={ROLES.map((r) => ({ value: r, label: t('roles.' + r) }))}
                    />
                  ) : (
                    <RoleBadge role={m.role} />
                  )}
                </td>
                <td className="hidden whitespace-nowrap md:table-cell">{m.last_login_at ? formatDate(m.last_login_at, i18n.language) : t('org.never')}</td>
                {manage && (
                  <td className="text-right">
                    {m.user_id !== me?.user.id && (
                      <Button
                        variant="ghost"
                        size="sm"
                        className="text-red-600"
                        aria-label={t('org.remove')}
                        onClick={async () => {
                          if (await confirm({ title: t('org.removeTitle', { name: m.display_name || m.email }), message: t('org.removeText'), danger: true, confirm: t('org.remove') }))
                            void act(() => api.del(`/orgs/${org.id}/members/${m.user_id}`), t('org.removed'))
                        }}
                      >
                        <IconTrash size={16} />
                      </Button>
                    )}
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </Table>
        <div className="mt-4 grid gap-1 text-xs text-muted">
          {ROLES.map((r) => (
            <p key={r}>
              <strong className="font-medium text-ink">{t('roles.' + r)}</strong> — {t('roles.' + r + 'Hint')}
            </p>
          ))}
        </div>
      </Panel>
      {manage && (
        <Panel title={t('invitations.title')}>
          <InvitationsTable
            list={invitations}
            onResend={(i) => void act(() => api.post(`/orgs/${org.id}/invitations/${i.id}/resend`), t('invitations.resent'))}
            onRevoke={async (i) => {
              if (await confirm({ title: t('invitations.revokeTitle'), message: i.email, danger: true, confirm: t('invitations.revoke') })) void act(() => api.del(`/orgs/${org.id}/invitations/${i.id}`), t('invitations.revoked'))
            }}
          />
        </Panel>
      )}
      <InviteModal
        open={inviteOpen}
        onClose={() => setInviteOpen(false)}
        onSubmit={async (email, role, lang) => {
          await api.post(`/orgs/${org.id}/invitations`, { email, role, lang })
          res.reload()
        }}
      />
    </div>
  )
}

export function BrandEditor({ orgId }: { orgId: string }) {
  const { t } = useTranslation()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const res = useAsync(() => api.get<{ brand: Brand | null }>(`/orgs/${orgId}`), [orgId])
  const [b, setB] = useState<Brand>({})
  const [busy, setBusy] = useState('')
  const [includeLegacy, setIncludeLegacy] = useState(false)
  useEffect(() => {
    if (res.data) setB(res.data.brand ?? {})
  }, [res.data])
  const up = (p: Partial<Brand>) => setB((x) => ({ ...x, ...p }))

  async function save() {
    setBusy('save')
    try {
      const { logo_url: _l, logo_dark_url: _d, ...rest } = b
      void _l
      void _d
      setB(await api.put<Brand>(`/orgs/${orgId}/brand`, rest))
      toast(t('brand.saved'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy('')
    }
  }
  async function apply() {
    if (!(await confirm({ title: t('brand.applyTitle'), message: t('brand.applyText') }))) return
    setBusy('apply')
    try {
      const r = await api.post<{ updated: number }>(`/orgs/${orgId}/brand/apply`, { include_legacy: includeLegacy })
      toast(t('brand.applied', { count: r.updated }))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy('')
    }
  }

  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <Panel title={t('brand.title')} description={t('brand.hint')}>
        <div className="grid gap-4">
          <div className="grid gap-4 sm:grid-cols-2">
            <Select label={t('editor.theme')} value={b.theme ?? ''} onChange={(e) => up({ theme: e.target.value })} options={[{ value: '', label: t('brand.none') }, ...THEMES.map((x) => ({ value: x, label: t('themes.' + x + '.name') }))]} />
            <Select label={t('editor.font')} value={b.font_family ?? ''} onChange={(e) => up({ font_family: e.target.value })} options={[{ value: '', label: t('brand.none') }, ...FONTS.map((f) => ({ value: f.id, label: f.id === 'system' ? t('editor.systemFont') : f.label }))]} />
            <ColorField label={t('editor.color1')} value={b.color1 ?? ''} onChange={(v) => up({ color1: v })} />
            <ColorField label={t('editor.color2')} value={b.color2 ?? ''} onChange={(v) => up({ color2: v })} />
            <Input label={t('editor.fields.company')} value={b.company ?? ''} maxLength={200} onChange={(e) => up({ company: e.target.value })} />
            <Input label={t('editor.website')} value={b.website ?? ''} maxLength={200} placeholder="https://…" onChange={(e) => up({ website: e.target.value })} />
          </div>
          <Textarea label={t('brand.legalFooter')} hint={t('brand.legalFooterHint')} rows={2} maxLength={600} value={b.legal_footer ?? ''} onChange={(e) => up({ legal_footer: e.target.value })} />
          {(['light', 'dark'] as const).map((variant) => {
            const url = variant === 'dark' ? b.logo_dark_url : b.logo_url
            const q = variant === 'dark' ? '?variant=dark' : ''
            return (
              <div key={variant} className="flex items-center gap-4 rounded-xl border border-line p-3">
                <div className={variant === 'dark' ? 'img-thumb img-thumb-logo img-thumb-dark' : 'img-thumb img-thumb-logo'}>{url ? <img src={url} alt="" /> : <IconBuilding size={20} className="text-muted" />}</div>
                <div className="min-w-0 flex-1">
                  <p className="text-sm font-medium">{variant === 'dark' ? t('brand.logoDark') : t('brand.logo')}</p>
                  <p className="text-xs text-muted">{variant === 'dark' ? t('brand.logoDarkHint') : t('brand.logoHint')}</p>
                </div>
                <FileButton
                  accept="image/png,image/jpeg,image/webp"
                  loading={busy === 'logo-' + variant}
                  onFile={async (f) => {
                    setBusy('logo-' + variant)
                    try {
                      setB(await api.upload<Brand>(`/orgs/${orgId}/brand/logo${q}`, f))
                    } catch (e) {
                      toast(errMsg(e), 'danger')
                    } finally {
                      setBusy('')
                    }
                  }}
                >
                  <IconUpload size={16} />
                  {t('editor.upload')}
                </FileButton>
                {url && (
                  <Button
                    variant="ghost"
                    size="sm"
                    aria-label={t('common.remove')}
                    onClick={async () => {
                      try {
                        setB(await api.del<Brand>(`/orgs/${orgId}/brand/logo${q}`))
                      } catch (e) {
                        toast(errMsg(e), 'danger')
                      }
                    }}
                  >
                    <IconTrash size={16} />
                  </Button>
                )}
              </div>
            )
          })}
        </div>
      </Panel>
      <div className="grid content-start gap-6">
        <Panel title={t('brand.locks')} description={t('brand.locksHint')}>
          <div className="divide-y divide-line">
            <Toggle label={t('brand.lockTheme')} checked={Boolean(b.lock_theme)} onChange={(v) => up({ lock_theme: v })} />
            <Toggle label={t('brand.lockColors')} checked={Boolean(b.lock_colors)} onChange={(v) => up({ lock_colors: v })} />
            <Toggle label={t('brand.lockFont')} checked={Boolean(b.lock_font)} onChange={(v) => up({ lock_font: v })} />
            <Toggle label={t('brand.lockCompany')} hint={t('brand.lockCompanyHint')} checked={Boolean(b.lock_company)} onChange={(v) => up({ lock_company: v })} />
            <Toggle label={t('brand.lockLogo')} checked={Boolean(b.lock_logo)} onChange={(v) => up({ lock_logo: v })} />
          </div>
          <Button className="mt-4" onClick={save} loading={busy === 'save'}>
            {t('brand.save')}
          </Button>
        </Panel>
        <Panel title={t('brand.apply')} description={t('brand.applyHint')}>
          <Toggle label={t('brand.includeLegacy')} hint={t('brand.includeLegacyHint')} checked={includeLegacy} onChange={setIncludeLegacy} />
          <Button className="mt-4" variant="secondary" onClick={apply} loading={busy === 'apply'}>
            {t('brand.applyNow')}
          </Button>
        </Panel>
      </div>
    </div>
  )
}

function WebhookTab({ orgId }: { orgId: string }) {
  const { t, i18n } = useTranslation()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const res = useAsync(() => api.get<{ url: string; configured: boolean; deliveries: WebhookDelivery[] }>(`/orgs/${orgId}/webhook`), [orgId])
  const [url, setUrl] = useState('')
  const [secret, setSecret] = useState('')
  const [busy, setBusy] = useState('')
  useEffect(() => {
    if (res.data) setUrl(res.data.url)
  }, [res.data])

  async function run(key: string, fn: () => Promise<void>) {
    setBusy(key)
    try {
      await fn()
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy('')
    }
  }

  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <Panel title={t('webhook.title')} description={t('webhook.hint')}>
        <div className="grid gap-4">
          <Input label={t('webhook.url')} hint={t('webhook.urlHint')} type="url" placeholder="https://hooks.example.com/webcard" value={url} onChange={(e) => setUrl(e.target.value)} />
          <div className="flex flex-wrap gap-2">
            <Button
              loading={busy === 'save'}
              disabled={!url.trim()}
              onClick={() =>
                void run('save', async () => {
                  const r = await api.put<{ url: string; secret: string }>(`/orgs/${orgId}/webhook`, { url: url.trim() })
                  setSecret(r.secret)
                  toast(t('webhook.saved'))
                })
              }
            >
              {t('common.save')}
            </Button>
            {res.data.configured && (
              <>
                <Button
                  variant="secondary"
                  loading={busy === 'test'}
                  onClick={() =>
                    void run('test', async () => {
                      const d = await api.post<WebhookDelivery>(`/orgs/${orgId}/webhook/test`)
                      toast(d.error || d.status_code >= 400 ? t('webhook.testFailed', { status: d.status_code || d.error }) : t('webhook.testOk', { status: d.status_code }), d.error || d.status_code >= 400 ? 'danger' : 'success')
                    })
                  }
                >
                  {t('webhook.test')}
                </Button>
                <Button
                  variant="ghost"
                  className="text-red-600"
                  onClick={async () => {
                    if (await confirm({ title: t('webhook.deleteTitle'), danger: true, confirm: t('common.delete') }))
                      void run('del', async () => {
                        await api.del(`/orgs/${orgId}/webhook`)
                        setUrl('')
                        setSecret('')
                      })
                  }}
                >
                  {t('common.delete')}
                </Button>
              </>
            )}
          </div>
          {secret && (
            <Alert tone="warning">
              <div className="grid w-full gap-2">
                <p>{t('webhook.secretOnce')}</p>
                <CopyField value={secret} />
              </div>
            </Alert>
          )}
          <div className="text-sm text-muted">
            <p className="font-medium text-ink">{t('webhook.verify')}</p>
            <p className="mt-1">{t('webhook.verifyText')}</p>
            <pre className="mt-2 overflow-x-auto rounded-lg bg-slate-900 p-3 font-mono text-xs text-slate-100">{'X-WebCard-Timestamp: <unix seconds>\nX-WebCard-Signature: sha256=<hex(HMAC-SHA256(secret, timestamp + "." + body))>\nX-WebCard-Event: lead.created'}</pre>
          </div>
        </div>
      </Panel>
      <Panel title={t('webhook.deliveries')}>
        {res.data.deliveries.length === 0 ? (
          <p className="text-sm text-muted">{t('webhook.noDeliveries')}</p>
        ) : (
          <Table>
            <thead>
              <tr>
                <th>{t('webhook.event')}</th>
                <th>{t('webhook.status')}</th>
                <th>{t('leads.date')}</th>
              </tr>
            </thead>
            <tbody>
              {res.data.deliveries.map((d, i) => (
                <tr key={i}>
                  <td className="font-mono text-xs">{d.event}</td>
                  <td>
                    <Badge tone={!d.error && d.status_code < 400 ? 'success' : 'danger'}>{d.error ? t('webhook.error') : d.status_code}</Badge>
                    {d.error && <p className="mt-1 max-w-xs truncate text-xs text-muted" title={d.error}>{d.error}</p>}
                  </td>
                  <td className="whitespace-nowrap text-xs">{formatDate(d.created_at, i18n.language, true)} · {d.duration_ms} ms</td>
                </tr>
              ))}
            </tbody>
          </Table>
        )}
      </Panel>
    </div>
  )
}

function OrgSettings({ org, onSaved }: { org: Organization; onSaved: () => Promise<void> }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [name, setName] = useState(org.name)
  const [busy, setBusy] = useState(false)
  return (
    <Panel title={t('org.settings')}>
      <div className="grid max-w-md gap-4">
        <Input label={t('org.name')} value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
        <div>
          <Button
            loading={busy}
            disabled={!name.trim() || name === org.name}
            onClick={async () => {
              setBusy(true)
              try {
                await api.put(`/orgs/${org.id}`, { name: name.trim() })
                await onSaved()
                toast(t('common.saved'))
              } catch (e) {
                toast(errMsg(e), 'danger')
              } finally {
                setBusy(false)
              }
            }}
          >
            {t('common.save')}
          </Button>
        </div>
      </div>
    </Panel>
  )
}
