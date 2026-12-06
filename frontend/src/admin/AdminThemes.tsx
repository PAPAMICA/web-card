import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconSearch } from '../components/icons'
import { Badge, Button, ErrorBox, Input, Loading, Modal, PageHeader, Select, Table, useConfirm, useErrorMessage, useToast } from '../components/ui'
import { api, qs } from '../lib/api'
import { useAsync, useDebounced, useDocumentTitle } from '../lib/hooks'
import type { Card, Design, Organization } from '../lib/types'
import { DesignSwatch } from '../app/designs/DesignBits'

type AdminDesign = Design & { organization_id: string; organization_name?: string }

export default function AdminThemes() {
  const { t } = useTranslation()
  useDocumentTitle(t('admin.nav.themes') + ' · WebCard')
  const [q, setQ] = useState('')
  const [orgId, setOrgId] = useState('')
  const dq = useDebounced(q, 250)
  const orgs = useAsync(() => api.get<Organization[]>('/admin/orgs'), [])
  const designs = useAsync(() => api.get<AdminDesign[]>(`/admin/designs${qs({ q: dq, org_id: orgId || undefined })}`), [dq, orgId])
  const [cloneOpen, setCloneOpen] = useState<AdminDesign | null>(null)
  const [moveOpen, setMoveOpen] = useState<AdminDesign | null>(null)
  const [applyOpen, setApplyOpen] = useState<AdminDesign | null>(null)

  const orgOptions = useMemo(
    () => [{ value: '', label: t('admin.themes.allOrgs') }, ...(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))],
    [orgs.data, t],
  )

  return (
    <>
      <PageHeader title={t('admin.themes.title')} description={t('admin.themes.subtitle')} />
      <div className="mb-4 flex flex-wrap items-end gap-3">
        <div className="relative min-w-[12rem] flex-1">
          <IconSearch size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
          <Input className="pl-9" placeholder={t('common.search')} aria-label={t('common.search')} value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <Select className="min-w-[14rem]" label={t('admin.themes.filterOrg')} value={orgId} onChange={(e) => setOrgId(e.target.value)} options={orgOptions} />
      </div>
      <ErrorBox error={designs.error} onRetry={designs.reload} />
      {designs.loading && !designs.data ? (
        <Loading />
      ) : (
        <Table>
          <thead>
            <tr>
              <th>{t('admin.themes.colName')}</th>
              <th>{t('admin.themes.colOrg')}</th>
              <th>{t('admin.themes.colLook')}</th>
              <th>{t('admin.themes.colCards')}</th>
              <th />
            </tr>
          </thead>
          <tbody>
            {(designs.data ?? []).length === 0 ? (
              <tr>
                <td colSpan={5} className="text-center text-muted">
                  {t('admin.themes.empty')}
                </td>
              </tr>
            ) : (
              (designs.data ?? []).map((d) => (
                <tr key={d.id}>
                  <td className="font-medium">{d.name}</td>
                  <td className="text-muted">{d.organization_name || '—'}</td>
                  <td>
                    <span className="flex items-center gap-2">
                      <DesignSwatch c1={d.color1} c2={d.color2} accent={d.accent_color} />
                      <Badge tone="neutral">{d.theme}</Badge>
                    </span>
                  </td>
                  <td>{d.card_count}</td>
                  <td>
                    <span className="flex flex-wrap justify-end gap-1">
                      <Button size="sm" variant="secondary" onClick={() => setCloneOpen(d)}>
                        {t('admin.themes.clone')}
                      </Button>
                      <Button size="sm" variant="secondary" onClick={() => setMoveOpen(d)}>
                        {t('admin.themes.move')}
                      </Button>
                      <Button size="sm" onClick={() => setApplyOpen(d)}>
                        {t('admin.themes.apply')}
                      </Button>
                    </span>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </Table>
      )}
      {cloneOpen && <CloneThemeModal design={cloneOpen} orgs={orgs.data ?? []} onClose={() => setCloneOpen(null)} onDone={() => designs.reload()} />}
      {moveOpen && <MoveThemeModal design={moveOpen} orgs={orgs.data ?? []} onClose={() => setMoveOpen(null)} onDone={() => designs.reload()} />}
      {applyOpen && <ApplyThemeModal design={applyOpen} onClose={() => setApplyOpen(null)} onDone={() => designs.reload()} />}
    </>
  )
}

function CloneThemeModal({ design, orgs, onClose, onDone }: { design: AdminDesign; orgs: Organization[]; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [target, setTarget] = useState(orgs.find((o) => o.id !== design.organization_id)?.id ?? '')
  const [busy, setBusy] = useState(false)
  async function submit() {
    if (!target) return
    setBusy(true)
    try {
      await api.post(`/admin/designs/${design.id}/clone`, { target_org_id: target })
      toast(t('admin.themes.cloned'))
      onDone()
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }
  return (
    <Modal
      open
      onClose={onClose}
      title={t('admin.themes.cloneTitle', { name: design.name })}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button loading={busy} disabled={!target} onClick={submit}>
            {t('admin.themes.cloneConfirm')}
          </Button>
        </>
      }
    >
      <Select
        label={t('admin.themes.targetOrg')}
        value={target}
        onChange={(e) => setTarget(e.target.value)}
        options={orgs.map((o) => ({ value: o.id, label: o.name }))}
      />
    </Modal>
  )
}

function MoveThemeModal({ design, orgs, onClose, onDone }: { design: AdminDesign; orgs: Organization[]; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const confirm = useConfirm()
  const [target, setTarget] = useState(orgs.find((o) => o.id !== design.organization_id)?.id ?? '')
  const [busy, setBusy] = useState(false)
  async function submit() {
    if (!target) return
    const ok = await confirm({ title: t('admin.themes.moveTitle', { name: design.name }), message: t('admin.themes.moveText'), confirm: t('admin.themes.moveConfirm') })
    if (!ok) return
    setBusy(true)
    try {
      await api.post(`/admin/designs/${design.id}/move`, { target_org_id: target })
      toast(t('admin.themes.moved'))
      onDone()
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }
  return (
    <Modal
      open
      onClose={onClose}
      title={t('admin.themes.moveTitle', { name: design.name })}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button loading={busy} disabled={!target} onClick={submit}>
            {t('admin.themes.moveConfirm')}
          </Button>
        </>
      }
    >
      <p className="mb-4 text-sm text-muted">{t('admin.themes.moveHint')}</p>
      <Select
        label={t('admin.themes.targetOrg')}
        value={target}
        onChange={(e) => setTarget(e.target.value)}
        options={orgs.filter((o) => o.id !== design.organization_id).map((o) => ({ value: o.id, label: o.name }))}
      />
    </Modal>
  )
}

function ApplyThemeModal({ design, onClose, onDone }: { design: AdminDesign; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const confirm = useConfirm()
  const [cardQ, setCardQ] = useState('')
  const [filterOrg, setFilterOrg] = useState('')
  const dq = useDebounced(cardQ, 250)
  const orgs = useAsync(() => api.get<Organization[]>('/admin/orgs'), [])
  const cards = useAsync(() => api.get<Card[]>(`/admin/cards${qs({ q: dq, org: filterOrg || undefined })}`), [dq, filterOrg])
  const [picked, setPicked] = useState<Set<string> | null>(null)
  const [busy, setBusy] = useState(false)
  const candidates = useMemo(() => (cards.data ?? []).filter((c) => !c.deleted_at && c.theme !== 'legacy'), [cards.data])
  const selected = picked ?? new Set<string>()
  const toggle = (id: string) => {
    const next = new Set(selected)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setPicked(next)
  }
  const selectAll = () => setPicked(new Set(candidates.map((c) => c.id)))
  async function submit() {
    const ids = [...selected]
    if (!ids.length) return
    const ok = await confirm({
      title: t('admin.themes.applyTitle', { name: design.name }),
      message: t('admin.themes.applyText', { count: ids.length }),
      confirm: t('admin.themes.applyConfirm', { count: ids.length }),
    })
    if (!ok) return
    setBusy(true)
    try {
      const res = await api.post<{ applied: number }>(`/admin/designs/${design.id}/apply`, { card_ids: ids })
      toast(t('admin.themes.appliedToast', { count: res.applied }))
      onDone()
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }
  const orgOptions = useMemo(
    () => [{ value: '', label: t('admin.themes.allOrgs') }, ...(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))],
    [orgs.data, t],
  )
  return (
    <Modal
      open
      onClose={onClose}
      wide
      title={t('admin.themes.applyTitle', { name: design.name })}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button loading={busy} disabled={selected.size === 0} onClick={submit}>
            {t('admin.themes.applyConfirm', { count: selected.size })}
          </Button>
        </>
      }
    >
      <p className="mb-3 text-sm text-muted">{t('admin.themes.applyHint')}</p>
      <div className="mb-3 grid gap-3 sm:grid-cols-2">
        <Input label={t('common.search')} value={cardQ} onChange={(e) => setCardQ(e.target.value)} />
        <Select label={t('admin.themes.filterOrg')} value={filterOrg} onChange={(e) => setFilterOrg(e.target.value)} options={orgOptions} />
      </div>
      <div className="mb-2 flex justify-end">
        <Button size="sm" variant="ghost" onClick={selectAll}>
          {t('admin.themes.selectAll')}
        </Button>
      </div>
      {cards.loading ? (
        <Loading />
      ) : (
        <ul className="grid max-h-64 gap-1 overflow-y-auto" role="listbox" aria-label={t('admin.themes.apply')}>
          {candidates.map((c) => (
            <li key={c.id}>
              <button
                type="button"
                role="option"
                aria-selected={selected.has(c.id)}
                className={'chip w-full justify-between' + (selected.has(c.id) ? ' chip-active' : '')}
                onClick={() => toggle(c.id)}
              >
                <span className="truncate">{c.label || c.public_id}</span>
                <span className="text-xs text-muted">{c.organization_name}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </Modal>
  )
}