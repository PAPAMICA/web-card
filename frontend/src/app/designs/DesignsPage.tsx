import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconEdit, IconPalette, IconTrash } from '../../components/icons'
import { Badge, Button, ColorField, EmptyState, ErrorBox, Loading, Modal, PageHeader, Panel, Segmented, Select, Input, useConfirm, useErrorMessage, useToast } from '../../components/ui'
import { api } from '../../lib/api'
import { FONTS, THEMES } from '../../lib/card'
import { useAsync, useDocumentTitle } from '../../lib/hooks'
import type { Design } from '../../lib/types'
import { ContrastBadge } from '../editor/PalettePanel'
import { ApplyDesignModal } from './ApplyDesignModal'
import { DesignSwatch } from './DesignBits'

export default function DesignsPage() {
  const { t } = useTranslation()
  useDocumentTitle(t('designs.title'))
  const confirm = useConfirm()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const list = useAsync(() => api.get<Design[]>('/designs'), [])
  const [editing, setEditing] = useState<Design | null>(null)
  const [applying, setApplying] = useState<Design | null>(null)

  async function remove(d: Design) {
    if (!(await confirm({ title: t('designs.deleteTitle', { name: d.name }), message: t('designs.deleteHint'), danger: true, confirm: t('common.remove') }))) return
    try {
      await api.del(`/designs/${d.id}`)
      list.reload()
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  return (
    <div>
      <PageHeader title={t('designs.title')} description={t('designs.description')} />
      {list.loading ? (
        <Loading />
      ) : list.error ? (
        <ErrorBox error={list.error} onRetry={list.reload} />
      ) : !list.data?.length ? (
        <EmptyState icon={<IconPalette size={28} />} title={t('designs.emptyTitle')} description={t('designs.emptyHint')} />
      ) : (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-3">
          {list.data.map((d) => (
            <Panel key={d.id}>
              <div className="flex items-start gap-3">
                <DesignSwatch c1={d.color1} c2={d.color2} accent={d.accent_color} />
                <div className="min-w-0 flex-1">
                  <p className="truncate font-semibold">{d.name}</p>
                  <p className="text-xs text-muted">
                    {t('themes.' + d.theme + '.name')} · {FONTS.find((f) => f.id === d.font_family)?.label ?? d.font_family}
                  </p>
                  <div className="mt-2 flex flex-wrap gap-1">
                    <Badge tone={d.card_count ? 'brand' : 'neutral'}>{t('designs.linkedCount', { count: d.card_count })}</Badge>
                    {d.include_logo && <Badge>{t('designs.withLogo')}</Badge>}
                    {d.include_banner && <Badge>{t('designs.withBanner')}</Badge>}
                  </div>
                </div>
                {d.logo && <img src={d.logo} alt="" className="design-logo" />}
              </div>
              <div className="mt-4 flex flex-wrap gap-2">
                <Button size="sm" onClick={() => setApplying(d)}>
                  {t('designs.applyToCards')}
                </Button>
                <Button size="sm" variant="secondary" onClick={() => setEditing(d)}>
                  <IconEdit size={14} />
                  {t('common.edit')}
                </Button>
                <Button size="sm" variant="ghost" onClick={() => remove(d)} aria-label={t('common.remove')}>
                  <IconTrash size={14} />
                </Button>
              </div>
            </Panel>
          ))}
        </div>
      )}
      {editing && <EditDesignModal design={editing} onClose={() => setEditing(null)} onSaved={list.reload} />}
      {applying && <ApplyDesignModal open design={applying} onClose={() => setApplying(null)} onDone={list.reload} />}
    </div>
  )
}

function EditDesignModal({ design, onClose, onSaved }: { design: Design; onClose: () => void; onSaved: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [d, setD] = useState(design)
  const [busy, setBusy] = useState(false)
  const set = <K extends keyof Design>(k: K, v: Design[K]) => setD((x) => ({ ...x, [k]: v }))

  async function save() {
    setBusy(true)
    try {
      await api.put(`/designs/${d.id}`, {
        name: d.name,
        theme: d.theme,
        color_mode: d.color_mode,
        color1: d.color1,
        color2: d.color2,
        accent_color: d.accent_color,
        font_family: d.font_family,
        include_logo: d.include_logo,
        include_banner: d.include_banner,
      })
      toast(t('designs.savedToast', { count: design.card_count }))
      onSaved()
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
      title={t('designs.editTitle')}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={save} loading={busy}>
            {t('common.save')}
          </Button>
        </>
      }
    >
      <div className="grid gap-4">
        {design.card_count > 0 && <p className="text-sm text-muted">{t('designs.propagateHint', { count: design.card_count })}</p>}
        <Input label={t('designs.name')} value={d.name} maxLength={60} onChange={(e) => set('name', e.target.value)} />
        <Select label={t('editor.theme')} value={d.theme} onChange={(e) => set('theme', e.target.value)} options={THEMES.map((id) => ({ value: id, label: t('themes.' + id + '.name') }))} />
        <div className="grid gap-3 sm:grid-cols-3">
          <ColorField label={t('editor.color1')} value={d.color1} onChange={(v) => set('color1', v)} />
          <ColorField label={t('editor.color2')} value={d.color2} onChange={(v) => set('color2', v)} />
          <ColorField label={t('editor.accent')} value={d.accent_color || d.color1} onChange={(v) => set('accent_color', v)} />
        </div>
        <span className="flex flex-wrap items-center gap-2 text-xs text-muted">
          {t('palette.whiteOnPrimary')} <ContrastBadge fg="#ffffff" bg={d.color1} />
        </span>
        <Segmented
          label={t('editor.colorMode')}
          value={d.color_mode}
          onChange={(v) => set('color_mode', v)}
          items={[
            { id: 'light', label: t('editor.modes.light') },
            { id: 'dark', label: t('editor.modes.dark') },
            { id: 'auto', label: t('editor.modes.auto') },
          ]}
        />
        <Select label={t('editor.font')} value={d.font_family} onChange={(e) => set('font_family', e.target.value)} options={FONTS.map((f) => ({ value: f.id, label: f.id === 'system' ? t('editor.systemFont') : f.label }))} />
      </div>
    </Modal>
  )
}
