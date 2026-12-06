import { useTranslation } from 'react-i18next'
import { CardView } from '../card/CardView'
import { DEMO_THEMES, demoCard } from '../card/demo'
import { LinkButton } from '../components/ui'
import { useDocumentTitle } from '../lib/hooks'
import { useSitePath } from '../lib/site'

export default function Themes() {
  const { t, i18n } = useTranslation()
  const sp = useSitePath()
  useDocumentTitle(t('site.themes.metaTitle'))
  return (
    <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
      <header className="max-w-3xl">
        <h1 className="font-display text-4xl font-semibold tracking-tight">{t('site.themes.title')}</h1>
        <p className="mt-4 text-lg text-muted">{t('site.themes.subtitle')}</p>
      </header>
      <div className="mt-12 grid gap-8 sm:grid-cols-2 lg:grid-cols-3">
        {DEMO_THEMES.map((th, i) => (
          <figure key={th.theme} className="flex flex-col">
            <div className="relative h-[34rem] overflow-hidden rounded-3xl bg-canvas p-4">
              <div className={th.theme === 'legacy' ? 'preview-frame h-full p-0' : 'thumb-scale'}>
                <CardView card={demoCard(i, i18n.language)} mode="thumb" />
              </div>
            </div>
            <figcaption className="mt-4">
              <h2 className="font-semibold">{t(`themes.${th.theme}.name`)}</h2>
              <p className="mt-1 text-sm text-muted">{t(`themes.${th.theme}.description`)}</p>
            </figcaption>
          </figure>
        ))}
      </div>
      <div className="mt-14 rounded-2xl border border-line bg-canvas p-6">
        <h2 className="font-semibold">{t('site.themes.customTitle')}</h2>
        <p className="mt-2 text-sm text-muted">{t('site.themes.customText')}</p>
        <LinkButton to={sp('/request-access')} className="mt-4">
          {t('site.nav.requestAccess')}
        </LinkButton>
      </div>
    </div>
  )
}
