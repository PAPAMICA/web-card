import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconLock } from '../components/icons'
import { Button, ErrorBox, Input, Select, Textarea } from '../components/ui'
import { api } from '../lib/api'
import { useDocumentTitle } from '../lib/hooks'
import { useSite } from '../lib/site'
import { ConsentCheckbox, Honeypot } from './Contact'

export default function RequestAccess() {
  const { t, i18n } = useTranslation()
  const site = useSite()
  const company = site?.legal.company || 'Genevois Informatique'
  useDocumentTitle(t('site.access.metaTitle'))
  const [f, setF] = useState({ name: '', email: '', company: '', phone: '', team_size: '1', message: '' })
  const [consent, setConsent] = useState(false)
  const [hp, setHp] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<unknown>(null)
  const [done, setDone] = useState(false)
  const set = (k: keyof typeof f) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>) => setF((x) => ({ ...x, [k]: e.target.value }))

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    setBusy(true)
    setError(null)
    try {
      await api.post('/site/access-request', { ...f, consent, website: hp, lang: i18n.language })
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
        <h1 className="font-display text-4xl font-semibold tracking-tight">{t('site.access.title')}</h1>
        <p className="mt-4 text-muted">{t('site.access.subtitle', { company })}</p>
        <ol className="mt-8 grid gap-4 text-sm">
          {(['s1', 's2', 's3'] as const).map((k, i) => (
            <li key={k} className="flex gap-3">
              <span className="grid size-7 shrink-0 place-items-center rounded-full bg-brand-100 font-semibold text-brand-700">{i + 1}</span>
              <span className="pt-1">{t('site.access.' + k, { company })}</span>
            </li>
          ))}
        </ol>
        <p className="mt-8 flex items-center gap-2 text-xs text-muted">
          <IconLock size={14} />
          {t('site.access.privacy')}
        </p>
      </div>
      <div className="lg:col-span-3">
        {done ? (
          <div className="panel text-center">
            <span className="mx-auto grid size-12 place-items-center rounded-full bg-green-100 text-green-700">
              <IconCheck />
            </span>
            <h2 className="mt-4 text-lg font-semibold">{t('site.access.doneTitle')}</h2>
            <p className="mt-2 text-sm text-muted">{t('site.access.doneText')}</p>
          </div>
        ) : (
          <form className="panel grid gap-4" onSubmit={submit}>
            <div className="grid gap-4 sm:grid-cols-2">
              <Input label={t('site.forms.name')} value={f.name} onChange={set('name')} required maxLength={120} autoComplete="name" />
              <Input label={t('site.forms.workEmail')} type="email" value={f.email} onChange={set('email')} required maxLength={254} autoComplete="email" />
              <Input label={t('site.forms.company')} value={f.company} onChange={set('company')} required maxLength={160} autoComplete="organization" />
              <Input label={t('site.forms.phone')} type="tel" value={f.phone} onChange={set('phone')} maxLength={40} autoComplete="tel" />
            </div>
            <Select
              label={t('site.forms.teamSize')}
              value={f.team_size}
              onChange={set('team_size')}
              options={['1', '2-5', '6-20', '21-50', '50+'].map((v) => ({ value: v, label: t('site.forms.teamSizes.' + v) }))}
            />
            <Textarea label={t('site.forms.needs')} value={f.message} onChange={set('message')} rows={4} maxLength={3000} />
            <Honeypot value={hp} onChange={setHp} />
            <ConsentCheckbox checked={consent} onChange={setConsent} />
            <ErrorBox error={error} />
            <div>
              <Button type="submit" loading={busy} disabled={!consent}>
                {t('site.access.submit')}
              </Button>
            </div>
          </form>
        )}
      </div>
    </div>
  )
}
