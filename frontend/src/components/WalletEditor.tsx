import { applyWalletTheme, type WalletStyle } from '../lib/wallet'
import { WalletPassPreview } from './WalletPassPreview'

type Props = {
  wallet: WalletStyle
  color1: string
  color2: string
  displayName: string
  company: string
  onChange: (w: WalletStyle) => void
}

export function WalletEditor({ wallet, color1, color2, displayName, company, onChange }: Props) {
  return (
    <fieldset className="space-y-3 rounded-lg border p-4">
      <legend className="px-1 text-sm font-semibold">Apple / Google Wallet</legend>
      <label className="block text-sm">
        Thème du pass
        <select
          className="mt-1 w-full rounded border px-2 py-1"
          value={wallet.theme}
          onChange={(e) => {
            const theme = e.target.value as WalletStyle['theme']
            onChange(applyWalletTheme(theme, color1, color2))
          }}
        >
          <option value="classic">Classique</option>
          <option value="modern">Moderne</option>
          <option value="minimal">Minimal</option>
          <option value="dark">Sombre</option>
        </select>
      </label>
      <label className="block text-sm">
        Couleur de fond (CSS rgb ou #hex)
        <input
          className="mt-1 w-full rounded border px-2 py-1"
          value={wallet.background_color}
          onChange={(e) => onChange({ ...wallet, background_color: e.target.value })}
        />
      </label>
      <label className="block text-sm">
        Couleur texte
        <input
          className="mt-1 w-full rounded border px-2 py-1"
          value={wallet.foreground_color}
          onChange={(e) => onChange({ ...wallet, foreground_color: e.target.value })}
        />
      </label>
      <label className="block text-sm">
        Couleur labels
        <input
          className="mt-1 w-full rounded border px-2 py-1"
          value={wallet.label_color}
          onChange={(e) => onChange({ ...wallet, label_color: e.target.value })}
        />
      </label>
      <WalletPassPreview style={wallet} name={displayName} company={company} />
      <p className="text-xs text-zinc-500">Le QR du pass pointe vers l&apos;URL publique de la carte.</p>
    </fieldset>
  )
}