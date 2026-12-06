import type { Dispatch, SetStateAction } from 'react'
import { useTranslation } from 'react-i18next'
import { IconWallet } from '../../components/icons'
import { AButton, Alert, ColorField, EmptyState, Panel, Toggle, cx } from '../../components/ui'
import { displayName, str } from '../../lib/card'
import { useCssVars } from '../../lib/hooks'
import { useSite } from '../../lib/site'
import { walletColorToHex, type WalletColorField } from '../../lib/walletColor'
import type { Card, WalletStyle } from '../../lib/types'
import type { Draft } from '../CardWorkspace'

const PRESETS: Record<WalletStyle['theme'], (c: Card) => Omit<WalletStyle, 'theme'>> = {
  classic: (c) => ({ background_color: c.color1, foreground_color: '#ffffff', label_color: '#e2e8f0' }),
  modern: (c) => ({ background_color: c.color2, foreground_color: '#ffffff', label_color: '#f1f5f9' }),
  minimal: () => ({ background_color: '#ffffff', foreground_color: '#0f172a', label_color: '#64748b' }),
  dark: () => ({ background_color: '#0f172a', foreground_color: '#ffffff', label_color: '#94a3b8' }),
}

function toHex(c: string): string {
  return walletColorToHex(c) ?? c
}

export function WalletTab({
  card,
  draft,
  setDraft,
  fieldErrors = {},
  onClearFieldErrors,
}: {
  card: Card
  draft: Draft
  setDraft: Dispatch<SetStateAction<Draft | null>>
  fieldErrors?: Partial<Record<WalletColorField, string>>
  onClearFieldErrors?: () => void
}) {
  const { t } = useTranslation()
  const site = useSite()
  const apple = Boolean(site?.wallet.apple)
  const google = Boolean(site?.wallet.google)
  const w = draft.wallet
  const set = (p: Partial<WalletStyle>) => {
    onClearFieldErrors?.()
    const norm: Partial<WalletStyle> = { ...p }
    for (const k of ['background_color', 'foreground_color', 'label_color'] as const) {
      if (norm[k] != null) norm[k] = toHex(norm[k]!)
    }
    setDraft((d) => (d ? { ...d, wallet: { ...d.wallet, ...norm } } : d))
  }
  const enabled = draft.data.show_wallet !== false

  if (!apple && !google) {
    return (
      <div className="panel">
        <EmptyState icon={<IconWallet />} title={t('wallet.unavailable')} description={t('wallet.unavailableText')} />
      </div>
    )
  }
  return (
    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_360px]">
      <div className="grid content-start gap-4">
        <Panel title={t('wallet.title')} description={t('wallet.hint')}>
          <Toggle label={t('editor.options.show_wallet')} hint={t('editor.options.show_walletHint')} checked={enabled} onChange={(v) => setDraft((d) => (d ? { ...d, data: { ...d.data, show_wallet: v } } : d))} />
        </Panel>
        <Panel title={t('wallet.style')}>
          <div className="mb-4 grid grid-cols-2 gap-2 sm:grid-cols-4">
            {(Object.keys(PRESETS) as WalletStyle['theme'][]).map((th) => (
              <button key={th} type="button" className={cx('theme-choice', w.theme === th && 'theme-choice-active')} aria-pressed={w.theme === th} onClick={() => set({ theme: th, ...PRESETS[th](card) })}>
                <span className="text-sm font-medium">{t('wallet.themes.' + th)}</span>
              </button>
            ))}
          </div>
          <div className="grid gap-4 sm:grid-cols-3">
            <ColorField label={t('wallet.background')} value={toHex(w.background_color)} error={fieldErrors.background_color} onChange={(v) => set({ background_color: v })} />
            <ColorField label={t('wallet.foreground')} value={toHex(w.foreground_color)} error={fieldErrors.foreground_color} onChange={(v) => set({ foreground_color: v })} />
            <ColorField label={t('wallet.labels')} value={toHex(w.label_color)} error={fieldErrors.label_color} onChange={(v) => set({ label_color: v })} />
          </div>
        </Panel>
        <Panel title={t('wallet.add')} description={t('wallet.addHint')}>
          {card.disabled_at || card.deleted_at ? (
            <Alert tone="warning">{t('share.notLive')}</Alert>
          ) : (
            <div className="flex flex-wrap gap-2">
              {apple && (
                <AButton variant="secondary" href={`/${card.public_id}/wallet.pkpass`}>
                  <IconWallet size={16} />
                  {t('card.appleWallet')}
                </AButton>
              )}
              {google && (
                <AButton variant="secondary" href={`/${card.public_id}/wallet/google`} target="_blank" rel="noopener noreferrer">
                  <IconWallet size={16} />
                  {t('card.googleWallet')}
                </AButton>
              )}
            </div>
          )}
          <p className="mt-2 text-xs text-muted">{t('signature.savedDataHint')}</p>
        </Panel>
      </div>
      <PassPreview card={card} draft={draft} />
    </div>
  )
}

function PassPreview({ card, draft }: { card: Card; draft: Draft }) {
  const { t } = useTranslation()
  const w = draft.wallet
  const ref = useCssVars<HTMLDivElement>({ '--pass-bg': toHex(w.background_color), '--pass-fg': toHex(w.foreground_color), '--pass-label': toHex(w.label_color) })
  const d = draft.data
  const phone = d.phones?.[0]?.value
  const email = d.emails?.[0]?.value
  return (
    <div className="lg:sticky lg:top-6 lg:self-start">
      <h2 className="mb-3 text-sm font-semibold text-muted">{t('editor.preview')}</h2>
      <div ref={ref} className="wallet-pass">
        <div className="flex items-center justify-between gap-3">
          <span className="truncate text-sm font-semibold">{str(d.company) || 'WebCard'}</span>
          {card.assets.avatar && <img src={card.assets.avatar} alt="" className="size-10 rounded-full object-cover" />}
        </div>
        <div className="mt-6">
          <p className="wallet-label">{t('wallet.name')}</p>
          <p className="text-xl font-semibold">{displayName(d) || t('card.unnamed')}</p>
          {str(d.job) && <p className="text-sm opacity-90">{str(d.job)}</p>}
        </div>
        <div className="mt-5 grid grid-cols-2 gap-3 text-sm">
          {phone && (
            <div className="min-w-0">
              <p className="wallet-label">{t('editor.fields.phone')}</p>
              <p className="truncate">{phone}</p>
            </div>
          )}
          {email && (
            <div className="min-w-0">
              <p className="wallet-label">{t('editor.fields.email')}</p>
              <p className="truncate">{email}</p>
            </div>
          )}
        </div>
        <div className="mt-6 grid place-items-center">
          <div className="wallet-qr">
            <img src={`/${card.public_id}/qr.png`} alt={t('card.qrAlt')} />
          </div>
        </div>
      </div>
    </div>
  )
}
