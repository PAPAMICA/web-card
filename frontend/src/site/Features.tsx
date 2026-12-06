import { useTranslation } from 'react-i18next'
import { IconCheck } from '../components/icons'
import { LinkButton } from '../components/ui'
import { useDocumentTitle } from '../lib/hooks'
import { useSitePath } from '../lib/site'
import { FEATURE_KEYS } from './Home'

export default function Features() {
  const { t } = useTranslation()
  const sp = useSitePath()
  useDocumentTitle(t('site.features.metaTitle'))
  return (
    <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <header className="max-w-3xl">
        <h1 className="font-display text-4xl font-semibold tracking-tight">{t('site.features.title')}</h1>
        <p className="mt-4 text-lg text-muted">{t('site.features.subtitle')}</p>
      </header>
      <div className="mt-12 grid gap-6 md:grid-cols-2">
        {FEATURE_KEYS.map(({ key, icon: Icon }) => (
          <article key={key} className="panel">
            <div className="flex items-center gap-3">
              <span className="stat-icon">
                <Icon size={18} />
              </span>
              <h2 className="text-lg font-semibold">{t(`site.features.items.${key}.title`)}</h2>
            </div>
            <p className="mt-3 text-sm text-muted">{t(`site.features.items.${key}.long`)}</p>
            <ul className="mt-4 grid gap-2 text-sm">
              {(['b1', 'b2', 'b3'] as const).map((b) => (
                <li key={b} className="flex gap-2">
                  <IconCheck size={16} className="mt-0.5 shrink-0 text-brand-600" />
                  <span>{t(`site.features.items.${key}.${b}`)}</span>
                </li>
              ))}
            </ul>
          </article>
        ))}
      </div>
      <div className="mt-14 flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-line bg-canvas p-6">
        <p className="font-medium">{t('site.features.cta')}</p>
        <LinkButton to={sp('/request-access')}>{t('site.nav.requestAccess')}</LinkButton>
      </div>
    </div>
  )
}
