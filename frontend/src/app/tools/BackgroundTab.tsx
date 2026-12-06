import { useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { IconDownload } from '../../components/icons'
import { Button, ColorField, Field, Input, Panel, Segmented, Select, Toggle, cx, useErrorMessage, useToast } from '../../components/ui'
import { api } from '../../lib/api'
import { displayName, str } from '../../lib/card'
import { downloadBlob, useDebounced } from '../../lib/hooks'
import type { Card } from '../../lib/types'
import { VBG_FONTS, VBG_PRESETS, VBG_TEMPLATES, loadImage, migrateVbgOptions, renderVbg, type LogoPos, type Plate, type VbgContent, type VbgImages, type VbgOptions, type VbgPreset } from '../../lib/vbg'

type Saved = VbgOptions & { preset: VbgPreset; format: 'png' | 'jpg'; mirror: boolean }

function defaults(card: Card): Saved {
  return {
    template: 'studio',
    tone: 'light',
    color1: card.color1,
    color2: card.color2,
    accent: card.accent_color || card.color2,
    gradient: true,
    side: 'left',
    font: 'inter',
    showName: true,
    showJob: true,
    showCompany: true,
    showPhone: false,
    showEmail: false,
    showWebsite: false,
    plate: card.assets.avatar ? 'photo' : 'none',
    tagline: '',
    qr: true,
    qrPos: 'text',
    qrLabel: true,
    logoPos: 'tl',
    logoSize: 110,
    swap_photo_logo: false,
    preset: 'fhd',
    format: 'png',
    mirror: false,
  }
}

function fromCard(card: Card): Saved {
  const raw = (card.vbg_options ?? {}) as Record<string, unknown>
  const { style: _style, showContact: _contact, ...rest } = raw
  void _style
  void _contact
  return { ...defaults(card), ...(rest as Partial<Saved>), ...migrateVbgOptions(raw) }
}

function useImages(card: Card): VbgImages {
  const [imgs, setImgs] = useState<VbgImages>({})
  const logo = card.assets.logo
  const logoDark = card.assets.logo_dark
  const photo = card.assets.avatar
  // The card's own QR code, with the colours, dots and logo saved in the QR designer.
  const qr = `/api/cards/${card.id}/qr.png?size=1024&v=${encodeURIComponent(card.updated_at)}`
  useEffect(() => {
    let alive = true
    void Promise.all([loadImage(logo), loadImage(logoDark), loadImage(qr), loadImage(photo), document.fonts?.ready]).then(([l, d, q, p]) => {
      if (alive) setImgs({ logo: l, logoDark: d, qr: q, photo: p })
    })
    return () => {
      alive = false
    }
  }, [logo, logoDark, qr, photo])
  return imgs
}

function Thumb({ o, content, images, active, label, onClick }: { o: VbgOptions; content: VbgContent; images: VbgImages; active: boolean; label: string; onClick: () => void }) {
  const ref = useRef<HTMLCanvasElement>(null)
  useEffect(() => {
    if (ref.current) renderVbg(ref.current, 320, 180, o, content, images)
  }, [o, content, images])
  return (
    <button type="button" className={cx('vbg-template', active && 'vbg-template-active')} onClick={onClick} aria-pressed={active}>
      <canvas ref={ref} aria-hidden="true" />
      {label}
    </button>
  )
}

export function BackgroundTab({ card, onCardChange }: { card: Card; onCardChange: (c: Card) => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [o, setO] = useState<Saved>(() => fromCard(card))
  const [busy, setBusy] = useState<'' | 'save' | 'download'>('')
  const up = (p: Partial<Saved>) => setO((x) => ({ ...x, ...p }))
  const images = useImages(card)
  const preview = useRef<HTMLCanvasElement>(null)
  const debounced = useDebounced(o, 120)

  const d = card.data
  const content: VbgContent = useMemo(
    () => ({
      name: displayName(d) || card.label,
      job: str(d.job),
      company: str(d.company),
      phone: str(d.phones?.[0]?.value),
      email: str(d.emails?.[0]?.value),
      website: str(d.website).replace(/^https?:\/\//, '').replace(/\/$/, ''),
      qrCaption: t('vbg.qrCaption'),
    }),
    [d, card.label, t],
  )

  useEffect(() => {
    if (preview.current) renderVbg(preview.current, 1280, 720, debounced, content, images)
  }, [debounced, content, images])

  const savedJson = JSON.stringify(fromCard(card))
  const isSaved = savedJson === JSON.stringify(o)

  async function save() {
    setBusy('save')
    try {
      onCardChange(await api.put<Card>(`/cards/${card.id}/virtual-background`, o))
      toast(t('vbg.saved'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy('')
    }
  }

  async function download() {
    setBusy('download')
    try {
      const { w, h } = VBG_PRESETS[o.preset]
      const canvas = document.createElement('canvas')
      renderVbg(canvas, w, h, o, content, images)
      const type = o.format === 'jpg' ? 'image/jpeg' : 'image/png'
      const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, type, 0.92))
      if (!blob) throw new Error(t('errors.internal'))
      downloadBlob(blob, `fond-visio-${card.slug || card.public_id}-${o.template}-${w}x${h}.${o.format}`)
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy('')
    }
  }

  const hasLogo = Boolean(card.assets.logo || card.assets.logo_dark)
  const logoPositions: LogoPos[] = ['tl', 'tr', 'bl', 'br', 'none']
  return (
    <div className="grid gap-6 xl:grid-cols-[380px_minmax(0,1fr)]">
      <Panel title={t('vbg.options')} description={t('vbg.hint')}>
        <div className="grid gap-4">
          <Field label={t('vbg.template')}>
            <div className="grid grid-cols-2 gap-2">
              {VBG_TEMPLATES.map((tpl) => (
                <Thumb key={tpl} o={{ ...debounced, template: tpl }} content={content} images={images} active={o.template === tpl} label={t('vbg.templates.' + tpl)} onClick={() => up({ template: tpl })} />
              ))}
            </div>
          </Field>
          <Field label={t('vbg.tone')}>
            <Segmented
              value={o.tone}
              onChange={(v) => up({ tone: v })}
              items={[
                { id: 'light', label: t('editor.modes.light') },
                { id: 'dark', label: t('editor.modes.dark') },
              ]}
            />
          </Field>
          <div className="grid gap-3 sm:grid-cols-3">
            <ColorField label={t('editor.color1')} value={o.color1} onChange={(v) => up({ color1: v })} />
            <ColorField label={t('editor.color2')} value={o.color2} onChange={(v) => up({ color2: v })} />
            <ColorField label={t('editor.accent')} value={o.accent} onChange={(v) => up({ accent: v })} />
          </div>
          <Button variant="ghost" size="sm" onClick={() => up({ color1: card.color1, color2: card.color2, accent: card.accent_color || card.color2 })}>
            {t('vbg.fromCard')}
          </Button>
          <Toggle label={t('vbg.gradient')} checked={o.gradient} onChange={(v) => up({ gradient: v })} />
          <Field label={t('vbg.position')} hint={t('vbg.positionHint')}>
            <Segmented
              value={o.side}
              onChange={(v) => up({ side: v })}
              items={[
                { id: 'left', label: t('vbg.left') },
                { id: 'right', label: t('vbg.right') },
              ]}
            />
          </Field>
          <Select label={t('vbg.font')} value={o.font} onChange={(e) => up({ font: e.target.value as Saved['font'] })} options={Object.keys(VBG_FONTS).map((f) => ({ value: f, label: t('vbg.fonts.' + f) }))} />
          <Field label={t('vbg.plate')} hint={t('vbg.plateHint')}>
            <Segmented
              value={o.plate}
              onChange={(v) => up({ plate: v as Plate })}
              items={[
                { id: 'photo', label: t('vbg.plates.photo') },
                { id: 'logo', label: t('vbg.plates.logo') },
                { id: 'none', label: t('vbg.plates.none') },
              ]}
            />
          </Field>
          {o.plate === 'photo' && !card.assets.avatar && <p className="text-xs text-muted">{t('vbg.noPhoto')}</p>}
          {o.plate !== 'none' && o.logoPos !== 'none' && card.assets.avatar && (card.assets.logo || card.assets.logo_dark) && (
            <Toggle label={t('vbg.swapPhotoLogo')} hint={t('vbg.swapPhotoLogoHint')} checked={o.swap_photo_logo} onChange={(v) => up({ swap_photo_logo: v })} />
          )}
          <Field label={t('vbg.fields')}>
            <div className="divide-y divide-line">
              <Toggle label={t('vbg.showName')} checked={o.showName} onChange={(v) => up({ showName: v })} />
              <Toggle label={t('vbg.showJob')} checked={o.showJob} onChange={(v) => up({ showJob: v })} />
              <Toggle label={t('vbg.showCompany')} checked={o.showCompany} onChange={(v) => up({ showCompany: v })} />
              <Toggle label={t('vbg.showPhone')} checked={o.showPhone} onChange={(v) => up({ showPhone: v })} disabled={!content.phone} />
              <Toggle label={t('vbg.showEmail')} checked={o.showEmail} onChange={(v) => up({ showEmail: v })} disabled={!content.email} />
              <Toggle label={t('vbg.showWebsite')} checked={o.showWebsite} onChange={(v) => up({ showWebsite: v })} disabled={!content.website} />
            </div>
          </Field>
          <Input label={t('vbg.tagline')} hint={t('vbg.taglineHint')} value={o.tagline} maxLength={60} onChange={(e) => up({ tagline: e.target.value })} />
          <Toggle
            label={t('vbg.qr')}
            hint={
              <>
                {t('vbg.qrHint')}{' '}
                <Link className="text-brand-700 underline" to="../share" relative="path">
                  {t('vbg.qrDesign')}
                </Link>
              </>
            }
            checked={o.qr}
            onChange={(v) => up({ qr: v })}
          />
          {o.qr && (
            <>
              <Field label={t('vbg.qrPos')}>
                <Segmented
                  value={o.qrPos}
                  onChange={(v) => up({ qrPos: v })}
                  items={[
                    { id: 'text', label: t('vbg.qrPositions.text') },
                    { id: 'corner', label: t('vbg.qrPositions.corner') },
                  ]}
                />
              </Field>
              <Toggle label={t('vbg.qrLabel')} checked={o.qrLabel} onChange={(v) => up({ qrLabel: v })} />
            </>
          )}
          {hasLogo ? (
            <>
              <Select label={t('vbg.logoPos')} hint={t('vbg.logoPosHint')} value={o.logoPos} onChange={(e) => up({ logoPos: e.target.value as LogoPos })} options={logoPositions.map((p) => ({ value: p, label: t('vbg.logoPositions.' + p) }))} />
              {o.logoPos !== 'none' && (
                <Field label={t('vbg.logoSize', { value: o.logoSize })} hint={t('vbg.logoHint')}>
                  <input type="range" min={40} max={400} value={o.logoSize} onChange={(e) => up({ logoSize: Number(e.target.value) })} className="w-full accent-brand-600" />
                </Field>
              )}
            </>
          ) : (
            <p className="text-xs text-muted">{t('vbg.noLogo')}</p>
          )}
        </div>
      </Panel>
      <div className="grid content-start gap-4">
        <Panel
          title={t('editor.preview')}
          actions={<Toggle label={t('vbg.mirror')} checked={o.mirror} onChange={(v) => up({ mirror: v })} />}
        >
          <div className={cx(o.mirror && 'vbg-mirror')}>
            <canvas ref={preview} className="vbg-canvas" role="img" aria-label={t('vbg.alt')} data-testid="vbg-preview" />
          </div>
          {o.mirror && <p className="mt-2 text-xs text-muted">{t('vbg.mirrorHint')}</p>}
          <div className="mt-4 grid gap-3 sm:grid-cols-2">
            <Select
              label={t('vbg.size')}
              value={o.preset}
              onChange={(e) => up({ preset: e.target.value as VbgPreset })}
              options={(Object.keys(VBG_PRESETS) as VbgPreset[]).map((p) => ({ value: p, label: `${t('vbg.presets.' + p)} — ${VBG_PRESETS[p].w}×${VBG_PRESETS[p].h}` }))}
            />
            <Field label={t('vbg.format')}>
              <Segmented
                value={o.format}
                onChange={(v) => up({ format: v })}
                items={[
                  { id: 'png', label: 'PNG' },
                  { id: 'jpg', label: 'JPG' },
                ]}
              />
            </Field>
          </div>
          <div className="mt-4 flex flex-wrap gap-2">
            <Button onClick={download} loading={busy === 'download'}>
              <IconDownload size={16} />
              {t('vbg.download')}
            </Button>
            <Button variant="secondary" onClick={save} loading={busy === 'save'} disabled={isSaved}>
              {isSaved ? t('vbg.isSaved') : t('vbg.save')}
            </Button>
            {!isSaved && card.vbg_options && Object.keys(card.vbg_options).length > 0 && (
              <Button variant="ghost" onClick={() => setO(fromCard(card))}>
                {t('vbg.revert')}
              </Button>
            )}
          </div>
          <p className="mt-3 text-sm text-muted">{t('vbg.usage')}</p>
        </Panel>
      </div>
    </div>
  )
}
