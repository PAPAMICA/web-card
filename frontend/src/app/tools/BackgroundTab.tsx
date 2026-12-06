import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconDownload } from '../../components/icons'
import { AButton, Field, Panel, Segmented, Toggle, cx } from '../../components/ui'
import { qs } from '../../lib/api'
import type { Card } from '../../lib/types'

const STYLES = ['gradient', 'brand', 'dark', 'light'] as const

export function BackgroundTab({ card }: { card: Card }) {
  const { t } = useTranslation()
  const [style, setStyle] = useState<(typeof STYLES)[number]>('gradient')
  const [position, setPosition] = useState<'left' | 'right'>('left')
  const [qr, setQr] = useState(true)
  const [logo, setLogo] = useState(true)
  const [size, setSize] = useState<'1080' | '720'>('1080')
  const params = { style, position, qr, logo, size: size === '720' ? '720' : undefined, v: card.updated_at }
  const src = `/api/cards/${card.id}/virtual-background.png${qs(params)}`
  return (
    <div className="grid gap-6 xl:grid-cols-[340px_minmax(0,1fr)]">
      <Panel title={t('vbg.options')} description={t('vbg.hint')}>
        <div className="grid gap-4">
          <Field label={t('vbg.style')}>
            <div className="grid grid-cols-2 gap-2">
              {STYLES.map((s) => (
                <button key={s} type="button" className={cx('theme-choice', style === s && 'theme-choice-active')} onClick={() => setStyle(s)} aria-pressed={style === s}>
                  <span className="text-sm font-medium">{t('vbg.styles.' + s)}</span>
                </button>
              ))}
            </div>
          </Field>
          <Field label={t('vbg.position')}>
            <Segmented
              value={position}
              onChange={setPosition}
              items={[
                { id: 'left', label: t('vbg.left') },
                { id: 'right', label: t('vbg.right') },
              ]}
            />
          </Field>
          <Field label={t('vbg.size')}>
            <Segmented
              value={size}
              onChange={setSize}
              items={[
                { id: '1080', label: '1920 × 1080' },
                { id: '720', label: '1280 × 720' },
              ]}
            />
          </Field>
          <div className="divide-y divide-line">
            <Toggle label={t('vbg.qr')} hint={t('vbg.qrHint')} checked={qr} onChange={setQr} />
            <Toggle label={t('vbg.logo')} checked={logo} onChange={setLogo} />
          </div>
        </div>
      </Panel>
      <Panel
        title={t('editor.preview')}
        actions={
          <AButton href={`${src}&download=1`}>
            <IconDownload size={16} />
            {t('vbg.download')}
          </AButton>
        }
      >
        <div className="vbg-preview">
          <img key={src} src={src} alt={t('vbg.alt')} loading="lazy" />
        </div>
        <p className="mt-3 text-sm text-muted">{t('vbg.usage')}</p>
      </Panel>
    </div>
  )
}
