import { useEffect, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconMail, Logo } from '../components/icons'
import { Alert, Button, ErrorBox, Input, LinkButton } from '../components/ui'
import { api } from '../lib/api'
import { useDocumentTitle } from '../lib/hooks'
import { useSitePath } from '../lib/site'

const ERRORS = ['token', 'expired', 'user', 'session', 'invite', 'rate']

export default function Login() {
  const { t, i18n } = useTranslation()
  const sp = useSitePath()
  const [params] = useSearchParams()
  useDocumentTitle(t('site.login.metaTitle'))
  const [email, setEmail] = useState('')
  const [busy, setBusy] = useState(false)
  const [sent, setSent] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [loggedIn, setLoggedIn] = useState(false)
  const code = params.get('error') ?? ''
  const next = params.get('next') ?? ''

  useEffect(() => {
    api
      .get('/me')
      .then(() => setLoggedIn(true))
      .catch(() => {})
  }, [])

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await api.post('/auth/magic-link', { email, lang: i18n.language, next })
      setSent(true)
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="hero-glow flex min-h-[calc(100vh-8rem)] items-center justify-center px-4 py-16">
      <div className="w-full max-w-md">
        <div className="panel p-8">
          <div className="flex flex-col items-center text-center">
            <Logo size={40} />
            <h1 className="mt-4 font-display text-2xl font-semibold">{t('site.login.title')}</h1>
            <p className="mt-2 text-sm text-muted">{t('site.login.subtitle')}</p>
          </div>
          {loggedIn && (
            <div className="mt-6">
              <Alert tone="success">
                <span>{t('site.login.already')}</span>
                <LinkButton to={next.startsWith('/admin') ? next : '/app'} size="sm">
                  {t('site.login.continue')}
                </LinkButton>
              </Alert>
            </div>
          )}
          {ERRORS.includes(code) && !sent && (
            <div className="mt-6">
              <Alert tone="warning">{t('site.login.errors.' + code)}</Alert>
            </div>
          )}
          {sent ? (
            <div className="mt-8 text-center">
              <span className="mx-auto grid size-12 place-items-center rounded-full bg-brand-100 text-brand-700">
                <IconMail />
              </span>
              <h2 className="mt-4 font-semibold">{t('site.login.sentTitle')}</h2>
              <p className="mt-2 text-sm text-muted">{t('site.login.sentText', { email })}</p>
              <Button variant="ghost" size="sm" className="mt-4" onClick={() => setSent(false)}>
                {t('site.login.another')}
              </Button>
            </div>
          ) : (
            <form className="mt-8 grid gap-4" onSubmit={submit}>
              <Input label={t('site.forms.email')} type="email" value={email} onChange={(e) => setEmail(e.target.value)} required autoComplete="email" autoFocus />
              <ErrorBox error={error} />
              <Button type="submit" loading={busy} size="lg">
                {t('site.login.submit')}
              </Button>
              <p className="text-center text-xs text-muted">{t('site.login.noPassword')}</p>
            </form>
          )}
        </div>
        <p className="mt-6 text-center text-sm text-muted">
          {t('site.login.noAccount')}{' '}
          <Link to={sp('/request-access')} className="font-medium text-brand-700 hover:underline">
            {t('site.nav.requestAccess')}
          </Link>
        </p>
      </div>
    </div>
  )
}
