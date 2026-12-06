import { useTranslation } from 'react-i18next'
import { CardView } from '../card/CardView'
import { demoCard } from '../card/demo'
import { IconArrowRight, IconChart, IconCheck, IconInbox, IconNfc, IconPalette, IconQr, IconShield, IconSignature, IconUsers, IconWallet } from '../components/icons'
import { LinkButton } from '../components/ui'
import { useSite, useSitePath } from '../lib/site'

export const FEATURE_KEYS = [
  { key: 'editor', icon: IconPalette },
  { key: 'qr', icon: IconQr },
  { key: 'signature', icon: IconSignature },
  { key: 'wallet', icon: IconWallet },
  { key: 'nfc', icon: IconNfc },
  { key: 'leads', icon: IconInbox },
  { key: 'analytics', icon: IconChart },
  { key: 'teams', icon: IconUsers },
  { key: 'privacy', icon: IconShield },
] as const

export function Home() {
  const { t, i18n } = useTranslation()
  const sp = useSitePath()
  const site = useSite()
  const company = site?.legal.company || 'Genevois Informatique'
  return (
    <>
      <section className="hero-glow relative overflow-hidden">
        <div className="mx-auto grid max-w-6xl items-center gap-12 px-4 py-16 sm:px-6 lg:grid-cols-2 lg:py-24">
          <div>
            <span className="badge badge-brand">{t('site.home.badge', { company })}</span>
            <h1 className="mt-5 font-display text-4xl font-semibold tracking-tight text-ink sm:text-5xl">{t('site.home.title')}</h1>
            <p className="mt-5 max-w-xl text-lg text-muted">{t('site.home.subtitle')}</p>
            <div className="mt-8 flex flex-wrap gap-3">
              <LinkButton to={sp('/request-access')} size="lg">
                {t('site.home.ctaPrimary')}
                <IconArrowRight size={18} />
              </LinkButton>
              <LinkButton to={sp('/features')} size="lg" variant="secondary">
                {t('site.home.ctaSecondary')}
              </LinkButton>
            </div>
            <ul className="mt-8 grid gap-2 text-sm text-muted sm:grid-cols-2">
              {(['free', 'invite', 'hosted', 'support'] as const).map((k) => (
                <li key={k} className="flex items-center gap-2">
                  <span className="grid size-5 place-items-center rounded-full bg-brand-100 text-brand-700">
                    <IconCheck size={14} />
                  </span>
                  {t('site.home.points.' + k, { company })}
                </li>
              ))}
            </ul>
          </div>
          <div className="relative mx-auto w-full max-w-sm">
            <div className="absolute -inset-6 -z-10 rounded-[2.5rem] bg-gradient-to-br from-brand-200/60 to-cyan-100/60 blur-2xl" />
            <CardView card={demoCard(0, i18n.language)} mode="thumb" />
          </div>
        </div>
      </section>

      <section className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
        <div className="max-w-2xl">
          <h2 className="font-display text-3xl font-semibold tracking-tight">{t('site.home.featuresTitle')}</h2>
          <p className="mt-3 text-muted">{t('site.home.featuresSubtitle')}</p>
        </div>
        <div className="mt-10 grid gap-5 sm:grid-cols-2 lg:grid-cols-3">
          {FEATURE_KEYS.map(({ key, icon: Icon }) => (
            <div key={key} className="panel">
              <span className="stat-icon">
                <Icon size={18} />
              </span>
              <h3 className="mt-4 font-semibold">{t(`site.features.items.${key}.title`)}</h3>
              <p className="mt-1.5 text-sm text-muted">{t(`site.features.items.${key}.short`)}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="bg-canvas">
        <div className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
          <h2 className="font-display text-3xl font-semibold tracking-tight">{t('site.home.stepsTitle')}</h2>
          <ol className="mt-10 grid gap-5 md:grid-cols-3">
            {(['request', 'invite', 'share'] as const).map((k, i) => (
              <li key={k} className="panel">
                <span className="font-display text-3xl font-semibold text-brand-600">{i + 1}</span>
                <h3 className="mt-2 font-semibold">{t(`site.home.steps.${k}.title`)}</h3>
                <p className="mt-1.5 text-sm text-muted">{t(`site.home.steps.${k}.text`, { company })}</p>
              </li>
            ))}
          </ol>
        </div>
      </section>

      <section className="mx-auto max-w-6xl px-4 py-16 sm:px-6">
        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="max-w-2xl">
            <h2 className="font-display text-3xl font-semibold tracking-tight">{t('site.home.themesTitle')}</h2>
            <p className="mt-3 text-muted">{t('site.home.themesSubtitle')}</p>
          </div>
          <LinkButton to={sp('/themes')} variant="secondary">
            {t('site.home.themesCta')}
            <IconArrowRight size={16} />
          </LinkButton>
        </div>
        <div className="mt-10 grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {[1, 2, 4].map((i) => (
            <div key={i} className="overflow-hidden rounded-3xl bg-canvas p-4">
              <div className="thumb-scale">
                <CardView card={demoCard(i, i18n.language)} mode="thumb" />
              </div>
            </div>
          ))}
        </div>
      </section>

      <section className="px-4 pb-20 sm:px-6">
        <div className="mx-auto max-w-6xl rounded-3xl bg-gradient-to-br from-brand-700 to-cyan-600 px-6 py-12 text-center text-white sm:px-12">
          <h2 className="font-display text-3xl font-semibold tracking-tight">{t('site.home.finalTitle')}</h2>
          <p className="mx-auto mt-3 max-w-2xl text-white/85">{t('site.home.finalText', { company })}</p>
          <div className="mt-8 flex flex-wrap justify-center gap-3">
            <LinkButton to={sp('/request-access')} size="lg" variant="secondary">
              {t('site.home.ctaPrimary')}
            </LinkButton>
            <LinkButton to={sp('/contact')} size="lg" variant="ghost" className="text-white hover:bg-white/10">
              {t('site.nav.contact')}
            </LinkButton>
          </div>
        </div>
      </section>
    </>
  )
}
