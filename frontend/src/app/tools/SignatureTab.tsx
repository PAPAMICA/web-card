import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconCode, IconCopy, IconDownload } from '../../components/icons'
import { AButton, Button, ColorField, Input, Panel, Select, Tabs, Textarea, Toggle, cx, useErrorMessage, useToast } from '../../components/ui'
import { api, qs } from '../../lib/api'
import { copyText, useDebounced } from '../../lib/hooks'
import type { Card } from '../../lib/types'

const LAYOUTS = ['classic', 'horizontal', 'compact', 'banner'] as const
const FONTS = ['arial', 'verdana', 'georgia', 'trebuchet', 'tahoma'] as const
type Client = 'gmail' | 'outlook' | 'apple'

export function SignatureTab({ card }: { card: Card }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [layout, setLayout] = useState<(typeof LAYOUTS)[number]>('classic')
  const [color, setColor] = useState(card.color1)
  const [text, setText] = useState('#1f2937')
  const [font, setFont] = useState<(typeof FONTS)[number]>('arial')
  const [photo, setPhoto] = useState(true)
  const [logo, setLogo] = useState(true)
  const [socials, setSocials] = useState(true)
  const [cta, setCta] = useState(true)
  const [ctaLabel, setCtaLabel] = useState('')
  const [disclaimer, setDisclaimer] = useState('')
  const [copied, setCopied] = useState<'' | 'rich' | 'html'>('')
  const [client, setClient] = useState<Client>('gmail')

  const params = useDebounced(
    { layout, color, text, font, photo, logo, socials, card: cta, card_label: ctaLabel, disclaimer },
    300,
  )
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
    <div className="grid gap-6 xl:grid-cols-[380px_minmax(0,1fr)]">
      <Panel title={t('signature.options')}>
        <div className="grid gap-4">
          <div className="grid grid-cols-2 gap-2">
            {LAYOUTS.map((l) => (
              <button key={l} type="button" className={cx('theme-choice', layout === l && 'theme-choice-active')} onClick={() => setLayout(l)} aria-pressed={layout === l}>
                <span className={cx('sig-chip', 'sig-chip-' + l)}>
                  <span />
                  <span />
                  <span />
                </span>
                <span className="text-sm font-medium">{t('signature.layouts.' + l)}</span>
              </button>
            ))}
          </div>
          <div className="grid gap-4 sm:grid-cols-2">
            <ColorField label={t('signature.accent')} value={color} onChange={setColor} />
            <ColorField label={t('signature.text')} value={text} onChange={setText} />
          </div>
          <Select label={t('signature.font')} value={font} onChange={(e) => setFont(e.target.value as (typeof FONTS)[number])} options={FONTS.map((f) => ({ value: f, label: f.charAt(0).toUpperCase() + f.slice(1) }))} />
          <div className="divide-y divide-line">
            <Toggle label={t('signature.photo')} checked={photo} onChange={setPhoto} />
            <Toggle label={t('signature.logo')} checked={logo} onChange={setLogo} />
            <Toggle label={t('signature.socials')} checked={socials} onChange={setSocials} />
            <Toggle label={t('signature.cta')} hint={t('signature.ctaHint')} checked={cta} onChange={setCta} />
          </div>
          {cta && <Input label={t('signature.ctaLabel')} placeholder={t('signature.ctaPlaceholder')} value={ctaLabel} maxLength={60} onChange={(e) => setCtaLabel(e.target.value)} />}
          <Textarea label={t('signature.disclaimer')} hint={t('signature.disclaimerHint')} rows={3} maxLength={600} value={disclaimer} onChange={(e) => setDisclaimer(e.target.value)} />
        </div>
      </Panel>
      <div className="grid content-start gap-4">
        <Panel
          title={t('signature.preview')}
          actions={
            <>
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
                .htm
              </AButton>
            </>
          }
        >
          <div className="signature-frame">
            <iframe key={src} src={src} title={t('signature.preview')} sandbox="allow-popups allow-popups-to-escape-sandbox" loading="lazy" />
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
