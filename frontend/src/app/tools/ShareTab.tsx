import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconDownload, IconMail, IconMessage, IconShare } from '../../components/icons'
import { AButton, Alert, Badge, Button, ColorField, CopyField, ErrorBox, Field, Loading, Panel, Segmented, Select, Toggle, useErrorMessage, useToast } from '../../components/ui'
import { api } from '../../lib/api'
import { displayName } from '../../lib/card'
import { contrast, qrReadable } from '../../lib/color'
import { useAsync, useDebounced } from '../../lib/hooks'
import type { Card, QrStyle, ShareInfo } from '../../lib/types'

const DEFAULT_STYLE: QrStyle = {
  dots: 'rounded',
  corners: 'extra-rounded',
  cornerDots: 'dot',
  color: '#0f172a',
  color2: '#0f172a',
  gradient: 'none',
  eyeFrame: '#0f172a',
  eyeCenter: '#0f172a',
  background: '#ffffff',
  transparent: false,
  logo: 'none',
  margin: 12,
}

function initialStyle(card: Card): QrStyle {
  const saved = card.qr_style ?? {}
  const base = contrast(card.color1 || '', '#ffffff') >= 4.5 ? card.color1 : DEFAULT_STYLE.color
  const color = saved.color || base
  const legacyGradient = (saved as { gradient?: unknown }).gradient === true ? 'linear' : undefined
  return {
    ...DEFAULT_STYLE,
    ...saved,
    color,
    color2: saved.color2 || color,
    eyeFrame: saved.eyeFrame || color,
    eyeCenter: saved.eyeCenter || color,
    gradient: legacyGradient ?? (saved.gradient as QrStyle['gradient']) ?? 'none',
    logo: saved.logo === 'logo' || saved.logo === 'avatar' ? saved.logo : 'none',
  }
}

export function ShareTab({ card, onCardChange }: { card: Card; onCardChange: (c: Card) => void }) {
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
            <CopyField label={t('share.mainUrl')} value={s.url} breakAll />
            {s.url !== s.public_id_url && <CopyField label={t('share.permanentUrl')} value={s.public_id_url} breakAll />}
            <CopyField label={t('share.vcardUrl')} value={s.vcard_url} breakAll />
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
      <QrDesigner card={card} data={s.qr_url} onSaved={(qr_style) => onCardChange({ ...card, qr_style })} />
    </div>
  )
}

function QrDesigner({ card, data, onSaved }: { card: Card; data: string; onSaved: (s: QrStyle) => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [st, setSt] = useState<QrStyle>(() => initialStyle(card))
  const [saved, setSaved] = useState(() => JSON.stringify(initialStyle(card)))
  const [sameEyes, setSameEyes] = useState(() => st.eyeFrame === st.color && st.eyeCenter === st.color)
  const [size, setSize] = useState(1024)
  const [busy, setBusy] = useState(false)
  const [broken, setBroken] = useState(false)
  const up = (p: Partial<QrStyle>) =>
    setSt((s) => {
      const n = { ...s, ...p }
      if (sameEyes) {
        n.eyeFrame = n.color
        n.eyeCenter = n.color
      }
      if (n.gradient === 'none') n.color2 = n.color
      return n
    })

  const json = JSON.stringify(st)
  const debounced = useDebounced(json, 250)
  const bg = st.transparent ? '#ffffff' : st.background
  const inks = [st.color, st.gradient !== 'none' ? st.color2 : st.color, st.eyeFrame, st.eyeCenter]
  const readable = qrReadable(inks, bg)
  const worst = Math.min(...inks.map((c) => contrast(c, bg)))
  const url = (ext: 'png' | 'svg', extra: string) => `/api/cards/${card.id}/qr.${ext}?style=${encodeURIComponent(debounced)}&${extra}`
  useEffect(() => setBroken(false), [debounced])

  async function save() {
    setBusy(true)
    try {
      await api.put(`/cards/${card.id}/qr-style`, st)
      setSaved(json)
      onSaved(st)
      toast(t('qr.saved'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  const dotTypes: QrStyle['dots'][] = ['square', 'rounded', 'dots', 'classy', 'classy-rounded', 'extra-rounded']
  const hasLogo = Boolean(card.assets.logo || card.brand?.logo_url)
  return (
    <Panel title={t('qr.title')} description={t('qr.hint')}>
      <div className="grid gap-5 sm:grid-cols-[auto_1fr]">
        <div className="grid content-start justify-items-center gap-3">
          <div className="qr-box">
            {readable ? (
              <img src={url('png', 'size=560')} alt={t('card.qrAlt')} width={280} height={280} onError={() => setBroken(true)} className={broken ? 'opacity-30' : ''} />
            ) : (
              <div className="qr-placeholder">{t('qr.unreadable')}</div>
            )}
          </div>
          <div className="flex flex-wrap justify-center gap-2">
            <AButton size="sm" href={readable ? url('png', `size=${size}&download=1`) : undefined} aria-disabled={!readable} download>
              <IconDownload size={16} />
              PNG
            </AButton>
            <AButton size="sm" variant="secondary" href={readable ? url('svg', 'download=1') : undefined} aria-disabled={!readable} download>
              <IconDownload size={16} />
              SVG
            </AButton>
          </div>
          <Select
            aria-label={t('qr.size')}
            value={String(size)}
            onChange={(e) => setSize(Number(e.target.value))}
            options={[512, 1024, 2048].map((n) => ({ value: String(n), label: `PNG ${n}×${n}` }))}
          />
          <Button onClick={save} loading={busy} disabled={!readable || saved === json}>
            {saved === json ? t('qr.isSaved') : t('qr.save')}
          </Button>
          <p className="max-w-[17rem] text-center text-xs text-muted">{t('qr.saveHint')}</p>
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
          <Field label={t('qr.fill')}>
            <Segmented
              value={st.gradient}
              onChange={(v) => up({ gradient: v, color2: v === 'none' ? st.color : st.color2 === st.color ? card.color2 || st.color : st.color2 })}
              items={[
                { id: 'none', label: t('qr.solid') },
                { id: 'linear', label: t('qr.linear') },
                { id: 'radial', label: t('qr.radial') },
              ]}
            />
          </Field>
          <div className="grid gap-4 sm:grid-cols-2">
            <ColorField label={st.gradient !== 'none' ? t('qr.dotsStart') : t('qr.dotsColor')} value={st.color} onChange={(v) => up({ color: v })} />
            {st.gradient !== 'none' && <ColorField label={t('qr.dotsEnd')} value={st.color2} onChange={(v) => up({ color2: v })} />}
          </div>
          <Toggle
            label={t('qr.sameEyes')}
            checked={sameEyes}
            onChange={(v) => {
              setSameEyes(v)
              if (v) setSt((s) => ({ ...s, eyeFrame: s.color, eyeCenter: s.color }))
            }}
          />
          {!sameEyes && (
            <div className="grid gap-4 sm:grid-cols-2">
              <ColorField label={t('qr.eyeFrame')} value={st.eyeFrame} onChange={(v) => up({ eyeFrame: v })} />
              <ColorField label={t('qr.eyeCenter')} value={st.eyeCenter} onChange={(v) => up({ eyeCenter: v })} />
            </div>
          )}
          <div className="grid gap-4 sm:grid-cols-2">{!st.transparent && <ColorField label={t('qr.background')} value={st.background} onChange={(v) => up({ background: v })} />}</div>
          <Toggle label={t('qr.transparent')} checked={st.transparent} onChange={(v) => up({ transparent: v })} />
          <div className="flex flex-wrap items-center gap-2 text-xs text-muted">
            {t('qr.contrast')}
            <Badge tone={readable ? (worst >= 4.5 ? 'success' : 'warning') : 'danger'}>
              {t('palette.ratio', { ratio: worst.toFixed(1) })} · {readable ? (worst >= 4.5 ? t('qr.good') : t('qr.fair')) : t('qr.bad')}
            </Badge>
          </div>
          {!readable && <Alert tone="warning">{t('qr.unreadableHint')}</Alert>}
          <Field label={t('qr.logo')} hint={t('qr.logoHint')}>
            <Segmented
              value={st.logo}
              onChange={(v) => up({ logo: v })}
              items={[
                { id: 'none', label: t('qr.logoNone') },
                ...(hasLogo ? [{ id: 'logo' as const, label: t('qr.logoLogo') }] : []),
                ...(card.assets.avatar ? [{ id: 'avatar' as const, label: t('qr.logoAvatar') }] : []),
              ]}
            />
          </Field>
          <Field label={t('qr.margin', { value: st.margin })}>
            <input type="range" min={0} max={40} value={st.margin} onChange={(e) => up({ margin: Number(e.target.value) })} className="w-full accent-brand-600" />
          </Field>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              const base = contrast(card.color1, '#ffffff') >= 4.5 ? card.color1 : DEFAULT_STYLE.color
              setSameEyes(true)
              setSt({ ...DEFAULT_STYLE, color: base, color2: base, eyeFrame: base, eyeCenter: base })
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
