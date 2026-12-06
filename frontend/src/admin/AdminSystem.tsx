import { useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { IconMail } from '../components/icons'
import { Alert, Badge, Button, ErrorBox, Input, Loading, PageHeader, Panel } from '../components/ui'
import { ApiError, api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import { formatBytes } from '../lib/site'

type System = Record<string, string | number | boolean | string[] | null>

export default function AdminSystem() {
  const { t, i18n } = useTranslation()
  const { me } = useAuth()
  useDocumentTitle(t('admin.nav.system') + ' · WebCard')
  const res = useAsync(() => api.get<System>('/admin/system'), [])
  const [to, setTo] = useState(me?.user.email ?? '')
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState<{ ok: boolean; text: string } | null>(null)

  async function test() {
    setBusy(true)
    setResult(null)
    try {
      await api.post('/admin/smtp-test', { to })
      setResult({ ok: true, text: t('admin.system.smtpOk', { to }) })
    } catch (e) {
      const msg = e instanceof ApiError ? (e.code === 'smtp_not_configured' ? t('errors.smtp_not_configured') : e.message) : t('errors.generic')
      setResult({ ok: false, text: msg })
    } finally {
      setBusy(false)
    }
  }

  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  const s = res.data
  const yes = (v: unknown) => (v ? <Badge tone="success">{t('admin.system.on')}</Badge> : <Badge>{t('admin.system.off')}</Badge>)
  const val = (k: string): string => {
    const v = s[k]
    if (Array.isArray(v)) return v.length ? v.join(', ') : '—'
    if (v === null || v === undefined || v === '') return '—'
    return String(v)
  }
  const rows: [string, ReactNode][] = [
    ['PUBLIC_BASE_URL', val('public_base_url')],
    ['SMTP', yes(s.smtp_configured)],
    ['SMTP_HOST / PORT', `${val('smtp_host')} : ${val('smtp_port')} (${val('smtp_tls')})`],
    ['SMTP_FROM', val('smtp_from')],
    ['NOTIFY_EMAIL', val('notify_email')],
    ['Apple Wallet', yes(s.apple_wallet)],
    ['Google Wallet', yes(s.google_wallet)],
    ['TRUSTED_PROXIES', val('trusted_proxies')],
    ['MAX_UPLOAD_BYTES', formatBytes(Number(s.max_upload_bytes) || 0, i18n.language)],
    ['MAX_CSV_IMPORT_ROWS', val('max_csv_import_rows')],
    ['RATE_LIMIT_AUTH_PER_MIN', val('rate_limit_auth')],
    ['RATE_LIMIT_FORMS_PER_HOUR', val('rate_limit_forms')],
    ['RATE_LIMIT_LEADS_PER_HOUR', val('rate_limit_leads')],
    ['SESSION_TTL', val('session_ttl')],
    ['MAGIC_LINK_TTL', val('magic_link_ttl')],
    ['INVITATION_TTL', val('invitation_ttl')],
    ['FRAME_ANCESTORS_EMBED', val('frame_ancestors_embed')],
    ['LEGACY_STATIC_ROOT', val('legacy_static_root')],
  ]
  return (
    <>
      <PageHeader title={t('admin.system.title')} description={t('admin.system.subtitle')} />
      <div className="grid gap-6 lg:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)]">
        <Panel title={t('admin.system.config')} description={t('admin.system.configHint')}>
          <dl className="grid grid-cols-[minmax(0,12rem)_1fr] gap-x-4 gap-y-2 text-sm">
            {rows.map(([k, v]) => (
              <div key={k} className="contents">
                <dt className="font-mono text-xs text-muted">{k}</dt>
                <dd className="break-all">{v}</dd>
              </div>
            ))}
          </dl>
        </Panel>
        <Panel title={t('admin.system.smtpTest')} description={t('admin.system.smtpTestHint')}>
          <div className="grid gap-3">
            <Input label={t('site.forms.email')} type="email" value={to} onChange={(e) => setTo(e.target.value)} />
            <div>
              <Button onClick={test} loading={busy} disabled={!to}>
                <IconMail size={16} />
                {t('admin.system.send')}
              </Button>
            </div>
            {result && <Alert tone={result.ok ? 'success' : 'danger'}>{result.text}</Alert>}
          </div>
        </Panel>
      </div>
    </>
  )
}
