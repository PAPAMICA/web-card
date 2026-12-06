import type { CardData } from './types'
import { walletColorToHex } from './walletColor'

function normalizeExtra(
  extra: { zoom?: number; background?: string } | undefined,
  defaultBg: string,
  defaultZoom: number,
): { zoom: number; background: string } | undefined {
  if (!extra) return undefined
  return {
    zoom: extra.zoom ?? defaultZoom,
    background: walletColorToHex(extra.background ?? '') ?? defaultBg,
  }
}

/** Classic renderer welcome/avatar screen colours (hex only in editor payloads). */
export function normalizeClassicExtras(data: CardData): CardData {
  const welcome = normalizeExtra(data.welcome_extra, '#ffffff', 50)
  const avatar = normalizeExtra(data.avatar_extra, '#ffffff', 100)
  return {
    ...data,
    ...(welcome ? { welcome_extra: welcome } : {}),
    ...(avatar ? { avatar_extra: avatar } : {}),
  }
}