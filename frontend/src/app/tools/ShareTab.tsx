import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import QRCodeStyling, { type Options } from 'qr-code-styling'
import { IconDownload, IconMail, IconMessage, IconShare } from '../../components/icons'
import { AButton, Button, ColorField, CopyField, ErrorBox, Field, FileButton, Loading, Panel, Segmented, Select, Toggle } from '../../components/ui'
import { api } from '../../lib/api'
import { displayName } from '../../lib/card'
import { useAsync } from '../../lib/hooks'
import type { Card, ShareInfo } from '../../lib/types'

type QrStyle = {
  dots: 'square' | 'rounded' | 'dots' | 'classy' | 'classy-rounded' | 'extra-rounded'
  corners: 'square' | 'extra-rounded' | 'dot'
  cornerDots: 'square' | 'dot'
  color: string
  color2: string
  gradient: boolean
  background: string
  transparent: boolean
  logo: 'none' | 'logo' | 'avatar' | 'custom'
  margin: number
}

const DEFAULT_STYLE: QrStyle = {
  dots: 'rounded',
  corners: 'extra-rounded',
  cornerDots: 'dot',
  color: '#0f172a',
  color2: '#1d4ed8',
  gradient: false,
  background: '#ffffff',
  transparent: false,
  logo: 'none',
  margin: 12,
}

function loadStyle(id: string, card: Card): QrStyle {
  try {
    const raw = localStorage.getItem('wc_qr_' + id)
    if (raw) return { ...DEFAULT_STYLE, ...(JSON.parse(raw) as Partial<QrStyle>), logo: 'none' }
  } catch {
    /* ignore corrupted preferences */
  }
  return { ...DEFAULT_STYLE, color: card.color1 || DEFAULT_STYLE.color, color2: card.color2 || DEFAULT_STYLE.color2 }
}

export function ShareTab({ card }: { card: Card }) {
  const { t } = useTranslation()
  const share = useAsync(() => api.get<ShareInfo>(`/cards/${card.id}/share`), [card.id, card.slug])
  if (share.loading && !share.data) return <Loading />
  if (!share.data) return <ErrorBox error={share.error} onRetry={share.reload} />
  const s = share.data
  const name = displayName(card.data) || card.label
  const enc = encodeURIComponent(s.url)
  const live = !card.disabled_at && !card.deleted_at
  return (
    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_minmax(0,1fr)]">
      <div className="grid content-start gap-4">
        <Panel title={t('share.links')} description={live ? t('share.linksHint') : t('share.notLive')}>
          <div className="grid gap-3">
            <CopyField label={t('share.mainUrl')} value={s.url} />
            {s.url !== s.public_id_url && <CopyField label={t('share.permanentUrl')} value={s.public_id_url} />}
            <CopyField label={t('share.vcardUrl')} value={s.vcard_url} />
          </div>
        </Panel>
        <Panel title={t('share.quick')}>
          <div className="flex flex-wrap gap-2">
            <AButton variant="secondary" size="sm" href={`mailto:?subject=${encodeURIComponent(name)}&body=${enc}`}>
              <IconMail size={16} />
              {t('card.email')}
            </AButton>
            <AButton variant="secondary" size="sm" href={`sms:?&body=${enc}`}>
              <IconMessage size={16} />
              SMS
            </AButton>
            <AButton variant="secondary" size="sm" href={`https://wa.me/?text=${enc}`} target="_blank" rel="noopener noreferrer">
              WhatsApp
            </AButton>
            <AButton variant="secondary" size="sm" href={`https://www.linkedin.com/sharing/share-offsite/?url=${enc}`} target="_blank" rel="noopener noreferrer">
              LinkedIn
            </AButton>
            {typeof navigator.share === 'function' && (
              <Button variant="secondary" size="sm" onClick={() => void navigator.share({ title: name, url: s.url }).catch(() => {})}>
                <IconShare size={16} />
                {t('card.shareNative')}
              </Button>
            )}
            <AButton variant="secondary" size="sm" href={`/api/cards/${card.id}/vcard.vcf`} download>
              <IconDownload size={16} />
              {t('share.downloadVcard')}
            </AButton>
          </div>
        </Panel>
      </div>
      <QrDesigner card={card} data={s.qr_url} />
    </div>
  )
}

function QrDesigner({ card, data }: { card: Card; data: string }) {
  const { t } = useTranslation()
  const box = useRef<HTMLDivElement>(null)
  const qr = useRef<QRCodeStyling | null>(null)
  const [st, setSt] = useState<QrStyle>(() => loadStyle(card.id, card))
  const [custom, setCustom] = useState('')
  const [size, setSize] = useState(1024)
  const up = (p: Partial<QrStyle>) => setSt((s) => ({ ...s, ...p }))

  useEffect(() => {
    const { logo: _logo, ...persist } = st
    void _logo
    localStorage.setItem('wc_qr_' + card.id, JSON.stringify(persist))
  }, [st, card.id])

  const image = st.logo === 'logo' ? card.assets.logo || card.brand?.logo_url : st.logo === 'avatar' ? card.assets.avatar : st.logo === 'custom' ? custom : undefined

  const options = (w: number, type: 'canvas' | 'svg'): Options => ({
    width: w,
    height: w,
    type,
    data,
    margin: Math.round((st.margin * w) / 300),
    qrOptions: { errorCorrectionLevel: image ? 'H' : 'M' },
    image: image || undefined,
    imageOptions: { crossOrigin: 'anonymous', margin: Math.round(w / 100), hideBackgroundDots: true, imageSize: 0.35 },
    dotsOptions: st.gradient
      ? { type: st.dots, gradient: { type: 'linear', rotation: Math.PI / 4, colorStops: [{ offset: 0, color: st.color }, { offset: 1, color: st.color2 }] } }
      : { type: st.dots, color: st.color },
    cornersSquareOptions: { type: st.corners, color: st.gradient ? st.color2 : st.color },
    cornersDotOptions: { type: st.cornerDots, color: st.color },
    backgroundOptions: { color: st.transparent ? 'transparent' : st.background },
  })

  useEffect(() => {
    const el = box.current
    if (!el) return
    if (!qr.current) {
      qr.current = new QRCodeStyling(options(280, 'canvas'))
      el.replaceChildren()
      qr.current.append(el)
    } else {
      qr.current.update(options(280, 'canvas'))
    }
  })

  async function download(ext: 'png' | 'svg') {
    const q = new QRCodeStyling(options(ext === 'svg' ? 1024 : size, ext === 'svg' ? 'svg' : 'canvas'))
    await q.download({ name: 'qr-' + (card.slug || card.public_id), extension: ext })
  }

  const dotTypes: QrStyle['dots'][] = ['square', 'rounded', 'dots', 'classy', 'classy-rounded', 'extra-rounded']
  return (
    <Panel title={t('qr.title')} description={t('qr.hint')}>
      <div className="grid gap-5 sm:grid-cols-[auto_1fr]">
        <div className="grid content-start justify-items-center gap-3">
          <div ref={box} className="qr-box" aria-label={t('card.qrAlt')} role="img" />
          <div className="flex flex-wrap justify-center gap-2">
            <Button size="sm" onClick={() => void download('png')}>
              <IconDownload size={16} />
              PNG
            </Button>
            <Button size="sm" variant="secondary" onClick={() => void download('svg')}>
              <IconDownload size={16} />
              SVG
            </Button>
          </div>
          <Select
            aria-label={t('qr.size')}
            value={String(size)}
            onChange={(e) => setSize(Number(e.target.value))}
            options={[512, 1024, 2048].map((n) => ({ value: String(n), label: `PNG ${n}×${n}` }))}
          />
        </div>
        <div className="grid content-start gap-4">
          <Select label={t('qr.dots')} value={st.dots} onChange={(e) => up({ dots: e.target.value as QrStyle['dots'] })} options={dotTypes.map((d) => ({ value: d, label: t('qr.dotTypes.' + d) }))} />
          <div className="grid gap-4 sm:grid-cols-2">
            <Select
              label={t('qr.corners')}
              value={st.corners}
              onChange={(e) => up({ corners: e.target.value as QrStyle['corners'] })}
              options={(['square', 'extra-rounded', 'dot'] as const).map((d) => ({ value: d, label: t('qr.cornerTypes.' + d) }))}
            />
            <Select
              label={t('qr.cornerDots')}
              value={st.cornerDots}
              onChange={(e) => up({ cornerDots: e.target.value as QrStyle['cornerDots'] })}
              options={(['square', 'dot'] as const).map((d) => ({ value: d, label: t('qr.cornerTypes.' + d) }))}
            />
          </div>
          <Toggle label={t('qr.gradient')} checked={st.gradient} onChange={(v) => up({ gradient: v })} />
          <div className="grid gap-4 sm:grid-cols-2">
            <ColorField label={st.gradient ? t('qr.colorStart') : t('qr.color')} value={st.color} onChange={(v) => up({ color: v })} />
            {st.gradient && <ColorField label={t('qr.colorEnd')} value={st.color2} onChange={(v) => up({ color2: v })} />}
            {!st.transparent && <ColorField label={t('qr.background')} value={st.background} onChange={(v) => up({ background: v })} />}
          </div>
          <Toggle label={t('qr.transparent')} checked={st.transparent} onChange={(v) => up({ transparent: v })} />
          <Field label={t('qr.logo')}>
            <Segmented
              value={st.logo}
              onChange={(v) => up({ logo: v })}
              items={[
                { id: 'none', label: t('qr.logoNone') },
                ...(card.assets.logo || card.brand?.logo_url ? [{ id: 'logo' as const, label: t('qr.logoLogo') }] : []),
                ...(card.assets.avatar ? [{ id: 'avatar' as const, label: t('qr.logoAvatar') }] : []),
                { id: 'custom', label: t('qr.logoCustom') },
              ]}
            />
          </Field>
          {st.logo === 'custom' && (
            <div>
              <FileButton
                accept="image/png,image/jpeg,image/webp"
                onFile={(f) => {
                  const r = new FileReader()
                  r.onload = () => setCustom(String(r.result))
                  r.readAsDataURL(f)
                }}
              >
                {t('qr.chooseLogo')}
              </FileButton>
              <p className="field-hint mt-1">{t('qr.customHint')}</p>
            </div>
          )}
          <Field label={t('qr.margin', { value: st.margin })}>
            <input type="range" min={0} max={40} value={st.margin} onChange={(e) => up({ margin: Number(e.target.value) })} className="w-full accent-brand-600" />
          </Field>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              setSt({ ...DEFAULT_STYLE, color: card.color1, color2: card.color2 })
              setCustom('')
            }}
          >
            {t('qr.reset')}
          </Button>
          <p className="text-xs text-muted">{t('qr.encoded', { url: data })}</p>
        </div>
      </div>
    </Panel>
  )
}
