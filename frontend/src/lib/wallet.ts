export type WalletStyle = {
  theme: 'classic' | 'modern' | 'minimal' | 'dark'
  background_color: string
  foreground_color: string
  label_color: string
}

export const WALLET_THEME_PRESETS: Record<WalletStyle['theme'], Omit<WalletStyle, 'theme'>> = {
  classic: {
    background_color: 'rgb(2, 136, 209)',
    foreground_color: 'rgb(255, 255, 255)',
    label_color: 'rgb(100, 181, 246)',
  },
  modern: {
    background_color: 'rgb(255, 255, 255)',
    foreground_color: 'rgb(33, 33, 33)',
    label_color: 'rgb(2, 136, 209)',
  },
  minimal: {
    background_color: 'rgb(250, 250, 250)',
    foreground_color: 'rgb(0, 0, 0)',
    label_color: 'rgb(120, 120, 120)',
  },
  dark: {
    background_color: 'rgb(18, 18, 18)',
    foreground_color: 'rgb(255, 255, 255)',
    label_color: 'rgb(160, 160, 160)',
  },
}

export function applyWalletTheme(theme: WalletStyle['theme'], color1: string, color2: string): WalletStyle {
  if (theme === 'classic') {
    return {
      theme,
      background_color: color1.startsWith('#') ? hexToRgb(color1) : color1,
      foreground_color: 'rgb(255, 255, 255)',
      label_color: color2.startsWith('#') ? hexToRgb(color2) : color2,
    }
  }
  return { theme, ...WALLET_THEME_PRESETS[theme] }
}

function hexToRgb(hex: string) {
  const h = hex.replace('#', '')
  const r = parseInt(h.slice(0, 2), 16)
  const g = parseInt(h.slice(2, 4), 16)
  const b = parseInt(h.slice(4, 6), 16)
  return `rgb(${r}, ${g}, ${b})`
}

export function parseWallet(raw: unknown, color1: string, color2: string): WalletStyle {
  const base = applyWalletTheme('classic', color1, color2)
  if (!raw || typeof raw !== 'object') return base
  const w = raw as WalletStyle
  return {
    theme: w.theme ?? base.theme,
    background_color: w.background_color ?? base.background_color,
    foreground_color: w.foreground_color ?? base.foreground_color,
    label_color: w.label_color ?? base.label_color,
  }
}