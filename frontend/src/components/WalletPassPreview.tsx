import type { WalletStyle } from '../lib/wallet'

export function WalletPassPreview({ style, name, company }: { style: WalletStyle; name: string; company: string }) {
  const bg = cssColor(style.background_color)
  const fg = cssColor(style.foreground_color)
  const lbl = cssColor(style.label_color)
  return (
    <div
      className="block w-full max-w-xs overflow-hidden rounded-2xl border shadow-md"
      style={{ backgroundColor: bg, color: fg }}
    >
      <div className="px-4 py-3 text-xs uppercase tracking-wide" style={{ color: lbl }}>
        {company || 'WebCard'}
      </div>
      <div className="px-4 pb-4">
        <p className="text-lg font-semibold">{name || 'Nom Prénom'}</p>
        <p className="text-sm opacity-80">Carte de visite numérique</p>
        <QrPlaceholder style={{ borderColor: lbl }} />
      </div>
    </div>
  )
}

function QrPlaceholder({ style }: { style: { borderColor: string } }) {
  return (
    <div
      className="mt-4 flex h-16 w-16 items-center justify-center rounded border-2 border-dashed text-[10px] opacity-70"
      style={style}
    >
      QR
    </div>
  )
}

function cssColor(v: string) {
  if (v.startsWith('#') || v.startsWith('rgb')) return v
  return `rgb(${v})`
}