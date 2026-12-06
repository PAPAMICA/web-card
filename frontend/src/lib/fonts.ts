export const CARD_FONTS = [
  { id: 'system', label: 'Système' },
  { id: 'inter', label: 'Inter' },
  { id: 'source-serif', label: 'Source Serif' },
  { id: 'jetbrains', label: 'JetBrains Mono' },
] as const

export function fontClass(id: string): string {
  switch (id) {
    case 'inter':
      return 'font-inter'
    case 'source-serif':
      return 'font-source-serif'
    case 'jetbrains':
      return 'font-jetbrains'
    default:
      return 'font-sans'
  }
}