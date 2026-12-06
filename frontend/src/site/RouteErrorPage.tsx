import { isRouteErrorResponse, useLocation, useRouteError } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { Button, LinkButton } from '../components/ui'
import { useDocumentTitle } from '../lib/hooks'
import { useSitePath } from '../lib/site'

export function RouteErrorPage() {
  const error = useRouteError()
  const { t } = useTranslation()
  const { pathname } = useLocation()
  const sp = useSitePath()
  useDocumentTitle(t('routeError.title') + ' · WebCard')

  const inAdmin = pathname.startsWith('/admin')
  const inApp = pathname.startsWith('/app') || inAdmin
  const backTo = inAdmin ? '/admin' : inApp ? '/app' : sp('/')

  const detail =
    import.meta.env.DEV && isRouteErrorResponse(error)
      ? `${error.status} ${error.statusText}`
      : import.meta.env.DEV && error instanceof Error
        ? error.message
        : ''

  return (
    <div className="mx-auto flex min-h-[50vh] max-w-xl flex-col items-center justify-center px-4 py-24 text-center">
      <p className="font-display text-6xl font-semibold text-brand-600" aria-hidden>
        !
      </p>
      <h1 className="mt-4 text-2xl font-semibold">{t('routeError.title')}</h1>
      <p className="mt-2 text-muted">{t('routeError.text')}</p>
      {detail ? <p className="mt-4 max-w-full break-words font-mono text-xs text-muted">{detail}</p> : null}
      <div className="mt-8 flex flex-wrap justify-center gap-3">
        <LinkButton to={backTo}>{t('routeError.back')}</LinkButton>
        <Button variant="secondary" type="button" onClick={() => window.location.reload()}>
          {t('routeError.reload')}
        </Button>
      </div>
    </div>
  )
}