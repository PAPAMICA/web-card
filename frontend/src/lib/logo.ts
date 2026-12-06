import { contrast } from './color'

/** True when light artwork reads better than dark artwork on bg. */
export function isDarkBackground(bg: string): boolean {
  return contrast('#ffffff', bg) > contrast('#000000', bg)
}

/** Picks the dark-background logo on dark colours when it exists, the regular logo otherwise. */
export function pickLogo(light: string | undefined, dark: string | undefined, bg: string): string | undefined {
  if (dark && isDarkBackground(bg)) return dark
  return light || dark
}
