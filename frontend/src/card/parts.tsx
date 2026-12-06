import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { cx } from '../components/ui'
import { networkIcon } from '../lib/card'
import { api } from '../lib/api'

export function SocialIcon({ name, size = 'md' }: { name: string; size?: 'sm' | 'md' | 'lg' }) {
  return <i className={cx('wcs', `wcs-${networkIcon(name)}`, `wcs-${size}`)} aria-hidden="true" />
}

export function track(publicId: string, type: 'link.click' | 'share' | 'contact.click' | 'qr.open', target: string, enabled: boolean) {
  if (!enabled) return
  void api.post(`/public/cards/${encodeURIComponent(publicId)}/events`, { type, target }).catch(() => {})
}

export function LeadForm({
  publicId,
  consentText,
  consentVersion,
  preview,
}: {
  publicId: string
  consentText: string
  consentVersion: string
  preview?: boolean
}) {
  const { t, i18n } = useTranslation()
  const [fields, setFields] = useState({ name: '', email: '', phone: '', company: '', message: '' })
  const [consent, setConsent] = useState(false)
  const [website, setWebsite] = useState('')
  const [state, setState] = useState<'idle' | 'sending' | 'done' | 'error'>('idle')
  const [error, setError] = useState('')

  async function submit(e: React.FormEvent) {
    e.preventDefault()
    if (preview) return
    if (!fields.email && !fields.phone) {
      setError(t('card.lead.contactRequired'))
      return
    }
    setState('sending')
    setError('')
    try {
      await api.post(`/public/cards/${encodeURIComponent(publicId)}/leads`, {
        fields,
        consent,
        consent_version: consentVersion,
        lang: i18n.language,
        website,
      })
      setState('done')
    } catch {
      setState('error')
      setError(t('card.lead.error'))
    }
  }

  if (state === 'done') {
    return <p className="wc-lead-done">{t('card.lead.thanks')}</p>
  }
  const set = (k: keyof typeof fields) => (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) => setFields((f) => ({ ...f, [k]: e.target.value }))
  return (
    <form className="wc-lead" onSubmit={submit}>
      <h3 className="wc-section-title">{t('card.lead.title')}</h3>
      <p className="wc-muted">{t('card.lead.intro')}</p>
      <input className="wc-input" placeholder={t('card.lead.name')} value={fields.name} onChange={set('name')} maxLength={120} autoComplete="name" />
      <input className="wc-input" type="email" placeholder={t('card.lead.email')} value={fields.email} onChange={set('email')} maxLength={254} autoComplete="email" />
      <input className="wc-input" type="tel" placeholder={t('card.lead.phone')} value={fields.phone} onChange={set('phone')} maxLength={40} autoComplete="tel" />
      <input className="wc-input" placeholder={t('card.lead.company')} value={fields.company} onChange={set('company')} maxLength={120} autoComplete="organization" />
      <textarea className="wc-input" rows={3} placeholder={t('card.lead.message')} value={fields.message} onChange={set('message')} maxLength={2000} />
      <input className="wc-hp" tabIndex={-1} autoComplete="off" aria-hidden="true" value={website} onChange={(e) => setWebsite(e.target.value)} name="website" />
      <label className="wc-consent">
        <input type="checkbox" checked={consent} onChange={(e) => setConsent(e.target.checked)} required />
        <span>{consentText}</span>
      </label>
      {error && <p className="wc-error">{error}</p>}
      <button type="submit" className="wc-btn wc-btn-primary" disabled={!consent || state === 'sending' || preview}>
        {t('card.lead.send')}
      </button>
    </form>
  )
}
