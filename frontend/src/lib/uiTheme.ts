export type UiTheme = 'light' | 'dark' | 'system'

const STORAGE_KEY = 'webcard-ui-theme'

export function readStoredUiTheme(): UiTheme {
  try {
    const v = localStorage.getItem(STORAGE_KEY)
    if (v === 'light' || v === 'dark' || v === 'system') return v
  } catch {
    /* private mode */
  }
  return 'system'
}

export function storeUiTheme(theme: UiTheme) {
  try {
    localStorage.setItem(STORAGE_KEY, theme)
  } catch {
    /* private mode */
  }
}

/** Effective dark UI when theme is applied (for tests and contrast checks). */
export function effectiveUiTheme(mode: UiTheme, prefersDark: boolean): 'light' | 'dark' {
  if (mode === 'dark') return 'dark'
  if (mode === 'light') return 'light'
  return prefersDark ? 'dark' : 'light'
}

export function applyUiTheme(theme: UiTheme) {
  document.documentElement.dataset.theme = theme
  document.documentElement.style.colorScheme =
    theme === 'dark' ? 'dark' : theme === 'light' ? 'light' : ''
}

export function initUiTheme(): UiTheme {
  const theme = readStoredUiTheme()
  applyUiTheme(theme)
  return theme
}

let systemListener: (() => void) | null = null

export function bindUiThemeSystemListener() {
  if (systemListener || typeof window === 'undefined') return
  const mq = window.matchMedia('(prefers-color-scheme: dark)')
  const onChange = () => {
    if (readStoredUiTheme() === 'system') applyUiTheme('system')
  }
  mq.addEventListener('change', onChange)
  systemListener = () => mq.removeEventListener('change', onChange)
}

export function setUiTheme(theme: UiTheme) {
  storeUiTheme(theme)
  applyUiTheme(theme)
}