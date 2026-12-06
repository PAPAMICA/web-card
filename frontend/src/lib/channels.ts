export type SocialChannel = {
  input_prefix_label: string
  link: string
  label: string
  name: string
}

export const CHANNEL_CATALOG: Omit<SocialChannel, 'link' | 'label'>[] = [
  { name: 'Facebook', input_prefix_label: 'URL' },
  { name: 'Twitter', input_prefix_label: '@' },
  { name: 'Instagram', input_prefix_label: '@' },
  { name: 'LinkedIn', input_prefix_label: 'URL' },
  { name: 'YouTube', input_prefix_label: 'URL' },
  { name: 'WhatsApp', input_prefix_label: 'Phone' },
  { name: 'TikTok', input_prefix_label: 'URL' },
  { name: 'Telegram', input_prefix_label: 'URL' },
  { name: 'Messenger', input_prefix_label: 'URL' },
  { name: 'Google Review', input_prefix_label: 'URL' },
  { name: 'Tripadvisor', input_prefix_label: 'URL' },
  { name: 'Uber Eats', input_prefix_label: 'URL' },
  { name: 'Dribbble', input_prefix_label: 'URL' },
  { name: 'VKontakte', input_prefix_label: 'URL' },
  { name: 'Spotify', input_prefix_label: 'URL' },
  { name: 'OpenTable', input_prefix_label: 'URL' },
  { name: 'Pinterest', input_prefix_label: 'URL' },
  { name: 'Snapchat', input_prefix_label: '@' },
]

export function channelIconClass(name: string): string {
  const n = name.toLowerCase().replace(/\s+/g, '').replace('google review', 'googlereview')
  const map: Record<string, string> = {
    facebook: 'facebook',
    twitter: 'twitter',
    instagram: 'instagram',
    linkedin: 'linkedin',
    youtube: 'youtube',
    whatsapp: 'whatsapp',
    tiktok: 'tiktok',
    telegram: 'telegram',
    messenger: 'messenger',
    googlereview: 'googlereview',
    tripadvisor: 'tripadvisor',
    ubereats: 'ubereats',
    dribbble: 'dribbble',
    vkontakte: 'vkontakte',
    spotify: 'spotify',
    opentable: 'opentable',
    pinterest: 'pinterest',
    snapchat: 'snapchat',
  }
  const key = map[n] ?? 'facebook'
  return `channel-bgd-${key}`
}

export function channelLink(ch: SocialChannel): string {
  const raw = ch.link?.trim() ?? ''
  if (!raw || raw.startsWith('<')) return '#'
  switch (ch.name) {
    case 'Facebook':
    case 'YouTube':
    case 'LinkedIn':
    case 'TikTok':
    case 'Telegram':
    case 'Messenger':
    case 'Google Review':
    case 'Tripadvisor':
    case 'Uber Eats':
    case 'Dribbble':
    case 'VKontakte':
    case 'Spotify':
    case 'OpenTable':
    case 'Pinterest':
      return raw.startsWith('http') ? raw : `https://${raw}`
    case 'Twitter':
    case 'Instagram':
    case 'Snapchat':
      return raw.startsWith('http') ? raw : `https://${ch.name.toLowerCase()}.com/${raw.replace(/^@/, '')}`
    case 'WhatsApp':
      return `https://wa.me/${raw.replace(/\D/g, '')}`
    default:
      return raw
  }
}