import { useState } from 'react'
import { readStoredUiTheme, setUiTheme, type UiTheme } from '../lib/uiTheme'
import { useTranslation } from 'react-i18next'
import { IconDownload, IconLogout, IconMonitor } from '../components/icons'
import { Badge, Button, ErrorBox, Input, Loading, PageHeader, Panel, Segmented, Select, Table, useConfirm, useErrorMessage, useToast } from '../components/ui'
import { setLang, type Lang } from '../i18n'
import { api } from '../lib/api'
import { useAuth } from '../lib/auth'
import { downloadBlob, useAsync, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { Session } from '../lib/types'

function deviceName(ua: string): string {
  if (!ua) return '—'
  const os = /iPhone|iPad/.test(ua) ? 'iOS' : /Android/.test(ua) ? 'Android' : /Mac OS X/.test(ua) ? 'macOS' : /Windows/.test(ua) ? 'Windows' : /Linux/.test(ua) ? 'Linux' : ''
  const br = /Edg\//.test(ua) ? 'Edge' : /Firefox\//.test(ua) ? 'Firefox' : /Chrome\//.test(ua) ? 'Chrome' : /Safari\//.test(ua) ? 'Safari' : ''
  return [br, os].filter(Boolean).join(' · ') || ua.slice(0, 60)
}

export default function Account() {
  const { t, i18n } = useTranslation()
  const { me, refresh, logout } = useAuth()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  useDocumentTitle(t('app.nav.account') + ' · WebCard')
  const [name, setName] = useState(me?.user.display_name ?? '')
  const [locale, setLocale] = useState<Lang>((me?.user.locale as Lang) || 'fr')
  const [notifyLeads, setNotifyLeads] = useState(me?.user.notify_lead_emails !== false)
  const [uiTheme, setUiThemeState] = useState<UiTheme>(readStoredUiTheme)
  const [busy, setBusy] = useState(false)
  const sessions = useAsync(() => api.get<Session[]>('/me/sessions'), [])

  if (!me) return null

  async function save() {
    setBusy(true)
    try {
      await api.put('/me', { display_name: name, locale, notify_lead_emails: notifyLeads })
      setLang(locale)
      await refresh()
      toast(t('common.saved'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  async function exportData() {
    try {
      const data = await api.get<unknown>('/me/export')
      downloadBlob(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }), 'webcard-export.json')
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  return (
    <>
      <PageHeader title={t('account.title')} description={t('account.subtitle')} />
      <div className="grid gap-6 lg:grid-cols-2">
        <Panel title={t('account.profile')}>
          <div className="grid gap-4">
            <Input label={t('account.email')} value={me.user.email} disabled hint={t('account.emailHint')} />
            <Input label={t('account.name')} value={name} maxLength={120} onChange={(e) => setName(e.target.value)} />
            <Select
              label={t('account.language')}
              value={locale}
              onChange={(e) => setLocale(e.target.value as Lang)}
              options={[
                { value: 'fr', label: 'Français' },
                { value: 'en', label: 'English' },
              ]}
            />
            <label className="flex cursor-pointer items-start gap-3 rounded-lg border border-line p-3">
              <input type="checkbox" className="mt-1 accent-brand-600" checked={notifyLeads} onChange={(e) => setNotifyLeads(e.target.checked)} />
              <span>
                <span className="block text-sm font-medium">{t('account.notifyLeads')}</span>
                <span className="mt-0.5 block text-xs text-muted">{t('account.notifyLeadsHint')}</span>
              </span>
            </label>
            <div className="field">
              <span className="field-label">{t('account.theme')}</span>
              <p className="field-hint">{t('account.themeHint')}</p>
              <Segmented
                value={uiTheme}
                onChange={(v) => {
                  setUiThemeState(v)
                  setUiTheme(v)
                }}
                items={[
                  { id: 'light', label: t('editor.modes.light') },
                  { id: 'dark', label: t('editor.modes.dark') },
                  { id: 'system', label: t('editor.modes.auto') },
                ]}
              />
            </div>
            <div>
              <Button onClick={save} loading={busy}>
                {t('common.save')}
              </Button>
            </div>
          </div>
        </Panel>
        <Panel title={t('account.organizations')}>
          {me.organizations.length === 0 ? (
            <p className="text-sm text-muted">{t('cards.noOrgText')}</p>
          ) : (
            <ul className="divide-y divide-line">
              {me.organizations.map((o) => (
                <li key={o.id} className="flex items-center justify-between gap-3 py-2.5">
                  <span className="truncate text-sm font-medium">{o.name}</span>
                  <Badge tone="brand">{t('roles.' + (o.role ?? 'member'))}</Badge>
                </li>
              ))}
            </ul>
          )}
          <h3 className="mt-6 text-sm font-semibold">{t('account.data')}</h3>
          <p className="mt-1 text-sm text-muted">{t('account.dataHint')}</p>
          <Button className="mt-3" variant="secondary" size="sm" onClick={exportData}>
            <IconDownload size={16} />
            {t('account.export')}
          </Button>
        </Panel>
      </div>
      <Panel
        className="mt-6"
        title={t('account.sessions')}
        description={t('account.sessionsHint')}
        actions={
          <Button
            variant="secondary"
            size="sm"
            onClick={async () => {
              if (!(await confirm({ title: t('account.logoutOthers'), message: t('account.logoutOthersText') }))) return
              try {
                await api.post('/me/logout-others')
                sessions.reload()
                toast(t('account.loggedOutOthers'))
              } catch (e) {
                toast(errMsg(e), 'danger')
              }
            }}
          >
            {t('account.logoutOthers')}
          </Button>
        }
      >
        <ErrorBox error={sessions.error} onRetry={sessions.reload} />
        {sessions.loading && !sessions.data ? (
          <Loading />
        ) : (
          <Table>
            <thead>
              <tr>
                <th>{t('account.device')}</th>
                <th className="hidden sm:table-cell">IP</th>
                <th>{t('account.since')}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {(sessions.data ?? []).map((s) => (
                <tr key={s.id}>
                  <td>
                    <span className="inline-flex items-center gap-2">
                      <IconMonitor size={16} className="text-muted" />
                      {deviceName(s.user_agent)}
                      {s.current && <Badge tone="success">{t('account.current')}</Badge>}
                    </span>
                  </td>
                  <td className="hidden font-mono text-xs sm:table-cell">{s.ip || '—'}</td>
                  <td className="whitespace-nowrap">{formatDate(s.created_at, i18n.language, true)}</td>
                  <td className="text-right">
                    {s.current ? (
                      <Button variant="ghost" size="sm" onClick={() => void logout()}>
                        <IconLogout size={16} />
                        {t('app.logout')}
                      </Button>
                    ) : (
                      <Button
                        variant="ghost"
                        size="sm"
                        onClick={async () => {
                          try {
                            await api.del(`/me/sessions/${s.id}`)
                            sessions.reload()
                          } catch (e) {
                            toast(errMsg(e), 'danger')
                          }
                        }}
                      >
                        {t('account.revoke')}
                      </Button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </Table>
        )}
      </Panel>
    </>
  )
}
