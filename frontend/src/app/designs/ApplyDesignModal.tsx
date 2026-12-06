import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconArrowRight } from '../../components/icons'
import { Alert, Button, Input, Loading, Modal, Toggle, useErrorMessage, useToast } from '../../components/ui'
import { api } from '../../lib/api'
import { useAsync } from '../../lib/hooks'
import type { Card, Design } from '../../lib/types'
import { MiniCard, lookOf, type Look } from './DesignBits'

type Props = {
  open: boolean
  onClose: () => void
  /** Existing design to apply, or a source card whose design becomes a new shared design. */
  design?: Design
  source?: Card
  onDone: (applied: number) => void
}

export function ApplyDesignModal({ open, onClose, design, source, onDone }: Props) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const cards = useAsync(() => (open ? api.get<Card[]>('/cards') : Promise.resolve([] as Card[])), [open])
  const [name, setName] = useState(() => (source ? t('designs.defaultName', { name: source.label || '' }).trim() : ''))
  const [withLogo, setWithLogo] = useState(Boolean(source?.assets.logo))
  const [withBanner, setWithBanner] = useState(false)
  const [picked, setPicked] = useState<Set<string> | null>(null)
  const [busy, setBusy] = useState(false)

  const candidates = useMemo(() => (cards.data ?? []).filter((c) => !c.deleted_at && c.id !== source?.id && c.theme !== 'legacy'), [cards.data, source])
  const selected = picked ?? new Set(candidates.map((c) => c.id))
  const toggle = (id: string) => {
    const next = new Set(selected)
    if (next.has(id)) next.delete(id)
    else next.add(id)
    setPicked(next)
  }

  const look: Look = design
    ? { theme: design.theme, color1: design.color1, color2: design.color2, accent_color: design.accent_color, font_family: design.font_family, logo: design.include_logo ? design.logo : undefined, banner: design.include_banner ? design.banner : undefined }
    : source
      ? { ...lookOf(source), logo: withLogo ? source.assets.logo : undefined, banner: withBanner ? source.assets.banner : undefined }
      : { theme: 'modern', color1: '#1d4ed8', color2: '#0ea5e9', font_family: 'system' }

  async function submit() {
    setBusy(true)
    try {
      let d = design
      if (!d && source) {
        d = await api.post<Design>('/designs', { from_card_id: source.id, name: name || t('designs.untitled'), include_logo: withLogo, include_banner: withBanner })
      }
      if (!d) return
      const ids = [...(source ? [source.id] : []), ...selected]
      const res = await api.post<{ applied: number }>(`/designs/${d.id}/apply`, { card_ids: ids })
      toast(t('designs.appliedToast', { count: res.applied }))
      onDone(res.applied)
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  const count = selected.size + (source ? 1 : 0)
  return (
    <Modal
      open={open}
      onClose={onClose}
      wide
      title={design ? t('designs.applyTitle', { name: design.name }) : t('designs.shareTitle')}
      footer={
        <>
          <Button variant="ghost" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={submit} loading={busy} disabled={count === 0}>
            {t('designs.applyConfirm', { count })}
          </Button>
        </>
      }
    >
      <div className="grid gap-4">
        <p className="text-sm text-muted">{t('designs.applyHint')}</p>
        {source && (
          <div className="grid gap-3 sm:grid-cols-2">
            <Input label={t('designs.name')} value={name} maxLength={60} onChange={(e) => setName(e.target.value)} />
            <div className="grid">
              {source.assets.logo && <Toggle label={t('designs.includeLogo')} checked={withLogo} onChange={setWithLogo} />}
              {source.assets.banner && <Toggle label={t('designs.includeBanner')} checked={withBanner} onChange={setWithBanner} />}
            </div>
          </div>
        )}
        {cards.loading ? (
          <Loading />
        ) : candidates.length === 0 ? (
          <Alert tone="info">{source ? t('designs.noOtherCards') : t('designs.noCards')}</Alert>
        ) : (
          <>
            <div className="flex items-center justify-between text-sm">
              <span className="font-medium">{t('designs.pickCards', { count: selected.size })}</span>
              <span className="flex gap-2">
                <Button variant="ghost" size="sm" onClick={() => setPicked(new Set(candidates.map((c) => c.id)))}>
                  {t('designs.all')}
                </Button>
                <Button variant="ghost" size="sm" onClick={() => setPicked(new Set())}>
                  {t('designs.none')}
                </Button>
              </span>
            </div>
            <ul className="grid max-h-[50vh] gap-2 overflow-y-auto">
              {candidates.map((c) => (
                <li key={c.id}>
                  <label className="apply-row">
                    <input type="checkbox" checked={selected.has(c.id)} onChange={() => toggle(c.id)} className="accent-brand-600" />
                    <MiniCard card={c} look={lookOf(c)} />
                    <IconArrowRight size={16} className="shrink-0 text-muted" />
                    <MiniCard card={c} look={selected.has(c.id) ? look : lookOf(c)} className={selected.has(c.id) ? '' : 'opacity-50'} />
                    <span className="min-w-0 flex-1 text-sm">
                      <span className="block truncate font-medium">{c.label || c.public_id}</span>
                      <span className="block truncate text-xs text-muted">{c.design_name ? t('designs.linkedTo', { name: c.design_name }) : t('designs.independent')}</span>
                    </span>
                  </label>
                </li>
              ))}
            </ul>
          </>
        )}
        <p className="text-xs text-muted">{t('designs.unselectedStay')}</p>
      </div>
    </Modal>
  )
}
