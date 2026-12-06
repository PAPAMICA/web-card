import type { Address, CardData, Channel } from './types'

export const THEMES = ['modern', 'minimal', 'bold', 'elegant', 'aurora', 'legacy'] as const
export type ThemeId = (typeof THEMES)[number]

export const FONTS = [
  { id: 'system', label: 'System' },
  { id: 'inter', label: 'Inter' },
  { id: 'poppins', label: 'Poppins' },
  { id: 'source-serif', label: 'Source Serif' },
  { id: 'playfair', label: 'Playfair Display' },
  { id: 'jetbrains', label: 'JetBrains Mono' },
] as const

export const PHONE_TYPES = ['mobile', 'work', 'home', 'fax', 'other'] as const
export const EMAIL_TYPES = ['work', 'home', 'other'] as const
export const ADDRESS_TYPES = ['work', 'home', 'other'] as const

export const PRESET_COLORS: [string, string][] = [
  ['#1d4ed8', '#0ea5e9'],
  ['#0f766e', '#14b8a6'],
  ['#7c3aed', '#ec4899'],
  ['#b91c1c', '#f97316'],
  ['#111827', '#6b7280'],
  ['#0288d1', '#64b5f6'],
  ['#166534', '#84cc16'],
  ['#9a3412', '#facc15'],
]

/** Social networks offered in the editor; `icon` maps to the legacy icon font. */
export const NETWORKS: { name: string; icon: string; prefix: string; placeholder: string }[] = [
  { name: 'LinkedIn', icon: 'linkedin', prefix: 'URL', placeholder: 'https://www.linkedin.com/in/…' },
  { name: 'Facebook', icon: 'facebook', prefix: 'URL', placeholder: 'https://facebook.com/…' },
  { name: 'Instagram', icon: 'instagram', prefix: '@', placeholder: '@username' },
  { name: 'X', icon: 'twitter', prefix: '@', placeholder: '@username' },
  { name: 'YouTube', icon: 'youtube', prefix: 'URL', placeholder: 'https://youtube.com/@…' },
  { name: 'TikTok', icon: 'tiktok', prefix: '@', placeholder: '@username' },
  { name: 'WhatsApp', icon: 'whatsapp', prefix: 'Phone', placeholder: '+41 79 000 00 00' },
  { name: 'Telegram', icon: 'telegram', prefix: 'URL', placeholder: 'https://t.me/…' },
  { name: 'Messenger', icon: 'messenger', prefix: 'URL', placeholder: 'https://m.me/…' },
  { name: 'GitHub', icon: 'github', prefix: '@', placeholder: 'username' },
  { name: 'Xing', icon: 'xing', prefix: 'URL', placeholder: 'https://www.xing.com/profile/…' },
  { name: 'Pinterest', icon: 'pinterest', prefix: 'URL', placeholder: 'https://pinterest.com/…' },
  { name: 'Snapchat', icon: 'snapchat', prefix: '@', placeholder: '@username' },
  { name: 'Spotify', icon: 'spotify', prefix: 'URL', placeholder: 'https://open.spotify.com/…' },
  { name: 'Vimeo', icon: 'vimeo', prefix: 'URL', placeholder: 'https://vimeo.com/…' },
  { name: 'Skype', icon: 'skype', prefix: 'URL', placeholder: 'skype:…' },
  { name: 'Google Review', icon: 'google-review', prefix: 'URL', placeholder: 'https://g.page/r/…' },
  { name: 'Tripadvisor', icon: 'tripadvisor', prefix: 'URL', placeholder: 'https://tripadvisor.com/…' },
  { name: 'Yelp', icon: 'yelp', prefix: 'URL', placeholder: 'https://yelp.com/biz/…' },
  { name: 'Dribbble', icon: 'dribbble', prefix: 'URL', placeholder: 'https://dribbble.com/…' },
  { name: 'SoundCloud', icon: 'soundcloud', prefix: 'URL', placeholder: 'https://soundcloud.com/…' },
  { name: 'Reddit', icon: 'reddit', prefix: 'URL', placeholder: 'https://reddit.com/u/…' },
  { name: 'VKontakte', icon: 'vkontakte', prefix: 'URL', placeholder: 'https://vk.com/…' },
  { name: 'WeChat', icon: 'wechat', prefix: 'URL', placeholder: 'https://…' },
  { name: 'Line', icon: 'line', prefix: 'URL', placeholder: 'https://line.me/…' },
  { name: 'Uber Eats', icon: 'ubereats', prefix: 'URL', placeholder: 'https://ubereats.com/…' },
  { name: 'OpenTable', icon: 'opentable', prefix: 'URL', placeholder: 'https://opentable.com/…' },
]

const ICON_ALIASES: Record<string, string> = { twitter: 'twitter', x: 'twitter', 'google review': 'google-review' }

export function networkIcon(name: string): string {
  const n = name.trim().toLowerCase()
  if (ICON_ALIASES[n]) return ICON_ALIASES[n]
  const found = NETWORKS.find((x) => x.name.toLowerCase() === n)
  return found ? found.icon : 'website'
}

export function str(v: unknown): string {
  return typeof v === 'string' ? v.trim() : typeof v === 'number' ? String(v) : ''
}

export function displayName(d: CardData): string {
  const n = [str(d.firstname), str(d.lastname)].filter(Boolean).join(' ')
  return n || str(d.company)
}

export function initials(d: CardData): string {
  const a = str(d.firstname).charAt(0) + str(d.lastname).charAt(0)
  return (a || str(d.company).slice(0, 2) || 'W').toUpperCase()
}

export function channels(d: CardData): Channel[] {
  return (d.code?.channels ?? []).filter((c) => c && c.link && !c.link.startsWith('<'))
}

/** Same mapping as carddata.ChannelURL on the server. */
export function channelUrl(c: Channel): string {
  const raw = c.link.trim()
  if (!raw) return ''
  if (/^https?:\/\//i.test(raw)) return raw
  const handle = raw.replace(/^@/, '')
  switch (c.name) {
    case 'Twitter':
    case 'X':
      return 'https://x.com/' + handle
    case 'Instagram':
      return 'https://instagram.com/' + handle
    case 'Snapchat':
      return 'https://snapchat.com/add/' + handle
    case 'TikTok':
      return raw.includes('.') ? 'https://' + raw : 'https://www.tiktok.com/@' + handle
    case 'WhatsApp':
      return 'https://wa.me/' + raw.replace(/\D/g, '')
    case 'GitHub':
      return raw.includes('.') ? 'https://' + raw : 'https://github.com/' + handle
    case 'Skype':
      return raw.startsWith('skype:') ? raw : 'skype:' + raw + '?chat'
    default:
      return raw.includes('.') ? 'https://' + raw : raw
  }
}

export function safeHref(u: string): string {
  return /^(https?:|mailto:|tel:|skype:)/i.test(u.trim()) ? u.trim() : '#'
}

export function addressLines(a: Address): string[] {
  const street = [a.street_number, a.street].filter(Boolean).join(' ')
  const city = [a.zip, a.city].filter(Boolean).join(' ')
  return [a.venue, a.ext, street, a.pobox, [city, a.state].filter(Boolean).join(', '), a.country].filter((x): x is string => Boolean(x && x.trim()))
}

export function mapsUrl(a: Address): string {
  const q = [a.street_number, a.street, a.zip, a.city, a.country].filter(Boolean).join(' ')
  return 'https://www.openstreetmap.org/search?query=' + encodeURIComponent(q)
}

export function telHref(v: string): string {
  return 'tel:' + v.replace(/[^\d+]/g, '')
}

export function isLight(hex: string): boolean {
  const m = /^#?([0-9a-f]{6})$/i.exec(hex)
  if (!m) return true
  const n = parseInt(m[1], 16)
  const r = (n >> 16) & 255
  const g = (n >> 8) & 255
  const b = n & 255
  return 0.2126 * r + 0.7152 * g + 0.0722 * b > 160
}

export function youtubeEmbed(u: string): string {
  const m = /(?:youtu\.be\/|v=|embed\/|shorts\/)([A-Za-z0-9_-]{6,20})/.exec(u)
  return m ? 'https://www.youtube-nocookie.com/embed/' + m[1] : ''
}

export function fontClass(id: string): string {
  return 'font-card-' + (FONTS.some((f) => f.id === id) ? id : 'system')
}
