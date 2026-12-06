import { useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { useDocumentTitle } from '../lib/hooks'
import { useSite } from '../lib/site'
import { NotFound } from './NotFound'

const SECTIONS: Record<string, string[]> = {
  notice: ['publisher', 'hosting', 'ip', 'liability'],
  terms: ['object', 'access', 'account', 'content', 'use', 'availability', 'data', 'end', 'law'],
  privacy: ['controller', 'data', 'purposes', 'basis', 'retention', 'recipients', 'security', 'rights', 'cookies', 'contact'],
}

export default function Legal() {
  const { page = '' } = useParams()
  const { t } = useTranslation()
  const site = useSite()
  const sections = SECTIONS[page]
  useDocumentTitle(sections ? t(`site.legal.${page}.title`) + ' · WebCard' : 'WebCard')
  if (!sections) return <NotFound />
  const l = site?.legal
  const vars = {
    company: l?.company || 'Genevois Informatique',
    address: l?.address || '—',
    email: l?.email || '—',
    phone: l?.phone || '—',
    registry: l?.registry || '—',
    director: l?.director || '—',
    host: l?.host || '—',
  }
  return (
    <div className="mx-auto max-w-3xl px-4 py-16 sm:px-6">
      <h1 className="font-display text-4xl font-semibold tracking-tight">{t(`site.legal.${page}.title`)}</h1>
      <p className="mt-3 text-sm text-muted">{t('site.legal.updated')}</p>
      <div className="prose-legal mt-8">
        {page === 'notice' && (
          <dl className="grid gap-3 rounded-2xl border border-line bg-canvas p-5 text-sm sm:grid-cols-[10rem_1fr]">
            {(['company', 'address', 'registry', 'director', 'email', 'phone', 'host'] as const).map((k) => (
              <div key={k} className="contents">
                <dt className="font-semibold">{t('site.legal.fields.' + k)}</dt>
                <dd className="whitespace-pre-line text-muted">{vars[k]}</dd>
              </div>
            ))}
          </dl>
        )}
        {sections.map((s) => (
          <section key={s}>
            <h2>{t(`site.legal.${page}.${s}.h`, vars)}</h2>
            <p className="whitespace-pre-line">{t(`site.legal.${page}.${s}.p`, vars)}</p>
          </section>
        ))}
      </div>
    </div>
  )
}
