import { useTranslation } from 'react-i18next'
import { LinkButton } from '../components/ui'
import { useDocumentTitle } from '../lib/hooks'
import { useSite, useSitePath } from '../lib/site'

export const FAQ_KEYS = ['who', 'price', 'access', 'apps', 'nfc', 'wallet', 'privacy', 'leads', 'team', 'legacy', 'leave', 'support'] as const

export default function Faq() {
  const { t } = useTranslation()
  const sp = useSitePath()
  const site = useSite()
  const company = site?.legal.company || 'Genevois Informatique'
  useDocumentTitle(t('site.faq.metaTitle'))
  return (
    <div className="mx-auto max-w-3xl px-4 py-16 sm:px-6">
      <h1 className="font-display text-4xl font-semibold tracking-tight">{t('site.faq.title')}</h1>
      <p className="mt-4 text-lg text-muted">{t('site.faq.subtitle')}</p>
      <div className="mt-10 divide-y divide-line rounded-2xl border border-line bg-surface">
        {FAQ_KEYS.map((k) => (
          <details key={k} className="group px-5 py-4">
            <summary className="flex cursor-pointer list-none items-center justify-between gap-4 font-medium">
              {t(`site.faq.items.${k}.q`, { company })}
              <span className="text-muted transition group-open:rotate-45">+</span>
            </summary>
            <p className="mt-3 text-sm leading-relaxed text-muted">{t(`site.faq.items.${k}.a`, { company })}</p>
          </details>
        ))}
      </div>
      <div className="mt-10 text-center">
        <p className="text-muted">{t('site.faq.more')}</p>
        <LinkButton to={sp('/contact')} variant="secondary" className="mt-3">
          {t('site.nav.contact')}
        </LinkButton>
      </div>
    </div>
  )
}
