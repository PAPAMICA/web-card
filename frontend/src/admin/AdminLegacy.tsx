import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconExternal, IconX } from '../components/icons'
import { Alert, Badge, Button, ErrorBox, Loading, Modal, PageHeader, Panel, Select, Table, useErrorMessage, useToast } from '../components/ui'
import { api } from '../lib/api'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import type { LegacyConvertPreview, LegacyStatus, Organization, User } from '../lib/types'

function Ok({ v }: { v: boolean }) {
  return v ? <IconCheck size={16} className="text-emerald-600" /> : <IconX size={16} className="text-red-600" />
}

export default function AdminLegacy() {
  const { t } = useTranslation()
  useDocumentTitle(t('admin.nav.legacy') + ' · WebCard')
  const toast = useToast()
  const errMsg = useErrorMessage()
  const res = useAsync(() => api.get<{ cards: LegacyStatus[]; static_files: Record<string, boolean> }>('/admin/legacy'), [])
  const orgs = useAsync(() => api.get<Organization[]>('/admin/orgs'), [])
  const users = useAsync(() => api.get<User[]>('/admin/users'), [])
  const [assign, setAssign] = useState<LegacyStatus | null>(null)
  const [convert, setConvert] = useState<LegacyStatus | null>(null)
  const [revert, setRevert] = useState<LegacyStatus | null>(null)
  const [orgId, setOrgId] = useState('')
  const [ownerId, setOwnerId] = useState('')
  const [busy, setBusy] = useState(false)
  const preview = useAsync(
    () => (convert ? api.post<LegacyConvertPreview>(`/admin/legacy/${convert.id}/convert-preview`) : Promise.reject()),
    [convert?.id],
  )

  if (res.loading && !res.data) return <Loading />
  if (!res.data) return <ErrorBox error={res.error} onRetry={res.reload} />
  const cards = res.data.cards ?? []
  const static_files = res.data.static_files ?? {}
  const problems = cards.filter((c) => !c.converted && (!c.live || (c.has_original_vcard && !c.original_readable) || !c.avatar_ok)).length

  async function saveAssign() {
    if (!assign || !orgId) return
    setBusy(true)
    try {
      await api.patch(`/admin/legacy/${assign.id}`, {
        organization_id: orgId,
        owner_user_id: ownerId || null,
      })
      toast(t('common.saved'))
      setAssign(null)
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  async function doConvert() {
    if (!convert) return
    setBusy(true)
    try {
      await api.post(`/admin/legacy/${convert.id}/convert`, {})
      toast(t('common.saved'))
      setConvert(null)
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  async function doRevert() {
    if (!revert) return
    setBusy(true)
    try {
      await api.post(`/admin/legacy/${revert.id}/revert`)
      toast(t('common.saved'))
      setRevert(null)
      res.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  function openAssign(c: LegacyStatus) {
    setAssign(c)
    setOrgId(c.organization_id)
    setOwnerId(c.owner_user_id ?? '')
  }

  return (
    <>
      <PageHeader title={t('admin.legacy.title')} description={t('admin.legacy.subtitle')} />
      {problems > 0 ? <Alert tone="warning">{t('admin.legacy.problems', { count: problems })}</Alert> : cards.length > 0 && <Alert tone="success">{t('admin.legacy.allGood', { count: cards.length })}</Alert>}
      <Panel className="mt-4" title={t('admin.legacy.cards')}>
        {cards.length === 0 ? (
          <p className="text-sm text-muted">{t('admin.legacy.none')}</p>
        ) : (
          <Table>
            <thead>
              <tr>
                <th>{t('leads.card')}</th>
                <th>{t('admin.legacy.org')}</th>
                <th>{t('admin.legacy.live')}</th>
                <th className="hidden md:table-cell">{t('admin.legacy.vcard')}</th>
                <th className="hidden lg:table-cell">{t('admin.legacy.content')}</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {cards.map((c) => (
                <tr key={c.id}>
                  <td>
                    <Link to={`/admin/cards/${c.id}`} className="font-medium hover:underline">
                      {c.name || '—'}
                    </Link>
                    <p className="font-mono text-[11px] text-muted">{c.public_id}</p>
                    {c.converted ? <Badge tone="info">{t('admin.legacy.converted')}</Badge> : null}
                  </td>
                  <td className="text-sm">
                    <p>{c.organization}</p>
                    {c.owner_email ? <p className="text-xs text-muted">{c.owner_email}</p> : null}
                  </td>
                  <td>
                    <Ok v={c.live} />
                  </td>
                  <td className="hidden md:table-cell">
                    {c.has_original_vcard ? (
                      c.original_readable ? (
                        <Badge tone={c.vcard_pristine ? 'success' : 'info'}>{c.vcard_pristine ? t('settings.pristine') : t('settings.regenerated')}</Badge>
                      ) : (
                        <Badge tone="danger">{t('admin.legacy.unreadable')}</Badge>
                      )
                    ) : (
                      <Badge>{t('admin.legacy.generated')}</Badge>
                    )}
                  </td>
                  <td className="hidden text-xs lg:table-cell">
                    {t('admin.legacy.counts', { phones: c.phones, emails: c.emails, addresses: c.addresses })}
                    {c.has_note && ' · NOTE'}
                  </td>
                  <td className="text-right">
                    <div className="flex flex-wrap justify-end gap-1">
                      <Button variant="secondary" size="sm" onClick={() => openAssign(c)}>
                        {t('admin.legacy.assign')}
                      </Button>
                      {!c.converted ? (
                        <Button size="sm" onClick={() => setConvert(c)}>
                          {t('admin.legacy.convert')}
                        </Button>
                      ) : (
                        <Button variant="secondary" size="sm" onClick={() => setRevert(c)}>
                          {t('admin.legacy.revert')}
                        </Button>
                      )}
                      <a className="icon-btn" href={c.url} target="_blank" rel="noopener noreferrer" aria-label={t('workspace.viewPublic')}>
                        <IconExternal size={16} />
                      </a>
                    </div>
                  </td>
                </tr>
              ))}
            </tbody>
          </Table>
        )}
      </Panel>
      <Panel className="mt-4" title={t('admin.legacy.static')} description={t('admin.legacy.staticHint')}>
        <ul className="grid gap-2">
          {Object.entries(static_files).map(([f, ok]) => (
            <li key={f} className="flex items-center gap-2 text-sm">
              <Ok v={ok} />
              <a className="font-mono hover:underline" href={`/${f}`} target="_blank" rel="noopener noreferrer">
                /{f}
              </a>
              {!ok && <span className="text-xs text-red-700">{t('admin.legacy.missing')}</span>}
            </li>
          ))}
        </ul>
      </Panel>

      <Modal
        open={assign !== null}
        onClose={() => setAssign(null)}
        title={t('admin.legacy.assign')}
        footer={
          <>
            <Button variant="secondary" onClick={() => setAssign(null)}>
              {t('common.cancel')}
            </Button>
            <Button loading={busy} disabled={!orgId} onClick={saveAssign}>
              {t('admin.legacy.assign')}
            </Button>
          </>
        }
      >
        {assign ? (
          <div className="grid gap-3">
            <p className="text-sm font-medium">{assign.name || assign.public_id}</p>
            <Select
              label={t('admin.legacy.org')}
              value={orgId}
              onChange={(e) => setOrgId(e.target.value)}
              options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))}
            />
            <Select
              label={t('admin.legacy.owner')}
              value={ownerId}
              onChange={(e) => setOwnerId(e.target.value)}
              options={[{ value: '', label: t('admin.legacy.ownerNone') }, ...(users.data ?? []).map((u) => ({ value: u.id, label: u.display_name || u.email }))]}
            />
          </div>
        ) : null}
      </Modal>

      <Modal
        open={convert !== null}
        onClose={() => setConvert(null)}
        title={t('admin.legacy.convertTitle')}
        footer={
          <>
            <Button variant="secondary" onClick={() => setConvert(null)}>
              {t('common.cancel')}
            </Button>
            <Button loading={busy} disabled={preview.loading || !preview.data} onClick={doConvert}>
              {t('admin.legacy.confirmConvert')}
            </Button>
          </>
        }
      >
        {convert ? (
          <div className="grid gap-3">
            <Alert tone="info">{t('admin.legacy.convertHint')}</Alert>
            <p className="text-sm font-medium">{convert.name || convert.public_id}</p>
            <h3 className="text-sm font-semibold">{t('admin.legacy.preview')}</h3>
            {preview.loading && !preview.data ? (
              <p className="text-sm text-muted">{t('admin.legacy.previewLoad')}</p>
            ) : preview.error ? (
              <ErrorBox error={preview.error} onRetry={preview.reload} />
            ) : preview.data ? (
              <>
                {((preview.data.warnings ?? []).length > 0 || (preview.data.unmapped_keys ?? []).length > 0) && (
                  <Alert tone="warning">
                    {(preview.data.warnings ?? []).join(' · ')}
                    {(preview.data.unmapped_keys ?? []).length > 0
                      ? ` (${t('admin.legacy.warnUnmapped')}: ${(preview.data.unmapped_keys ?? []).join(', ')})`
                      : ''}
                  </Alert>
                )}
                <div className="max-h-64 overflow-auto rounded-md border border-line">
                  <Table>
                    <thead>
                      <tr>
                        <th>{t('admin.legacy.mappingSource')}</th>
                        <th>{t('admin.legacy.mappingTarget')}</th>
                        <th className="hidden sm:table-cell">{t('admin.legacy.mappingValue')}</th>
                      </tr>
                    </thead>
                    <tbody>
                      {(preview.data.rows ?? []).map((row, i) => (
                        <tr key={`${row.source}-${i}`}>
                          <td className="font-mono text-xs">{row.source}</td>
                          <td className="font-mono text-xs">
                            {row.target}
                            {row.warn ? <Badge tone="warning">{row.warn_note || '!'}</Badge> : null}
                          </td>
                          <td className="hidden truncate text-xs sm:table-cell">{row.value}</td>
                        </tr>
                      ))}
                    </tbody>
                  </Table>
                </div>
              </>
            ) : null}
          </div>
        ) : null}
      </Modal>

      <Modal
        open={revert !== null}
        onClose={() => setRevert(null)}
        title={t('admin.legacy.revertTitle')}
        footer={
          <>
            <Button variant="secondary" onClick={() => setRevert(null)}>
              {t('common.cancel')}
            </Button>
            <Button loading={busy} variant="danger" onClick={doRevert}>
              {t('admin.legacy.confirmRevert')}
            </Button>
          </>
        }
      >
        {revert ? (
          <div className="grid gap-3">
            <Alert tone="warning">{t('admin.legacy.revertHint')}</Alert>
            <p className="text-sm font-medium">{revert.name || revert.public_id}</p>
            {revert.converted_card_url ? (
              <p className="text-xs text-muted">
                {t('admin.legacy.v2Card')}: {revert.converted_card_url}
              </p>
            ) : null}
          </div>
        ) : null}
      </Modal>
    </>
  )
}