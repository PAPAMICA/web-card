import { useTranslation } from 'react-i18next'
import { LinkButton } from '../components/ui'
import { useDocumentTitle } from '../lib/hooks'
import { useSitePath } from '../lib/site'

export function NotFound({ inApp }: { inApp?: boolean }) {
  const { t } = useTranslation()
  const sp = useSitePath()
  useDocumentTitle(t('notFound.title') + ' · WebCard')
  return (
    <div className="mx-auto flex max-w-xl flex-col items-center px-4 py-24 text-center">
      <p className="font-display text-6xl font-semibold text-brand-600">404</p>
      <h1 className="mt-4 text-2xl font-semibold">{t('notFound.title')}</h1>
      <p className="mt-2 text-muted">{t('notFound.text')}</p>
      <LinkButton to={inApp ? '/app' : sp('/')} className="mt-8">
        {inApp ? t('notFound.backApp') : t('notFound.backHome')}
      </LinkButton>
    </div>
  )
}
