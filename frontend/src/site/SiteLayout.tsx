import { useLayoutEffect, useState } from 'react'
import { Link, NavLink, Outlet, useLocation } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconMenu, IconX, Logo } from '../components/icons'
import { cx, LinkButton } from '../components/ui'
import { setLang } from '../i18n'
import { useSite, useSitePath } from '../lib/site'

const SITE_PATHS = ['/', '/features', '/themes', '/faq', '/contact', '/request-access', '/legal/notice', '/legal/terms', '/legal/privacy', '/login']

function stripLang(path: string): string {
  if (path === '/en' || path === '/en/') return '/'
  return path.startsWith('/en/') ? path.slice(3) : path
}

export function SiteLayout() {
  const { t, i18n } = useTranslation()
  const loc = useLocation()
  const sp = useSitePath()
  const site = useSite()
  const [open, setOpen] = useState(false)
  const bare = stripLang(loc.pathname)
  const isSitePath = SITE_PATHS.includes(bare.replace(/\/$/, '') || '/')
  const urlLang = loc.pathname === '/en' || loc.pathname.startsWith('/en/') ? 'en' : 'fr'

  useLayoutEffect(() => {
    if (isSitePath && i18n.language !== urlLang) setLang(urlLang)
  }, [isSitePath, urlLang, i18n.language])

  useLayoutEffect(() => setOpen(false), [loc.pathname])

  const other = i18n.language === 'en' ? 'fr' : 'en'
  const otherPath = isSitePath ? (other === 'en' ? (bare === '/' ? '/en' : '/en' + bare) : bare) : loc.pathname
  const nav = [
    { to: '/features', label: t('site.nav.features') },
    { to: '/themes', label: t('site.nav.themes') },
    { to: '/faq', label: t('site.nav.faq') },
    { to: '/contact', label: t('site.nav.contact') },
  ]
  const company = site?.legal.company || 'Genevois Informatique'

  return (
    <div className="site-shell flex min-h-screen flex-col">
      <header className="site-header sticky top-0 z-40 border-b border-line/70 backdrop-blur">
        <div className="mx-auto flex h-16 max-w-6xl items-center justify-between gap-4 px-4 sm:px-6">
          <Link to={sp('/')} className="flex items-center gap-2.5" aria-label="WebCard">
            <Logo />
            <span className="flex flex-col leading-tight">
              <span className="font-display text-lg font-semibold">WebCard</span>
              <span className="hidden text-[11px] text-muted sm:block">{t('site.byCompany', { company })}</span>
            </span>
          </Link>
          <nav className="hidden items-center gap-1 md:flex" aria-label={t('site.nav.label')}>
            {nav.map((n) => (
              <NavLink key={n.to} to={sp(n.to)} className={({ isActive }) => cx('site-link', isActive && 'active')}>
                {n.label}
              </NavLink>
            ))}
          </nav>
          <div className="hidden items-center gap-2 md:flex">
            <Link
              to={otherPath}
              onClick={() => !isSitePath && setLang(other)}
              className="site-link uppercase"
              hrefLang={other}
              aria-label={t('site.switchLang')}
            >
              {other}
            </Link>
            <LinkButton to={sp('/login')} variant="ghost" size="sm">
              {t('site.nav.login')}
            </LinkButton>
            <LinkButton to={sp('/request-access')} size="sm">
              {t('site.nav.requestAccess')}
            </LinkButton>
          </div>
          <button type="button" className="icon-btn md:hidden" onClick={() => setOpen(!open)} aria-expanded={open} aria-label={t('site.nav.menu')}>
            {open ? <IconX /> : <IconMenu />}
          </button>
        </div>
        {open && (
          <div className="border-t border-line bg-surface px-4 py-3 md:hidden">
            <nav className="grid gap-1">
              {nav.map((n) => (
                <NavLink key={n.to} to={sp(n.to)} className="site-link">
                  {n.label}
                </NavLink>
              ))}
              <Link to={otherPath} onClick={() => !isSitePath && setLang(other)} className="site-link">
                {other === 'en' ? 'English' : 'Français'}
              </Link>
              <div className="mt-2 grid grid-cols-2 gap-2">
                <LinkButton to={sp('/login')} variant="secondary">
                  {t('site.nav.login')}
                </LinkButton>
                <LinkButton to={sp('/request-access')}>{t('site.nav.requestAccess')}</LinkButton>
              </div>
            </nav>
          </div>
        )}
      </header>
      <main className="flex-1">
        <Outlet />
      </main>
      <footer className="border-t border-line bg-canvas">
        <div className="mx-auto grid max-w-6xl gap-8 px-4 py-12 sm:px-6 md:grid-cols-4">
          <div className="md:col-span-2">
            <div className="flex items-center gap-2">
              <Logo />
              <span className="font-display text-lg font-semibold">WebCard</span>
            </div>
            <p className="mt-3 max-w-sm text-sm text-muted">{t('site.footer.pitch', { company })}</p>
          </div>
          <div>
            <h3 className="text-sm font-semibold">{t('site.footer.product')}</h3>
            <ul className="mt-3 grid gap-2 text-sm text-muted">
              {nav.map((n) => (
                <li key={n.to}>
                  <Link to={sp(n.to)} className="hover:text-ink">
                    {n.label}
                  </Link>
                </li>
              ))}
              <li>
                <Link to={sp('/request-access')} className="hover:text-ink">
                  {t('site.nav.requestAccess')}
                </Link>
              </li>
            </ul>
          </div>
          <div>
            <h3 className="text-sm font-semibold">{t('site.footer.legal')}</h3>
            <ul className="mt-3 grid gap-2 text-sm text-muted">
              <li>
                <Link to={sp('/legal/notice')} className="hover:text-ink">
                  {t('site.legal.notice.title')}
                </Link>
              </li>
              <li>
                <Link to={sp('/legal/terms')} className="hover:text-ink">
                  {t('site.legal.terms.title')}
                </Link>
              </li>
              <li>
                <Link to={sp('/legal/privacy')} className="hover:text-ink">
                  {t('site.legal.privacy.title')}
                </Link>
              </li>
            </ul>
          </div>
        </div>
        <div className="border-t border-line py-5 text-center text-xs text-muted">
          © {new Date().getFullYear()} {company} · {t('site.footer.rights')}
        </div>
      </footer>
    </div>
  )
}
