import { useEffect, useState } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  IconArchive,
  IconArrowLeft,
  IconBuilding,
  IconCard,
  IconChart,
  IconHistory,
  IconHome,
  IconInbox,
  IconLogout,
  IconMail,
  IconMenu,
  IconMessage,
  IconPalette,
  IconSearch,
  IconServer,
  IconShield,
  IconUser,
  IconUsers,
  IconX,
  Logo,
} from '../components/icons'
import { cx } from '../components/ui'
import { setLang, type Lang } from '../i18n'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import type { ContactSummary, GlobalStats } from '../lib/types'

export default function AppLayout({ admin }: { admin?: boolean }) {
  const { t, i18n } = useTranslation()
  const { me, org, setOrgId, logout } = useAuth()
  const loc = useLocation()
  const [open, setOpen] = useState(false)
  const [pending, setPending] = useState<{ requests: number; messages: number }>({ requests: 0, messages: 0 })
  const [contactsNav, setContactsNav] = useState<ContactSummary>({ total: 0, unseen: 0 })
  useEffect(() => setOpen(false), [loc.pathname])
  useEffect(() => {
    if (!me?.user.is_super_admin) return
    api
      .get<{ stats: GlobalStats }>('/admin/stats')
      .then((r) => setPending({ requests: r.stats.pending_access_requests, messages: r.stats.new_messages }))
      .catch(() => {})
  }, [me?.user.is_super_admin, loc.pathname])
  useEffect(() => {
    if (admin || !org?.id) return
    api
      .get<ContactSummary>(`/orgs/${org.id}/contacts/summary`)
      .then(setContactsNav)
      .catch(() => setContactsNav({ total: 0, unseen: 0 }))
  }, [admin, org?.id, loc.pathname])

  if (!me) return null
  const user = me.user
  const items = admin
    ? [
        { to: '/admin', end: true, label: t('admin.nav.overview'), icon: IconChart },
        { to: '/admin/requests', label: t('admin.nav.requests'), icon: IconInbox, badge: pending.requests },
        { to: '/admin/messages', label: t('admin.nav.messages'), icon: IconMessage, badge: pending.messages },
        { to: '/admin/users', label: t('admin.nav.users'), icon: IconUsers },
        { to: '/admin/organizations', label: t('admin.nav.organizations'), icon: IconBuilding },
        { to: '/admin/themes', label: t('admin.nav.themes'), icon: IconPalette },
        { to: '/admin/cards', label: t('admin.nav.cards'), icon: IconCard },
        { to: '/admin/invitations', label: t('admin.nav.invitations'), icon: IconMail },
        { to: '/admin/legacy', label: t('admin.nav.legacy'), icon: IconArchive },
        { to: '/admin/audit', label: t('admin.nav.audit'), icon: IconHistory },
        { to: '/admin/system', label: t('admin.nav.system'), icon: IconServer },
      ]
    : [
        { to: '/app', end: true, label: t('app.nav.dashboard'), icon: IconHome },
        { to: '/app/cards', label: t('app.nav.cards'), icon: IconCard },
        { to: '/app/designs', label: t('app.nav.designs'), icon: IconPalette },
        {
          to: '/app/leads',
          label: t('app.nav.leads'),
          icon: IconInbox,
          contactBadge: contactsNav,
        },
        { to: '/app/analytics', label: t('app.nav.analytics'), icon: IconChart },
        { to: '/app/directory', label: t('app.nav.directory'), icon: IconSearch },
        { to: '/app/organization', label: t('app.nav.organization'), icon: IconBuilding },
        { to: '/app/account', label: t('app.nav.account'), icon: IconUser },
      ]

  const sidebar = (
    <div className="flex h-full flex-col">
      <div className="flex h-16 items-center gap-2.5 px-4">
        <Link to={admin ? '/admin' : '/app'} className="flex items-center gap-2.5">
          <Logo />
          <span className="font-display text-lg font-semibold">WebCard</span>
        </Link>
        {admin && <span className="badge badge-danger">{t('admin.badge')}</span>}
      </div>
      {!admin && me.organizations.length > 1 && (
        <div className="px-3 pb-2">
          <label className="sr-only" htmlFor="org-switch">
            {t('app.orgSwitch')}
          </label>
          <select id="org-switch" className="input select" value={org?.id ?? ''} onChange={(e) => setOrgId(e.target.value)}>
            {me.organizations.map((o) => (
              <option key={o.id} value={o.id}>
                {o.name}
              </option>
            ))}
          </select>
        </div>
      )}
      {!admin && me.organizations.length === 1 && org && <p className="truncate px-4 pb-2 text-xs font-medium text-muted">{org.name}</p>}
      <nav className="grid gap-0.5 px-3" aria-label={t('app.nav.label')}>
        {items.map((it) => (
          <NavLink key={it.to} to={it.to} end={it.end} className={({ isActive }) => cx('nav-link', isActive && 'active')}>
            <it.icon size={18} />
            <span className="flex-1">{it.label}</span>
            {'badge' in it && it.badge ? <span className="badge badge-danger">{it.badge}</span> : null}
            {'contactBadge' in it && it.contactBadge && it.contactBadge.total > 0 ? (
              <span className="flex items-center gap-1">
                <span className="badge badge-neutral">{it.contactBadge.total}</span>
                {it.contactBadge.unseen > 0 ? <span className="badge badge-new">{t('app.nav.contactsNew')}</span> : null}
              </span>
            ) : null}
          </NavLink>
        ))}
        {user.is_super_admin && (
          <>
            <div className="nav-section">{admin ? t('app.nav.userSpace') : t('app.nav.administration')}</div>
            {admin ? (
              <NavLink to="/app" className="nav-link">
                <IconArrowLeft size={18} />
                {t('app.nav.backToApp')}
              </NavLink>
            ) : (
              <NavLink to="/admin" className="nav-link">
                <IconShield size={18} />
                <span className="flex-1">{t('app.nav.admin')}</span>
                {pending.requests > 0 && <span className="badge badge-danger">{pending.requests}</span>}
              </NavLink>
            )}
          </>
        )}
      </nav>
      <div className="mt-auto border-t border-line p-3">
        <div className="flex items-center gap-3 px-1 py-2">
          <span className="avatar-chip grid size-9 shrink-0 place-items-center rounded-full text-sm font-semibold">{(user.display_name || user.email).charAt(0).toUpperCase()}</span>
          <div className="min-w-0 flex-1">
            <p className="truncate text-sm font-medium">{user.display_name || user.email}</p>
            {user.display_name && <p className="truncate text-xs text-muted">{user.email}</p>}
          </div>
        </div>
        <div className="mt-2 grid gap-2">
          <div className="flex flex-wrap items-center gap-1">
            {(['fr', 'en'] as Lang[]).map((l) => (
              <button
                key={l}
                type="button"
                className={cx('btn btn-sm', i18n.language === l ? 'btn-subtle' : 'btn-ghost')}
                onClick={() => {
                  setLang(l)
                  void api.put('/me', { display_name: user.display_name, locale: l, notify_lead_emails: user.notify_lead_emails }).catch(() => {})
                }}
              >
                {l.toUpperCase()}
              </button>
            ))}
          </div>
          <button type="button" className="btn btn-ghost btn-sm w-full justify-start" onClick={() => void logout()}>
            <IconLogout size={16} />
            {t('app.logout')}
          </button>
        </div>
      </div>
    </div>
  )

  return (
    <div className="min-h-screen bg-canvas">
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-64 border-r border-line bg-surface lg:block">{sidebar}</aside>
      <div className="sticky top-0 z-30 flex h-14 items-center justify-between border-b border-line bg-surface px-4 lg:hidden">
        <Link to={admin ? '/admin' : '/app'} className="flex items-center gap-2">
          <Logo size={24} />
          <span className="font-display font-semibold">WebCard</span>
        </Link>
        <button type="button" className="icon-btn" onClick={() => setOpen(true)} aria-label={t('site.nav.menu')}>
          <IconMenu />
        </button>
      </div>
      {open && (
        <div className="fixed inset-0 z-40 lg:hidden">
          <div className="absolute inset-0 bg-ink/40" onClick={() => setOpen(false)} />
          <aside className="absolute inset-y-0 left-0 w-72 bg-surface shadow-xl">
            <button type="button" className="icon-btn absolute right-2 top-3" onClick={() => setOpen(false)} aria-label={t('common.close')}>
              <IconX />
            </button>
            {sidebar}
          </aside>
        </div>
      )}
      <main className="lg:pl-64">
        <div className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:py-8">
          <Outlet />
        </div>
      </main>
    </div>
  )
}
