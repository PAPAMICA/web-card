import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconMail, IconPhone, IconPin } from '../components/icons'
import { Alert, Button, ErrorBox, Input, Textarea } from '../components/ui'
import { api } from '../lib/api'
import { useDocumentTitle } from '../lib/hooks'
import { useSite, useSitePath } from '../lib/site'

export function ConsentCheckbox({ checked, onChange }: { checked: boolean; onChange: (v: boolean) => void }) {
  const { t } = useTranslation()
  const sp = useSitePath()
  return (
    <label className="flex items-start gap-2 text-sm text-muted">
      <input type="checkbox" className="mt-1 accent-brand-600" checked={checked} onChange={(e) => onChange(e.target.checked)} required />
      <span>
        {t('site.forms.consent')}{' '}
        <Link to={sp('/legal/privacy')} className="text-brand-700 underline">
          {t('site.legal.privacy.title')}
        </Link>
      </span>
    </label>
  )
}

export function Honeypot({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  return <input className="wc-hp" tabIndex={-1} autoComplete="off" aria-hidden="true" name="website" value={value} onChange={(e) => onChange(e.target.value)} />
}

export default function Contact() {
  const { t, i18n } = useTranslation()
  const site = useSite()
  useDocumentTitle(t('site.contact.metaTitle'))
  const [f, setF] = useState({ name: '', email: '', subject: '', message: '' })
  const [consent, setConsent] = useState(false)
  const [hp, setHp] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [done, setDone] = useState(false)
  const set = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => setF((x) => ({ ...x, [k]: e.target.value }))

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await api.post('/site/contact', { ...f, consent, website: hp, lang: i18n.language })
      setDone(true)
    } catch (err) {
      setError(err)
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="mx-auto grid max-w-6xl gap-12 px-4 py-16 sm:px-6 lg:grid-cols-5">
      <div className="lg:col-span-2">
        <h1 className="font-display text-4xl font-semibold tracking-tight">{t('site.contact.title')}</h1>
        <p className="mt-4 text-muted">{t('site.contact.subtitle')}</p>
        {site && (
          <ul className="mt-8 grid gap-4 text-sm">
            {site.legal.company && <li className="font-semibold">{site.legal.company}</li>}
            {site.legal.address && (
              <li className="flex gap-3">
                <IconPin size={18} className="shrink-0 text-brand-600" />
                <span className="whitespace-pre-line">{site.legal.address}</span>
              </li>
            )}
            {site.legal.email && (
              <li className="flex gap-3">
                <IconMail size={18} className="shrink-0 text-brand-600" />
                <a href={'mailto:' + site.legal.email} className="hover:underline">
                  {site.legal.email}
                </a>
              </li>
            )}
            {site.legal.phone && (
              <li className="flex gap-3">
                <IconPhone size={18} className="shrink-0 text-brand-600" />
                <a href={'tel:' + site.legal.phone.replace(/[^\d+]/g, '')} className="hover:underline">
                  {site.legal.phone}
                </a>
              </li>
            )}
          </ul>
        )}
      </div>
      <div className="lg:col-span-3">
        {done ? (
          <div className="panel text-center">
            <span className="mx-auto grid size-12 place-items-center rounded-full bg-green-100 text-green-700">
              <IconCheck />
            </span>
            <h2 className="mt-4 text-lg font-semibold">{t('site.contact.doneTitle')}</h2>
            <p className="mt-2 text-sm text-muted">{t('site.contact.doneText')}</p>
          </div>
        ) : (
          <form className="panel grid gap-4" onSubmit={submit}>
            <div className="grid gap-4 sm:grid-cols-2">
              <Input label={t('site.forms.name')} value={f.name} onChange={set('name')} required maxLength={120} autoComplete="name" />
              <Input label={t('site.forms.email')} type="email" value={f.email} onChange={set('email')} required maxLength={254} autoComplete="email" />
            </div>
            <Input label={t('site.forms.subject')} value={f.subject} onChange={set('subject')} maxLength={200} />
            <Textarea label={t('site.forms.message')} value={f.message} onChange={set('message')} required rows={6} maxLength={5000} />
            <Honeypot value={hp} onChange={setHp} />
            <ConsentCheckbox checked={consent} onChange={setConsent} />
            <ErrorBox error={error} />
            <Alert tone="info">{t('site.contact.accessHint')}</Alert>
            <div>
              <Button type="submit" loading={busy} disabled={!consent}>
                {t('site.forms.send')}
              </Button>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
