import { useEffect, useRef, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconCode, IconCopy, IconDownload } from '../../components/icons'
import { AButton, Button, ColorField, Field, Input, Panel, Segmented, Select, Tabs, Textarea, Toggle, cx, useErrorMessage, useToast } from '../../components/ui'
import { api, qs } from '../../lib/api'
import { copyText, useDebounced } from '../../lib/hooks'
import type { Card } from '../../lib/types'

export const SIG_LAYOUTS = ['classic', 'horizontal', 'stacked', 'compact', 'photo-left', 'photo-right', 'logo-center', 'banner', 'minimal', 'executive', 'two-column'] as const
const SIG_FONTS = ['arial', 'helvetica', 'verdana', 'tahoma', 'trebuchet', 'segoe', 'georgia', 'times', 'garamond', 'courier'] as const
const FIELDS = ['photo', 'logo', 'job', 'company', 'phone', 'mobile', 'email', 'website', 'address', 'socials', 'qr', 'card', 'vcard', 'wallet'] as const
type Field = (typeof FIELDS)[number]
type Client = 'gmail' | 'outlook' | 'apple'

type SigOptions = {
  layout: (typeof SIG_LAYOUTS)[number]
  show: Record<Field, boolean>
  photo_shape: 'round' | 'rounded' | 'square'
  photo_size: number
  logo_width: number
  font: (typeof SIG_FONTS)[number]
  name_size: number
  text_size: number
  color: string
  text: string
  link: string
  divider_color: string
  social_style: 'color' | 'mono' | 'outline' | 'text'
  social_size: number
  divider: 'solid' | 'dashed' | 'dotted' | 'double' | 'none'
  spacing: 'compact' | 'normal' | 'airy'
  card_label: string
  cta_text: string
  cta_url: string
  banner: boolean
  disclaimer: string
  background: string
}

const HIDDEN_BY_DEFAULT: Field[] = ['qr', 'vcard', 'wallet']

function defaults(card: Card): SigOptions {
  return {
    layout: 'classic',
    show: Object.fromEntries(FIELDS.map((f) => [f, !HIDDEN_BY_DEFAULT.includes(f)])) as Record<Field, boolean>,
    photo_shape: 'round',
    photo_size: 84,
    logo_width: 110,
    font: 'arial',
    name_size: 17,
    text_size: 13,
    color: card.color1,
    text: '#1f2937',
    link: card.accent_color || card.color1,
    divider_color: '#e2e8f0',
    social_style: 'outline',
    social_size: 22,
    divider: 'solid',
    spacing: 'normal',
    card_label: '',
    cta_text: '',
    cta_url: '',
    banner: false,
    disclaimer: '',
    background: '',
  }
}

function load(card: Card): SigOptions {
  const d = defaults(card)
  try {
    const raw = localStorage.getItem('wc_sig_' + card.id)
    if (raw) {
      const v = JSON.parse(raw) as Partial<SigOptions> & { layout?: string }
      if ((v.layout as string | undefined) === 'block') v.layout = 'executive'
      return { ...d, ...v, show: { ...d.show, ...(v.show ?? {}) } }
    }
  } catch {
    /* ignore corrupted preferences */
  }
  return d
}

function toQuery(o: SigOptions): Record<string, string | number | boolean> {
  const { show, ...rest } = o
  const out: Record<string, string | number | boolean> = {}
  for (const [k, v] of Object.entries(rest)) if (v !== '' && v !== undefined) out[k] = v
  for (const f of FIELDS) out[f] = show[f] ? 1 : 0
  return out
}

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

export function SignatureTab({ card }: { card: Card }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [o, setO] = useState<SigOptions>(() => load(card))
  const [dark, setDark] = useState(false)
  const [copied, setCopied] = useState<'' | 'rich' | 'html'>('')
  const [client, setClient] = useState<Client>('gmail')
  const up = (p: Partial<SigOptions>) => setO((x) => ({ ...x, ...p }))
  const toggle = (f: Field, v: boolean) => setO((x) => ({ ...x, show: { ...x.show, [f]: v } }))

  useEffect(() => {
    localStorage.setItem('wc_sig_' + card.id, JSON.stringify(o))
  }, [o, card.id])

  const params = useDebounced(toQuery({ ...o, card_label: o.card_label || t('signature.cardLabelDefault') }), 300)
  const query = qs(params)
  const src = `/api/cards/${card.id}/signature${query}`

  async function fragment(): Promise<string> {
    const r = await api.get<{ html: string }>(`/cards/${card.id}/signature${qs({ ...params, format: 'fragment' })}`)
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

  return (
    <div className="grid gap-6 xl:grid-cols-[400px_minmax(0,1fr)]">
      <Panel title={t('signature.options')}>
        <div className="grid gap-3">
          <Group title={t('signature.layout')} open>
            <div className="grid grid-cols-2 gap-2">
              {SIG_LAYOUTS.map((l) => (
                <button key={l} type="button" className={cx('layout-choice', o.layout === l && 'layout-choice-active')} onClick={() => up({ layout: l })} aria-pressed={o.layout === l}>
                  <span className="text-sm font-medium">{t('signature.layouts.' + l)}</span>
                  <span className="text-xs text-muted">{t('signature.layoutHints.' + l)}</span>
                </button>
              ))}
            </div>
            <Field label={t('signature.spacing')}>
              <Segmented value={o.spacing} onChange={(v) => up({ spacing: v })} items={(['compact', 'normal', 'airy'] as const).map((id) => ({ id, label: t('signature.spacings.' + id) }))} />
            </Field>
          </Group>
          <Group title={t('signature.fields')}>
            <div className="grid grid-cols-2 gap-x-4">
              {FIELDS.map((f) => (
                <Toggle key={f} label={t('signature.field.' + f)} checked={o.show[f]} onChange={(v) => toggle(f, v)} />
              ))}
            </div>
          </Group>
          <Group title={t('signature.photoLogo')}>
            <Field label={t('signature.photoShape')}>
              <Segmented value={o.photo_shape} onChange={(v) => up({ photo_shape: v })} items={(['round', 'rounded', 'square'] as const).map((id) => ({ id, label: t('signature.shapes.' + id) }))} />
            </Field>
            <Range label={t('signature.photoSize', { value: o.photo_size })} value={o.photo_size} min={40} max={140} onChange={(v) => up({ photo_size: v })} />
            <Range label={t('signature.logoWidth', { value: o.logo_width })} value={o.logo_width} min={40} max={220} onChange={(v) => up({ logo_width: v })} />
          </Group>
          <Group title={t('signature.typography')}>
            <Select label={t('signature.font')} value={o.font} onChange={(e) => up({ font: e.target.value as SigOptions['font'] })} options={SIG_FONTS.map((f) => ({ value: f, label: t('signature.fonts.' + f) }))} />
            <Range label={t('signature.nameSize', { value: o.name_size })} value={o.name_size} min={13} max={28} onChange={(v) => up({ name_size: v })} />
            <Range label={t('signature.textSize', { value: o.text_size })} value={o.text_size} min={10} max={16} onChange={(v) => up({ text_size: v })} />
          </Group>
          <Group title={t('signature.colors')}>
            <div className="grid gap-4 sm:grid-cols-2">
              <ColorField label={t('signature.accent')} value={o.color} onChange={(v) => up({ color: v })} />
              <ColorField label={t('signature.text')} value={o.text} onChange={(v) => up({ text: v })} />
              <ColorField label={t('signature.link')} value={o.link} onChange={(v) => up({ link: v })} />
              <ColorField label={t('signature.dividerColor')} value={o.divider_color} onChange={(v) => up({ divider_color: v })} />
            </div>
            <Button variant="ghost" size="sm" onClick={() => up({ color: card.color1, link: card.accent_color || card.color1, divider_color: card.color2 || card.color1, text: '#1f2937' })}>
              {t('signature.fromCard')}
            </Button>
            <Toggle label={t('signature.background')} hint={t('signature.backgroundHint')} checked={o.background !== ''} onChange={(v) => up({ background: v ? card.color1 : '' })} />
            {o.background !== '' && <ColorField label={t('signature.backgroundColor')} value={o.background} onChange={(v) => up({ background: v })} />}
            <Select label={t('signature.divider')} value={o.divider} onChange={(e) => up({ divider: e.target.value as SigOptions['divider'] })} options={(['solid', 'dashed', 'dotted', 'double', 'none'] as const).map((d) => ({ value: d, label: t('signature.dividers.' + d) }))} />
          </Group>
          <Group title={t('signature.socials')}>
            <Field label={t('signature.socialStyle')}>
              <Segmented value={o.social_style} onChange={(v) => up({ social_style: v })} items={(['color', 'mono', 'outline', 'text'] as const).map((id) => ({ id, label: t('signature.socialStyles.' + id) }))} />
            </Field>
            <Range label={t('signature.socialSize', { value: o.social_size })} value={o.social_size} min={16} max={36} onChange={(v) => up({ social_size: v })} />
          </Group>
          <Group title={t('signature.ctaGroup')}>
            <Input label={t('signature.ctaLabel')} placeholder={t('signature.cardLabelDefault')} value={o.card_label} maxLength={60} onChange={(e) => up({ card_label: e.target.value })} />
            <Input label={t('signature.ctaText')} placeholder={t('signature.ctaTextPlaceholder')} value={o.cta_text} maxLength={60} onChange={(e) => up({ cta_text: e.target.value })} />
            <Input label={t('signature.ctaUrl')} placeholder="https://…" value={o.cta_url} maxLength={500} onChange={(e) => up({ cta_url: e.target.value })} />
            <Toggle label={t('signature.bannerImage')} hint={card.assets.banner ? t('signature.bannerHint') : t('signature.noBanner')} checked={o.banner} onChange={(v) => up({ banner: v })} disabled={!card.assets.banner} />
          </Group>
          <Group title={t('signature.disclaimer')}>
            <Textarea aria-label={t('signature.disclaimer')} hint={t('signature.disclaimerHint')} rows={3} maxLength={800} value={o.disclaimer} onChange={(e) => up({ disclaimer: e.target.value })} />
          </Group>
          <Button variant="ghost" size="sm" onClick={() => setO(defaults(card))}>
            {t('signature.reset')}
          </Button>
        </div>
      </Panel>
      <div className="grid content-start gap-4">
        <Panel
          title={t('signature.preview')}
          actions={
            <Segmented
              value={dark ? 'dark' : 'light'}
              onChange={(v) => setDark(v === 'dark')}
              items={[
                { id: 'light', label: t('editor.modes.light') },
                { id: 'dark', label: t('editor.modes.dark') },
              ]}
            />
          }
        >
          <div className={cx('signature-frame', dark && 'signature-frame-dark')}>
            <AutoFrame key={src + dark} src={`${src}${dark ? (query ? '&' : '?') + 'dark=1' : ''}`} title={t('signature.preview')} />
          </div>
          <div className="mt-3 flex flex-wrap gap-2">
            <Button onClick={copyRich}>
              {copied === 'rich' ? <IconCheck size={16} /> : <IconCopy size={16} />}
              {t('signature.copy')}
            </Button>
            <Button variant="secondary" onClick={copyHtml}>
              {copied === 'html' ? <IconCheck size={16} /> : <IconCode size={16} />}
              {t('signature.copyHtml')}
            </Button>
            <AButton variant="ghost" size="md" href={`${src}${query ? '&' : '?'}download=1`}>
              <IconDownload size={16} />
              .html
            </AButton>
          </div>
          <p className="mt-2 text-xs text-muted">{t('signature.savedDataHint')}</p>
        </Panel>
        <Panel title={t('signature.howto')}>
          <Tabs
            value={client}
            onChange={setClient}
            items={[
              { id: 'gmail' as const, label: 'Gmail' },
              { id: 'outlook' as const, label: 'Outlook' },
              { id: 'apple' as const, label: 'Apple Mail' },
            ]}
          />
          <ol className="list-decimal space-y-1.5 pl-5 text-sm text-ink">
            {[1, 2, 3, 4].map((n) => (
              <li key={n}>{t(`signature.steps.${client}.${n}`)}</li>
            ))}
          </ol>
        </Panel>
      </div>
    </div>
  )
}
