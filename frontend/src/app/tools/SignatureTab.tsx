import { useEffect, useMemo, useRef, useState, type ChangeEvent, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconChevronDown, IconChevronUp, IconCode, IconCopy, IconDownload, IconPlus, IconTrash } from '../../components/icons'
import { AButton, Button, ColorField, Field, Input, Panel, Segmented, Select, Tabs, Textarea, Toggle, cx, useErrorMessage, useToast } from '../../components/ui'
import { api, qs } from '../../lib/api'
import { str } from '../../lib/card'
import { copyText, useDebounced } from '../../lib/hooks'
import type { Card } from '../../lib/types'
import {
  LAYOUT_LOGO,
  MAX_ENTRIES,
  MAX_PHONES,
  PHONE_KINDS,
  SIG_FONTS,
  SIG_LAYOUTS,
  SIG_TOGGLES,
  canSwapPhotoLogo,
  cardEmails,
  cardPhones,
  cardSocials,
  cardWebsites,
  encodeCfg,
  loadSig,
  move,
  sigConfig,
  sigDefaults,
  supportsMediaButtonPosition,
  type LogoPos,
  type PhoneKind,
  type PhotoPos,
  type SigEntry,
  type SigLayout,
  type SigOptions,
  type SigPhone,
  type SigSocial,
  type SigToggle,
} from './signatureOptions'
import './signature.css'

type ExportClient = 'gmail' | 'outlook_web' | 'outlook_desktop' | 'apple_mac' | 'apple_ios' | 'ios_mail' | 'thunderbird' | 'html'

function Range({ label, value, min, max, onChange }: { label: ReactNode; value: number; min: number; max: number; onChange: (v: number) => void }) {
  return (
    <Field label={label}>
      <input type="range" min={min} max={max} value={value} onChange={(e) => onChange(Number(e.target.value))} className="w-full accent-brand-600" />
    </Field>
  )
}

/**
 * Shows the signature document at its natural size: the frame grows to the
 * content height (no inner scroll) and only scrolls sideways on narrow screens.
 * The document runs no script; allow-same-origin only lets us measure it.
 */
export function AutoFrame({ src, title }: { src: string; title: string }) {
  const ref = useRef<HTMLIFrameElement>(null)
  const [size, setSize] = useState<{ h: number; w?: number }>({ h: 160 })
  useEffect(() => {
    const el = ref.current
    if (!el) return
    let ro: ResizeObserver | undefined
    const measure = () => {
      const doc = el.contentDocument
      if (!doc?.documentElement) return
      const h = Math.ceil(doc.documentElement.scrollHeight)
      const w = Math.ceil(doc.documentElement.scrollWidth)
      setSize({ h: Math.max(h, 60), w: w > el.parentElement!.clientWidth ? w : undefined })
    }
    const onLoad = () => {
      measure()
      const doc = el.contentDocument
      if (!doc?.body) return
      doc.querySelectorAll('img').forEach((img) => img.addEventListener('load', measure))
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(measure)
        ro.observe(doc.body)
      }
    }
    el.addEventListener('load', onLoad)
    return () => {
      el.removeEventListener('load', onLoad)
      ro?.disconnect()
    }
  }, [src])
  return (
    <iframe
      ref={ref}
      src={src}
      title={title}
      height={size.h}
      width={size.w ?? '100%'}
      scrolling="no"
      sandbox="allow-same-origin allow-popups allow-popups-to-escape-sandbox"
      data-testid="signature-preview"
    />
  )
}

function Group({ title, children, open }: { title: ReactNode; children: ReactNode; open?: boolean }) {
  return (
    <details className="opt-group" open={open}>
      <summary>{title}</summary>
      <div className="grid gap-4 pt-3">{children}</div>
    </details>
  )
}

/** Wireframe of each layout, drawn with theme colours. */
function LayoutThumb({ layout }: { layout: SigLayout }) {
  const a = 'sig-thumb-accent'
  const i = 'sig-thumb-ink'
  const m = 'sig-thumb-muted'
  const contacts = (x: number, y: number, w = 30) => (
    <>
      <rect className={m} x={x} y={y} width={w} height={2.5} rx={1} />
      <rect className={m} x={x} y={y + 6} width={w - 6} height={2.5} rx={1} />
      <rect className={m} x={x} y={y + 12} width={w - 2} height={2.5} rx={1} />
    </>
  )
  let body: ReactNode
  switch (layout) {
    case 'corporate':
      body = (
        <>
          <circle className={m} cx={16} cy={24} r={9} />
          <rect className={a} x={31} y={10} width={1.5} height={36} />
          <rect className={i} x={38} y={11} width={40} height={5} rx={1} />
          <rect className={m} x={38} y={19} width={28} height={3} rx={1} />
          {contacts(38, 28, 44)}
          <rect className={a} x={8} y={38} width={18} height={5} rx={1} />
        </>
      )
      break
    case 'split':
      body = (
        <>
          <circle className={m} cx={14} cy={20} r={7} />
          <rect className={i} x={6} y={31} width={36} height={5} rx={1} />
          <rect className={m} x={6} y={39} width={26} height={3} rx={1} />
          <rect className={a} x={50} y={10} width={1.5} height={36} />
          {contacts(58, 14, 46)}
          <rect className={a} x={58} y={36} width={20} height={5} rx={1} />
        </>
      )
      break
    case 'modern':
      body = (
        <>
          <rect className={a} x={8} y={8} width={22} height={6} rx={1} />
          <rect className={i} x={8} y={20} width={44} height={5} rx={1} />
          <rect className={m} x={8} y={28} width={30} height={3} rx={1} />
          <rect className={a} x={8} y={35} width={12} height={1.5} />
          <rect className={m} x={8} y={41} width={26} height={2.5} rx={1} />
          <rect className={m} x={38} y={41} width={26} height={2.5} rx={1} />
          <rect className={m} x={68} y={41} width={26} height={2.5} rx={1} />
        </>
      )
      break
    case 'executive':
      body = (
        <>
          <rect className={a} x={6} y={8} width={3} height={40} />
          <rect className={i} x={16} y={10} width={46} height={6} rx={1} />
          <rect className={a} x={16} y={19} width={30} height={3} rx={1} />
          {contacts(16, 28, 44)}
          <rect className={m} x={84} y={10} width={1} height={36} />
          <rect className={i} x={92} y={22} width={20} height={8} rx={1} />
        </>
      )
      break
    case 'compact':
      body = (
        <>
          <circle className={m} cx={14} cy={28} r={7} />
          <rect className={i} x={27} y={21} width={30} height={5} rx={1} />
          <rect className={m} x={60} y={22} width={26} height={3} rx={1} />
          <rect className={m} x={27} y={31} width={22} height={2.5} rx={1} />
          <rect className={m} x={53} y={31} width={22} height={2.5} rx={1} />
          <rect className={m} x={79} y={31} width={22} height={2.5} rx={1} />
        </>
      )
      break
    case 'centered':
      body = (
        <>
          <circle className={m} cx={60} cy={13} r={7} />
          <rect className={i} x={38} y={24} width={44} height={5} rx={1} />
          <rect className={m} x={45} y={32} width={30} height={3} rx={1} />
          <rect className={a} x={54} y={38} width={12} height={1.5} />
          <rect className={m} x={30} y={44} width={60} height={2.5} rx={1} />
        </>
      )
      break
  }
  return (
    <svg viewBox="0 0 120 56" className="sig-thumb" aria-hidden="true">
      {body}
    </svg>
  )
}

function RowActions({ i, n, onMove, onRemove, label }: { i: number; n: number; onMove: (d: number) => void; onRemove?: () => void; label: string }) {
  const { t } = useTranslation()
  return (
    <div className="sig-row-actions">
      <button type="button" className="sig-icon-btn" onClick={() => onMove(-1)} disabled={i === 0} aria-label={t('signature.moveUp', { item: label })} title={t('signature.moveUp', { item: label })}>
        <IconChevronUp size={15} />
      </button>
      <button type="button" className="sig-icon-btn" onClick={() => onMove(1)} disabled={i === n - 1} aria-label={t('signature.moveDown', { item: label })} title={t('signature.moveDown', { item: label })}>
        <IconChevronDown size={15} />
      </button>
      {onRemove && (
        <button type="button" className="sig-icon-btn sig-icon-danger" onClick={onRemove} aria-label={t('signature.remove', { item: label })} title={t('signature.remove', { item: label })}>
          <IconTrash size={15} />
        </button>
      )}
    </div>
  )
}

function SyncNote({ custom, onReset }: { custom: boolean; onReset: () => void }) {
  const { t } = useTranslation()
  if (!custom) return <p className="text-xs text-muted">{t('signature.synced')}</p>
  return (
    <button type="button" className="sig-link-btn" onClick={onReset}>
      {t('signature.resync')}
    </button>
  )
}

function PhoneList({ list, onChange }: { list: SigPhone[]; onChange: (l: SigPhone[]) => void }) {
  const { t } = useTranslation()
  const set = (i: number, p: Partial<SigPhone>) => onChange(list.map((x, j) => (j === i ? { ...x, ...p } : x)))
  return (
    <div className="grid gap-2">
      {list.map((p, i) => (
        <div key={i} className="sig-row">
          <div className="sig-row-fields sig-row-phone">
            <Select aria-label={t('signature.phoneKind')} value={p.kind} onChange={(e) => set(i, { kind: e.target.value as PhoneKind })} options={PHONE_KINDS.map((k) => ({ value: k, label: t('signature.phoneKinds.' + k) }))} />
            <Input aria-label={t('signature.entryLabel')} placeholder={t('signature.phoneKinds.' + p.kind)} value={p.label} maxLength={24} onChange={(e) => set(i, { label: e.target.value })} />
            <Input aria-label={t('signature.phoneNumber')} className="sig-row-wide" inputMode="tel" placeholder="+33 6 12 34 56 78" value={p.value} maxLength={40} onChange={(e) => set(i, { value: e.target.value })} />
          </div>
          <RowActions i={i} n={list.length} label={p.value || t('signature.phoneKinds.' + p.kind)} onMove={(d) => onChange(move(list, i, d))} onRemove={() => onChange(list.filter((_, j) => j !== i))} />
        </div>
      ))}
      {list.length < MAX_PHONES && (
        <Button variant="ghost" size="sm" onClick={() => onChange([...list, { kind: 'office', label: '', value: '' }])}>
          <IconPlus size={15} />
          {t('signature.addPhone')}
        </Button>
      )}
    </div>
  )
}

function EntryList({ list, onChange, kind }: { list: SigEntry[]; onChange: (l: SigEntry[]) => void; kind: 'email' | 'website' }) {
  const { t } = useTranslation()
  const set = (i: number, p: Partial<SigEntry>) => onChange(list.map((x, j) => (j === i ? { ...x, ...p } : x)))
  return (
    <div className="grid gap-2">
      {list.map((e, i) => (
        <div key={i} className="sig-row">
          <div className="sig-row-fields">
            <Input aria-label={t('signature.entryLabel')} placeholder={t('signature.entryLabelPlaceholder')} value={e.label} maxLength={24} onChange={(ev) => set(i, { label: ev.target.value })} />
            <Input
              aria-label={t(kind === 'email' ? 'signature.field.emails' : 'signature.field.websites')}
              className="sig-row-wide"
              type={kind === 'email' ? 'email' : 'url'}
              placeholder={kind === 'email' ? 'nom@entreprise.fr' : 'https://…'}
              value={e.value}
              maxLength={200}
              onChange={(ev) => set(i, { value: ev.target.value })}
            />
          </div>
          <RowActions i={i} n={list.length} label={e.value || t('signature.field.' + kind + 's')} onMove={(d) => onChange(move(list, i, d))} onRemove={() => onChange(list.filter((_, j) => j !== i))} />
        </div>
      ))}
      {list.length < MAX_ENTRIES && (
        <Button variant="ghost" size="sm" onClick={() => onChange([...list, { label: '', value: '' }])}>
          <IconPlus size={15} />
          {t(kind === 'email' ? 'signature.addEmail' : 'signature.addWebsite')}
        </Button>
      )}
    </div>
  )
}

function SocialList({ list, onChange }: { list: SigSocial[]; onChange: (l: SigSocial[]) => void }) {
  const { t } = useTranslation()
  if (list.length === 0) return <p className="text-xs text-muted">{t('signature.noSocials')}</p>
  return (
    <div className="grid gap-1.5">
      {list.map((s, i) => (
        <div key={s.name + i} className="sig-row sig-row-social">
          <label className="sig-check">
            <input type="checkbox" checked={s.on} onChange={(e) => onChange(list.map((x, j) => (j === i ? { ...x, on: e.target.checked } : x)))} />
            <span className="truncate">{s.name}</span>
          </label>
          <RowActions i={i} n={list.length} label={s.name} onMove={(d) => onChange(move(list, i, d))} />
        </div>
      ))}
    </div>
  )
}

function SigImageUpload({
  label,
  preview,
  onUpload,
  onRemove,
  disabled,
}: {
  label: ReactNode
  preview?: string
  onUpload: (f: File) => void
  onRemove?: () => void
  disabled?: boolean
}) {
  const { t } = useTranslation()
  const ref = useRef<HTMLInputElement>(null)
  return (
    <Field label={label}>
      <div className="sig-upload">
        {preview ? <img src={preview} alt="" className="sig-upload-thumb" /> : <div className="sig-upload-placeholder" />}
        <div className="flex flex-wrap gap-2">
          <Button variant="secondary" size="sm" disabled={disabled} onClick={() => ref.current?.click()}>
            {t('signature.uploadImage')}
          </Button>
          {preview && onRemove && (
            <Button variant="ghost" size="sm" onClick={onRemove}>
              {t('signature.removeImage')}
            </Button>
          )}
        </div>
        <input ref={ref} type="file" accept="image/png,image/jpeg,image/webp" className="sr-only" onChange={(e: ChangeEvent<HTMLInputElement>) => { const f = e.target.files?.[0]; if (f) onUpload(f); e.target.value = '' }} />
      </div>
    </Field>
  )
}

export function SignatureTab({ card, onCard }: { card: Card; onCard?: (c: Card) => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [o, setO] = useState<SigOptions>(() => loadSig(card))
  const [baseline, setBaseline] = useState(() => JSON.stringify(loadSig(card)))
  const [dark, setDark] = useState(false)
  const [mobile, setMobile] = useState(false)
  const [saving, setSaving] = useState(false)
  const [copied, setCopied] = useState<'' | 'rich' | 'html'>('')
  const [client, setClient] = useState<ExportClient>('gmail')
  const [pageTab, setPageTab] = useState<'customize' | 'export'>('customize')
  const customizeRef = useRef<HTMLElement>(null)
  const exportRef = useRef<HTMLElement>(null)
  const mobilePreviewRef = useRef<HTMLDetailsElement>(null)
  const up = (p: Partial<SigOptions>) => setO((x) => ({ ...x, ...p }))
  const toggle = (f: SigToggle, v: boolean) => setO((x) => ({ ...x, show: { ...x.show, [f]: v } }))

  useEffect(() => {
    const next = loadSig(card)
    setO(next)
    setBaseline(JSON.stringify(next))
  }, [card.id, card.updated_at, card.signature_options])

  useEffect(() => {
    if (o.button_position === 'media' && !supportsMediaButtonPosition(o)) {
      setO((x) => (x.button_position === 'media' ? { ...x, button_position: 'text' } : x))
    }
  }, [o.layout, o.photo_pos, o.logo_pos, o.button_position])

  const dirty = JSON.stringify(o) !== baseline

  const phones = o.phones ?? cardPhones(card)
  const emails = o.emails ?? cardEmails(card)
  const websites = o.websites ?? cardWebsites(card)
  const socials = o.socials ?? cardSocials(card)
  const centered = o.layout === 'centered'
  const photoPositions: PhotoPos[] = centered ? ['top', 'none'] : o.layout === 'compact' ? ['left', 'right', 'none'] : ['left', 'right', 'top', 'none']
  const logoPositions: LogoPos[] = centered ? ['top', 'bottom', 'none'] : o.layout === 'compact' ? ['left', 'right', 'bottom', 'none'] : ['left', 'right', 'top', 'bottom', 'none']

  const labels = useMemo(() => ({ phone: (k: PhoneKind) => t('signature.phoneKinds.' + k), card: t('signature.cardLabelDefault') }), [t])
  const config = useMemo(() => sigConfig(o, card, labels), [o, card, labels])
  const cfg = useDebounced(encodeCfg(config), 300)
  const src = `/api/cards/${card.id}/signature${qs({ cfg })}`
  const publicSigUrl = useMemo(() => {
    const q = new URLSearchParams({ cfg }).toString()
    return `${window.location.origin}/${card.public_id}/signature?${q}`
  }, [cfg, card.public_id])
  const publicSigMobileUrl = useMemo(() => {
    const q = new URLSearchParams({ cfg, format: 'mobile' }).toString()
    return `${window.location.origin}/${card.public_id}/signature?${q}`
  }, [cfg, card.public_id])

  function pickLayout(layout: SigLayout) {
    setO((x) => {
      const next = { ...x, layout, logo_pos: x.logo_pos === 'none' ? x.logo_pos : LAYOUT_LOGO[layout] }
      if (layout === 'centered' && x.photo_pos !== 'none') next.photo_pos = 'top'
      if (layout !== 'centered' && x.photo_pos === 'top' && x.layout === 'centered') next.photo_pos = 'left'
      return next
    })
  }

  async function fragment(): Promise<string> {
    const r = await api.get<{ html: string }>(`/cards/${card.id}/signature${qs({ cfg, format: 'fragment' })}`)
    return r.html
  }

  function flash(kind: 'rich' | 'html') {
    setCopied(kind)
    window.setTimeout(() => setCopied(''), 2000)
  }

  async function copyRich() {
    try {
      const html = await fragment()
      // DOMParser builds an inert document: nothing is rendered or executed.
      const plain = (new DOMParser().parseFromString(html, 'text/html').body.textContent ?? '').trim()
      if (typeof ClipboardItem !== 'undefined' && navigator.clipboard?.write) {
        await navigator.clipboard.write([new ClipboardItem({ 'text/html': new Blob([html], { type: 'text/html' }), 'text/plain': new Blob([plain], { type: 'text/plain' }) })])
      } else {
        // Older browsers: fill the clipboard from a copy event instead of injecting the HTML into the page.
        const onCopy = (e: ClipboardEvent) => {
          e.clipboardData?.setData('text/html', html)
          e.clipboardData?.setData('text/plain', plain)
          e.preventDefault()
        }
        document.addEventListener('copy', onCopy)
        try {
          if (!document.execCommand('copy')) throw new Error(t('errors.internal'))
        } finally {
          document.removeEventListener('copy', onCopy)
        }
      }
      flash('rich')
      toast(t('signature.copiedRich'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  async function copyHtml() {
    try {
      if (await copyText(await fragment())) {
        flash('html')
        toast(t('signature.copiedHtml'))
      }
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  async function saveOptions() {
    setSaving(true)
    try {
      const updated = await api.put<Card>(`/cards/${card.id}/signature-options`, sigConfig(o, card, labels))
      onCard?.(updated)
      const next = loadSig(updated)
      setO(next)
      setBaseline(JSON.stringify(next))
      toast(t('signature.saved'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setSaving(false)
    }
  }

  async function uploadSigImage(kind: 'sig_photo' | 'sig_logo', f: File) {
    try {
      onCard?.(await api.upload<Card>(`/cards/${card.id}/images/${kind}`, f))
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  async function removeSigImage(kind: 'sig_photo' | 'sig_logo') {
    try {
      onCard?.(await api.del<Card>(`/cards/${card.id}/images/${kind}`))
      if (kind === 'sig_photo' && o.photo_source === 'signature') up({ photo_source: 'card' })
      if (kind === 'sig_logo' && o.logo_source === 'signature') up({ logo_source: 'org' })
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  function scrollSigSection(target: 'customize' | 'export') {
    setPageTab(target)
    const el = (target === 'export' ? exportRef : customizeRef).current
    el?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  function openMobilePreview() {
    const d = mobilePreviewRef.current
    if (!d) return
    d.open = true
    d.scrollIntoView({ behavior: 'smooth', block: 'start' })
  }

  const previewModeControls = (
    <div className="flex flex-wrap gap-2">
      <Segmented
        value={mobile ? 'mobile' : 'desktop'}
        onChange={(v) => setMobile(v === 'mobile')}
        items={[
          { id: 'desktop', label: t('signature.previewDesktop') },
          { id: 'mobile', label: t('signature.previewMobile') },
        ]}
      />
      <Segmented
        value={dark ? 'dark' : 'light'}
        onChange={(v) => setDark(v === 'dark')}
        items={[
          { id: 'light', label: t('editor.modes.light') },
          { id: 'dark', label: t('editor.modes.dark') },
        ]}
      />
    </div>
  )

  const previewFrame = (
    <div className={cx('signature-frame', dark && 'signature-frame-dark', mobile && 'signature-frame-mobile')}>
      <AutoFrame key={src + String(dark)} src={`${src}${dark ? '&dark=1' : ''}`} title={t('signature.preview')} />
    </div>
  )

  function moveBlock(i: number, delta: number) {
    setO((x) => {
      const order = x.block_order.slice()
      const j = i + delta
      if (j < 0 || j >= order.length) return x
      ;[order[i], order[j]] = [order[j], order[i]]
      return { ...x, block_order: order }
    })
  }

  return (
    <div className="sig-page">
      <header className="sig-page-toolbar">
        <Segmented
          value={pageTab}
          onChange={(v) => scrollSigSection(v as 'customize' | 'export')}
          items={[
            { id: 'customize', label: t('signature.tabCustomize') },
            { id: 'export', label: t('signature.tabExport') },
          ]}
        />
        <div className="sig-page-toolbar-actions">
          {dirty && <span className="text-xs text-muted">{t('signature.unsaved')}</span>}
          <Button variant="ghost" size="sm" onClick={() => scrollSigSection('export')}>
            {t('signature.goExport')}
          </Button>
          <Button size="sm" onClick={saveOptions} disabled={saving || !dirty}>
            {t('signature.save')}
          </Button>
        </div>
      </header>

      <details ref={mobilePreviewRef} className="sig-mobile-preview">
        <summary>{t('signature.preview')}</summary>
        <div className="mt-3 grid gap-3">
          {previewModeControls}
          {previewFrame}
        </div>
      </details>
      <button type="button" className="sig-preview-fab" onClick={openMobilePreview}>
        {t('signature.openPreview')}
      </button>

      <div className="sig-workspace">
        <section ref={customizeRef} className="sig-customize" aria-label={t('signature.tabCustomize')}>
          <Panel title={t('signature.options')}>
        <div className="grid gap-3">
          <Group title={t('signature.preamble')} open>
            <Textarea aria-label={t('signature.preamble')} hint={t('signature.preambleHint')} rows={2} maxLength={800} value={o.preamble} onChange={(e) => up({ preamble: e.target.value })} />
          </Group>
          <Group title={t('signature.layout')} open>
            <div className="grid grid-cols-2 gap-2">
              {SIG_LAYOUTS.map((l) => (
                <button key={l} type="button" className={cx('layout-choice sig-layout', o.layout === l && 'layout-choice-active')} onClick={() => pickLayout(l)} aria-pressed={o.layout === l}>
                  <LayoutThumb layout={l} />
                  <span className="text-sm font-medium">{t('signature.layouts.' + l)}</span>
                  <span className="text-xs text-muted">{t('signature.layoutHints.' + l)}</span>
                </button>
              ))}
            </div>
            <Field label={t('signature.spacing')}>
              <Segmented value={o.spacing} onChange={(v) => up({ spacing: v })} items={(['compact', 'normal', 'airy'] as const).map((id) => ({ id, label: t('signature.spacings.' + id) }))} />
            </Field>
          </Group>
          <Group title={t('signature.photoLogo')}>
            <Field label={t('signature.sigPhoto')}>
              <Segmented
                value={o.photo_source}
                onChange={(v) => up({ photo_source: v })}
                items={[
                  { id: 'card', label: t('signature.useCardPhoto') },
                  ...(card.assets.sig_photo ? [{ id: 'signature' as const, label: t('signature.useSigPhoto') }] : []),
                ]}
              />
            </Field>
            <SigImageUpload
              label={t('signature.sigPhoto')}
              preview={card.assets.sig_photo}
              onUpload={(f) => void uploadSigImage('sig_photo', f)}
              onRemove={card.assets.sig_photo ? () => void removeSigImage('sig_photo') : undefined}
            />
            <Field label={t('signature.sigLogo')}>
              <Segmented
                value={o.logo_source}
                onChange={(v) => up({ logo_source: v })}
                items={[
                  { id: 'org', label: t('signature.useOrgLogo') },
                  ...((card.assets.logo || card.assets.logo_dark) ? [{ id: 'card' as const, label: t('signature.useCardLogo') }] : []),
                  ...(card.assets.sig_logo ? [{ id: 'signature' as const, label: t('signature.useSigLogo') }] : []),
                ]}
              />
            </Field>
            <SigImageUpload
              label={t('signature.sigLogo')}
              preview={card.assets.sig_logo}
              onUpload={(f) => void uploadSigImage('sig_logo', f)}
              onRemove={card.assets.sig_logo ? () => void removeSigImage('sig_logo') : undefined}
            />
            <Select label={t('signature.photoPos')} value={photoPositions.includes(o.photo_pos) ? o.photo_pos : photoPositions[0]} onChange={(e) => up({ photo_pos: e.target.value as PhotoPos })} options={photoPositions.map((p) => ({ value: p, label: t('signature.positions.' + p) }))} />
            {o.photo_pos !== 'none' && (
              <>
                <Field label={t('signature.photoShape')}>
                  <Segmented value={o.photo_shape} onChange={(v) => up({ photo_shape: v })} items={(['round', 'rounded', 'square'] as const).map((id) => ({ id, label: t('signature.shapes.' + id) }))} />
                </Field>
                <Range label={t('signature.photoSize', { value: o.photo_size })} value={o.photo_size} min={40} max={140} onChange={(v) => up({ photo_size: v })} />
              </>
            )}
            <Select label={t('signature.logoPos')} value={logoPositions.includes(o.logo_pos) ? o.logo_pos : logoPositions[0]} onChange={(e) => up({ logo_pos: e.target.value as LogoPos })} options={logoPositions.map((p) => ({ value: p, label: t('signature.positions.' + p) }))} />
            {o.logo_pos !== 'none' && (
              <>
                <Range label={t('signature.logoWidth', { value: o.logo_width })} value={o.logo_width} min={40} max={240} onChange={(v) => up({ logo_width: v })} />
                <Field label={t('signature.logoTone')} hint={t('signature.logoToneHint')}>
                  <Segmented value={o.logo_tone} onChange={(v) => up({ logo_tone: v })} items={(['auto', 'light', 'dark'] as const).map((id) => ({ id, label: t('signature.logoTones.' + id) }))} />
                </Field>
              </>
            )}
            {canSwapPhotoLogo(card, o) && (
              <Toggle label={t('signature.swapPhotoLogo')} hint={t('signature.swapPhotoLogoHint')} checked={o.swap_photo_logo} onChange={(v) => up({ swap_photo_logo: v })} />
            )}
          </Group>
          <Group title={t('signature.identityText')}>
            <p className="text-xs text-muted">{t('signature.identityHint')}</p>
            <Input label={t('signature.displayName')} value={o.display_name} maxLength={120} onChange={(e) => up({ display_name: e.target.value })} />
            <Input label={t('signature.field.job')} placeholder={str(card.data.job)} value={o.job_text} maxLength={120} onChange={(e) => up({ job_text: e.target.value })} />
            <Input label={t('signature.field.department')} placeholder={str(card.data.department)} value={o.department_text} maxLength={120} onChange={(e) => up({ department_text: e.target.value })} />
            <Input label={t('signature.field.company')} placeholder={str(card.data.company)} value={o.company_text} maxLength={120} onChange={(e) => up({ company_text: e.target.value })} />
          </Group>
          <Group title={t('signature.blockOrder')}>
            <ul className="grid gap-1">
              {o.block_order.map((id, i) => (
                <li key={id} className="sig-row sig-row-social">
                  <span className="flex-1 text-sm">{t('signature.blocks.' + id)}</span>
                  <RowActions i={i} n={o.block_order.length} label={t('signature.blocks.' + id)} onMove={(d) => moveBlock(i, d)} />
                </li>
              ))}
            </ul>
          </Group>
          <Group title={t('signature.fields')}>
            <div className="grid grid-cols-2 gap-x-4">
              {SIG_TOGGLES.map((f) => (
                <Toggle key={f} label={t('signature.field.' + f)} checked={o.show[f]} onChange={(v) => toggle(f, v)} />
              ))}
            </div>
          </Group>
          <Group title={t('signature.phones')}>
            <SyncNote custom={o.phones !== null} onReset={() => up({ phones: null })} />
            <PhoneList list={phones} onChange={(l) => up({ phones: l })} />
          </Group>
          <Group title={t('signature.emailsWebsites')}>
            <SyncNote custom={o.emails !== null || o.websites !== null} onReset={() => up({ emails: null, websites: null })} />
            <Field label={t('signature.field.emails')}>
              <EntryList kind="email" list={emails} onChange={(l) => up({ emails: l })} />
            </Field>
            <Field label={t('signature.field.websites')}>
              <EntryList kind="website" list={websites} onChange={(l) => up({ websites: l })} />
            </Field>
            <Textarea label={t('signature.field.address')} hint={t('signature.addressHint')} rows={2} maxLength={200} value={o.address} onChange={(e) => up({ address: e.target.value })} />
          </Group>
          <Group title={t('signature.socials')}>
            {o.socials !== null && <SyncNote custom onReset={() => up({ socials: null })} />}
            <SocialList list={socials} onChange={(l) => up({ socials: l })} />
            <Range label={t('signature.socialSize', { value: o.social_size })} value={o.social_size} min={16} max={32} onChange={(v) => up({ social_size: v })} />
          </Group>
          <Group title={t('signature.typography')}>
            <Select label={t('signature.font')} value={o.font} onChange={(e) => up({ font: e.target.value as SigOptions['font'] })} options={SIG_FONTS.map((f) => ({ value: f, label: t('signature.fonts.' + f) }))} />
            <Range label={t('signature.nameSize', { value: o.name_size })} value={o.name_size} min={13} max={28} onChange={(v) => up({ name_size: v })} />
            <Range label={t('signature.textSize', { value: o.text_size })} value={o.text_size} min={10} max={16} onChange={(v) => up({ text_size: v })} />
            <Range label={t('signature.iconSize', { value: o.icon_size })} value={o.icon_size} min={12} max={22} onChange={(v) => up({ icon_size: v })} />
          </Group>
          <Group title={t('signature.colors')}>
            <div className="grid gap-4 sm:grid-cols-2">
              <ColorField label={t('signature.accent')} value={o.accent} onChange={(v) => up({ accent: v })} />
              <ColorField label={t('signature.text')} value={o.text} onChange={(v) => up({ text: v })} />
              <ColorField label={t('signature.dividerColor')} value={o.divider_color} onChange={(v) => up({ divider_color: v })} />
            </div>
            <Button variant="ghost" size="sm" onClick={() => up({ accent: card.accent_color || card.color1, text: '#1f2937', divider_color: '#d6dae1' })}>
              {t('signature.fromCard')}
            </Button>
            <Field label={t('signature.iconStyle')}>
              <Segmented value={o.icon_style} onChange={(v) => up({ icon_style: v })} items={(['outline', 'filled', 'none'] as const).map((id) => ({ id, label: t('signature.iconStyles.' + id) }))} />
            </Field>
            <Select label={t('signature.divider')} value={o.divider} onChange={(e) => up({ divider: e.target.value as SigOptions['divider'] })} options={(['solid', 'dashed', 'dotted', 'none'] as const).map((d) => ({ value: d, label: t('signature.dividers.' + d) }))} />
            <Toggle label={t('signature.background')} hint={t('signature.backgroundHint')} checked={o.background !== ''} onChange={(v) => up({ background: v ? card.color1 : '', border_radius: v && o.border_radius === 0 ? 8 : o.border_radius })} />
            {o.background !== '' && <ColorField label={t('signature.backgroundColor')} value={o.background} onChange={(v) => up({ background: v })} />}
          </Group>
          <Group title={t('signature.frame')}>
            <Range label={t('signature.borderRadius', { value: o.border_radius })} value={o.border_radius} min={0} max={24} onChange={(v) => up({ border_radius: v })} />
            <Range label={t('signature.padding', { value: o.padding })} value={o.padding} min={0} max={32} onChange={(v) => up({ padding: v })} />
            <Range label={t('signature.borderWidth', { value: o.border_width })} value={o.border_width} min={0} max={6} onChange={(v) => up({ border_width: v })} />
            {o.border_width > 0 && <ColorField label={t('signature.borderColor')} value={o.border_color} onChange={(v) => up({ border_color: v })} />}
          </Group>
          <Group title={t('signature.ctaGroup')}>
            {supportsMediaButtonPosition(o) && (
              <Field label={t('signature.buttonPosition')} hint={t('signature.buttonPositionHint')}>
                <Segmented
                  value={o.button_position}
                  onChange={(v) => up({ button_position: v })}
                  items={(['text', 'media'] as const).map((id) => ({ id, label: t('signature.buttonPositions.' + id) }))}
                />
              </Field>
            )}
            <Input label={t('signature.ctaLabel')} placeholder={t('signature.cardLabelDefault')} value={o.card_label} maxLength={60} onChange={(e) => up({ card_label: e.target.value })} />
            <div className="grid gap-3 sm:grid-cols-2">
              <Input label={t('signature.bookingLabel')} placeholder={t('signature.bookingPlaceholder')} value={o.booking_label} maxLength={40} onChange={(e) => up({ booking_label: e.target.value })} />
              <Input label={t('signature.bookingUrl')} placeholder="https://…" type="url" value={o.booking_url} maxLength={500} onChange={(e) => up({ booking_url: e.target.value })} />
            </div>
            <Input label={t('signature.ctaText')} hint={t('signature.ctaHint')} placeholder={t('signature.ctaTextPlaceholder')} value={o.cta_text} maxLength={80} onChange={(e) => up({ cta_text: e.target.value })} />
            <Input label={t('signature.ctaUrl')} placeholder="https://…" type="url" value={o.cta_url} maxLength={500} onChange={(e) => up({ cta_url: e.target.value })} />
            <Toggle label={t('signature.bannerImage')} hint={card.assets.banner ? t('signature.bannerHint') : t('signature.noBanner')} checked={o.banner} onChange={(v) => up({ banner: v })} disabled={!card.assets.banner} />
            <Toggle label={t('signature.field.qr')} hint={t('signature.qrHint')} checked={o.show.qr} onChange={(v) => toggle('qr', v)} />
          </Group>
          <Group title={t('signature.postamble')}>
            <Textarea aria-label={t('signature.postamble')} hint={t('signature.postambleHint')} rows={2} maxLength={800} value={o.postamble} onChange={(e) => up({ postamble: e.target.value })} />
          </Group>
          <Group title={t('signature.disclaimer')}>
            <Textarea aria-label={t('signature.disclaimer')} hint={t('signature.disclaimerHint')} rows={3} maxLength={800} value={o.disclaimer} onChange={(e) => up({ disclaimer: e.target.value })} />
          </Group>
          <Button variant="ghost" size="sm" onClick={() => setO(sigDefaults(card))}>
            {t('signature.reset')}
          </Button>
        </div>
          </Panel>
        </section>

        <aside className="sig-preview-column hidden lg:block" aria-label={t('signature.preview')}>
          <div className="sig-preview-sticky" data-testid="signature-preview-sticky">
            <Panel title={t('signature.preview')} actions={previewModeControls}>
              {previewFrame}
              <p className="mt-3 text-xs text-muted">{t('signature.savedDataHint')}</p>
            </Panel>
          </div>
        </aside>
      </div>

      <section ref={exportRef} className="sig-export" aria-label={t('signature.tabExport')}>
        <Panel title={t('signature.exportTitle')}>
          <Tabs
            value={client}
            onChange={setClient}
            items={(
              ['gmail', 'outlook_web', 'outlook_desktop', 'apple_mac', 'apple_ios', 'ios_mail', 'thunderbird', 'html'] as const
            ).map((id) => ({ id, label: t('signature.clients.' + id) }))}
          />
          <ol className="list-decimal space-y-1.5 pl-5 text-sm text-ink">
            {[1, 2, 3, 4].map((n) => (
              <li key={n}>{t(`signature.steps.${client}.${n}`)}</li>
            ))}
          </ol>
          <div className="mt-3 flex flex-wrap gap-2">
            {(client === 'thunderbird' || client === 'html') && (
              <>
                <Button variant="secondary" onClick={copyHtml}>
                  {copied === 'html' ? <IconCheck size={16} /> : <IconCode size={16} />}
                  {t('signature.exportHtml')}
                </Button>
                <AButton variant="ghost" size="md" href={`${src}&download=1`}>
                  <IconDownload size={16} />
                  {t('signature.downloadHtm')}
                </AButton>
              </>
            )}
            {client !== 'thunderbird' && client !== 'html' && client !== 'apple_ios' && client !== 'ios_mail' && (
              <Button onClick={copyRich}>
                {copied === 'rich' ? <IconCheck size={16} /> : <IconCopy size={16} />}
                {t('signature.copy')}
              </Button>
            )}
            {(client === 'apple_ios' || client === 'ios_mail') && (
              <Button
                variant="secondary"
                onClick={async () => {
                  const url = client === 'ios_mail' ? publicSigMobileUrl : publicSigUrl
                  if (await copyText(url)) toast(t('common.copied'))
                }}
              >
                <IconCopy size={16} />
                {client === 'ios_mail' ? t('signature.publicSigMobileUrl') : t('signature.publicSigUrl')}
              </Button>
            )}
          </div>
          <div className="mt-4 grid gap-3 border-t border-line pt-4">
            <div className="flex flex-wrap gap-2">
              <Button onClick={copyRich}>
                {copied === 'rich' ? <IconCheck size={16} /> : <IconCopy size={16} />}
                {t('signature.copy')}
              </Button>
              <Button variant="secondary" onClick={copyHtml}>
                {copied === 'html' ? <IconCheck size={16} /> : <IconCode size={16} />}
                {t('signature.copyHtml')}
              </Button>
              <AButton variant="ghost" size="md" href={`${src}&download=1`}>
                <IconDownload size={16} />
                {t('signature.downloadHtm')}
              </AButton>
              <Button
                variant="ghost"
                onClick={async () => {
                  if (await copyText(publicSigUrl)) toast(t('common.copied'))
                }}
              >
                <IconCopy size={16} />
                {t('signature.publicSigUrl')}
              </Button>
            </div>
            <p className="text-xs text-muted">{t('signature.publicSigHint')}</p>
            <p className="text-sm font-medium text-ink">{t('signature.selectCopyTitle')}</p>
            <p className="text-xs text-muted">{t('signature.selectCopyHint')}</p>
            <iframe src={publicSigUrl} title={t('signature.selectCopyTitle')} className="signature-frame mt-1 min-h-[120px] w-full border border-line rounded-lg bg-surface" />
          </div>
        </Panel>
      </section>
    </div>
  )
}
