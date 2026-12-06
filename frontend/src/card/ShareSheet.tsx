import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconCopy, IconMail, IconMessage, IconX } from '../components/icons'
import { copyText } from '../lib/hooks'

export function ShareSheet({ url, name, onClose, onShare }: { url: string; name: string; onClose: () => void; onShare: (method: string) => void }) {
  const { t } = useTranslation()
  const [copied, setCopied] = useState(false)
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])
  const enc = encodeURIComponent(url)
  const text = encodeURIComponent(name + ' — ' + url)
  const canNative = typeof navigator !== 'undefined' && typeof navigator.share === 'function'
  return (
    <div className="wc-sheet-backdrop" onClick={onClose}>
      <div className="wc-sheet" role="dialog" aria-modal="true" aria-label={t('card.share')} onClick={(e) => e.stopPropagation()}>
        <div className="wc-sheet-head">
          <strong>{t('card.shareTitle')}</strong>
          <button type="button" className="wc-icon-btn" onClick={onClose} aria-label={t('common.close')}>
            <IconX size={18} />
          </button>
        </div>
        <div className="wc-sheet-grid">
          {canNative && (
            <button
              type="button"
              className="wc-sheet-item"
              onClick={() => {
                onShare('native')
                void navigator.share({ title: name, url }).catch(() => {})
              }}
            >
              <IconMessage size={20} />
              {t('card.shareNative')}
            </button>
          )}
          <a className="wc-sheet-item" href={`https://wa.me/?text=${text}`} target="_blank" rel="noopener noreferrer" onClick={() => onShare('whatsapp')}>
            <IconMessage size={20} />
            WhatsApp
          </a>
          <a className="wc-sheet-item" href={`https://www.linkedin.com/sharing/share-offsite/?url=${enc}`} target="_blank" rel="noopener noreferrer" onClick={() => onShare('linkedin')}>
            <IconMessage size={20} />
            LinkedIn
          </a>
          <a className="wc-sheet-item" href={`mailto:?subject=${encodeURIComponent(name)}&body=${enc}`} onClick={() => onShare('email')}>
            <IconMail size={20} />
            {t('card.email')}
          </a>
          <a className="wc-sheet-item" href={`sms:?&body=${text}`} onClick={() => onShare('sms')}>
            <IconMessage size={20} />
            SMS
          </a>
        </div>
        <div className="wc-sheet-copy">
          <input readOnly value={url} onFocus={(e) => e.currentTarget.select()} aria-label="URL" />
          <button
            type="button"
            className="wc-btn wc-btn-primary"
            onClick={async () => {
              if (await copyText(url)) {
                onShare('copy')
                setCopied(true)
                window.setTimeout(() => setCopied(false), 1800)
              }
            }}
          >
            {copied ? <IconCheck size={18} /> : <IconCopy size={18} />}
            {copied ? t('common.copied') : t('common.copy')}
          </button>
        </div>
      </div>
    </div>
  )
}
