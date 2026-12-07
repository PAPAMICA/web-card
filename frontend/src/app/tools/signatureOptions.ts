import { channelUrl, channels, str } from '../../lib/card'
import type { Card } from '../../lib/types'

export const SIG_LAYOUTS = ['corporate', 'split', 'modern', 'executive', 'compact', 'centered'] as const
export type SigLayout = (typeof SIG_LAYOUTS)[number]

/** Layout ids saved before the redesign, with the positions that best reproduce them. */
export const LEGACY_SIG_LAYOUTS: Record<string, { layout: SigLayout; photo_pos?: PhotoPos; logo_pos?: LogoPos }> = {
  classic: { layout: 'corporate' },
  'photo-left': { layout: 'corporate', photo_pos: 'left' },
  'photo-right': { layout: 'corporate', photo_pos: 'right', logo_pos: 'right' },
  horizontal: { layout: 'split' },
  'two-column': { layout: 'split' },
  stacked: { layout: 'centered' },
  'logo-center': { layout: 'centered', logo_pos: 'top' },
  banner: { layout: 'corporate' },
  compact: { layout: 'compact' },
  minimal: { layout: 'compact', photo_pos: 'none' },
  executive: { layout: 'executive' },
  block: { layout: 'executive' },
  dark: { layout: 'executive' },
  light: { layout: 'modern' },
  brand: { layout: 'corporate' },
}

export const SIG_FONTS = ['arial', 'helvetica', 'segoe', 'verdana', 'tahoma', 'trebuchet', 'georgia', 'times', 'garamond', 'courier'] as const
export const SIG_TOGGLES = ['job', 'department', 'company', 'phones', 'emails', 'websites', 'address', 'socials', 'qr', 'card', 'vcard', 'wallet', 'labels'] as const
export type SigToggle = (typeof SIG_TOGGLES)[number]
const HIDDEN_BY_DEFAULT: SigToggle[] = ['department', 'qr', 'vcard', 'wallet', 'labels']

export const PHONE_KINDS = ['mobile', 'office', 'direct', 'fax'] as const
export type PhoneKind = (typeof PHONE_KINDS)[number]
export type PhotoPos = 'left' | 'right' | 'top' | 'none'
export type LogoPos = 'left' | 'right' | 'top' | 'bottom' | 'none'

export type SigPhone = { kind: PhoneKind; label: string; value: string }
export type SigEntry = { label: string; value: string }
export type SigSocial = { name: string; url: string; on: boolean }

export const MAX_PHONES = 6
export const MAX_ENTRIES = 4

export const SIG_BLOCKS = ['identity', 'contacts', 'socials', 'actions', 'cta'] as const
export type SigBlock = (typeof SIG_BLOCKS)[number]

export type SigOptions = {
  layout: SigLayout
  photo_pos: PhotoPos
  logo_pos: LogoPos
  photo_shape: 'round' | 'rounded' | 'square'
  photo_size: number
  logo_width: number
  logo_tone: 'auto' | 'light' | 'dark'
  font: (typeof SIG_FONTS)[number]
  name_size: number
  text_size: number
  icon_size: number
  accent: string
  text: string
  divider_color: string
  divider: 'solid' | 'dashed' | 'dotted' | 'none'
  icon_style: 'outline' | 'filled' | 'none'
  social_size: number
  spacing: 'compact' | 'normal' | 'airy'
  show: Record<SigToggle, boolean>
  /** null keeps the list in sync with the card. */
  phones: SigPhone[] | null
  emails: SigEntry[] | null
  websites: SigEntry[] | null
  socials: SigSocial[] | null
  address: string
  card_label: string
  cta_text: string
  cta_url: string
  banner: boolean
  booking_label: string
  booking_url: string
  disclaimer: string
  background: string
  border_radius: number
  padding: number
  border_width: number
  border_color: string
  preamble: string
  postamble: string
  display_name: string
  job_text: string
  company_text: string
  department_text: string
  photo_source: 'card' | 'signature'
  logo_source: 'org' | 'card' | 'signature'
  block_order: SigBlock[]
  swap_photo_logo: boolean
  button_position: 'text' | 'media'
}

const MEDIA_BUTTON_LAYOUTS: SigLayout[] = ['corporate', 'split', 'compact', 'executive']

/** Side columns exist for photo/logo (top/none-only layouts hide media button placement). */
export function supportsMediaButtonPosition(o: Pick<SigOptions, 'layout' | 'photo_pos' | 'logo_pos'>): boolean {
  if (!MEDIA_BUTTON_LAYOUTS.includes(o.layout)) return false
  return (
    o.photo_pos === 'left' ||
    o.photo_pos === 'right' ||
    o.logo_pos === 'left' ||
    o.logo_pos === 'right'
  )
}

/** Default position of the logo for each layout (mirrors the server). */
export const LAYOUT_LOGO: Record<SigLayout, LogoPos> = { corporate: 'left', split: 'left', modern: 'top', executive: 'right', compact: 'left', centered: 'top' }

export function sigDefaults(card: Card): SigOptions {
  return {
    layout: 'corporate',
    photo_pos: 'left',
    logo_pos: 'left',
    photo_shape: 'round',
    photo_size: 88,
    logo_width: 120,
    logo_tone: 'auto',
    font: 'arial',
    name_size: 18,
    text_size: 13,
    icon_size: 14,
    accent: card.accent_color || card.color1,
    text: '#1f2937',
    divider_color: '#d6dae1',
    divider: 'solid',
    icon_style: 'outline',
    social_size: 20,
    spacing: 'normal',
    show: Object.fromEntries(SIG_TOGGLES.map((f) => [f, !HIDDEN_BY_DEFAULT.includes(f)])) as Record<SigToggle, boolean>,
    phones: null,
    emails: null,
    websites: null,
    socials: null,
    address: '',
    card_label: '',
    cta_text: '',
    cta_url: '',
    banner: false,
    booking_label: '',
    booking_url: '',
    disclaimer: '',
    background: '',
    border_radius: 0,
    padding: 0,
    border_width: 0,
    border_color: '#d6dae1',
    preamble: '',
    postamble: '',
    display_name: '',
    job_text: '',
    company_text: '',
    department_text: '',
    photo_source: 'card',
    logo_source: 'org',
    block_order: [...SIG_BLOCKS],
    swap_photo_logo: false,
    button_position: 'text',
  }
}

export function canSwapPhotoLogo(card: Card, o: SigOptions): boolean {
  return o.photo_pos !== 'none' && o.logo_pos !== 'none' && !!card.assets.avatar && !!(card.assets.logo || card.assets.logo_dark)
}

const KIND_OF: Record<string, PhoneKind> = { mobile: 'mobile', cell: 'mobile', fax: 'fax', work: 'office' }

export function cardPhones(card: Card): SigPhone[] {
  return (card.data.phones ?? []).filter((p) => p.value?.trim()).map((p) => ({ kind: KIND_OF[p.type] ?? 'direct', label: '', value: p.value.trim() }))
}

export function cardEmails(card: Card): SigEntry[] {
  return (card.data.emails ?? []).filter((e) => e.value?.trim()).map((e) => ({ label: '', value: e.value.trim() }))
}

export function cardWebsites(card: Card): SigEntry[] {
  const w = str(card.data.website).trim()
  return w ? [{ label: '', value: w }] : []
}

export function cardSocials(card: Card): SigSocial[] {
  return channels(card.data)
    .map((c) => ({ name: c.name, url: channelUrl(c), on: true }))
    .filter((s) => /^https?:\/\//i.test(s.url))
}

/** Reads preferences saved by any version of the editor. */
export function migrateSig(card: Card, raw: Record<string, unknown>): SigOptions {
  const d = sigDefaults(card)
  const v = { ...raw } as Record<string, unknown>
  const out: SigOptions = { ...d }
  const legacy = typeof v.layout === 'string' ? LEGACY_SIG_LAYOUTS[v.layout] : undefined
  if (legacy) {
    out.layout = legacy.layout
    out.logo_pos = legacy.logo_pos ?? LAYOUT_LOGO[legacy.layout]
    if (legacy.photo_pos) out.photo_pos = legacy.photo_pos
    else if (legacy.layout === 'centered') out.photo_pos = 'top'
  } else if ((SIG_LAYOUTS as readonly string[]).includes(v.layout as string)) {
    out.layout = v.layout as SigLayout
    out.logo_pos = LAYOUT_LOGO[out.layout]
  }
  for (const k of Object.keys(d) as (keyof SigOptions)[]) {
    if (k === 'layout' || k === 'show' || !(k in v) || v[k] === undefined) continue
    const ok = d[k] === null ? v[k] === null || Array.isArray(v[k]) : typeof v[k] === typeof d[k]
    if (ok) (out as Record<string, unknown>)[k] = v[k]
  }
  const show = (v.show ?? {}) as Record<string, boolean>
  out.show = { ...d.show }
  for (const f of SIG_TOGGLES) if (typeof show[f] === 'boolean') out.show[f] = show[f]
  // Options of the previous editor.
  if (typeof v.color === 'string' && typeof v.accent !== 'string') out.accent = v.color
  if (typeof v.social_style === 'string' && typeof v.icon_style !== 'string') out.icon_style = v.social_style === 'text' ? 'none' : v.social_style === 'outline' ? 'outline' : 'filled'
  if (out.divider === ('double' as string)) out.divider = 'solid'
  if (!Array.isArray(out.block_order) || out.block_order.length === 0) out.block_order = [...SIG_BLOCKS]
  if (typeof v.icon_size === 'number') out.icon_size = v.icon_size as number
  for (const k of ['preamble', 'postamble', 'display_name', 'job_text', 'company_text', 'department_text'] as const) {
    if (typeof v[k] === 'string') out[k] = v[k] as string
  }
  for (const k of ['border_radius', 'padding', 'border_width'] as const) {
    if (typeof v[k] === 'number') out[k] = v[k] as number
  }
  if (typeof v.border_color === 'string') out.border_color = v.border_color
  if (v.photo_source === 'signature' || v.photo_source === 'card') out.photo_source = v.photo_source
  if (v.logo_source === 'signature' || v.logo_source === 'card' || v.logo_source === 'org') out.logo_source = v.logo_source
  if (v.button_position === 'media' || v.button_position === 'text') out.button_position = v.button_position
  if (show.photo === false) out.photo_pos = 'none'
  if (show.logo === false) out.logo_pos = 'none'
  if (typeof show.email === 'boolean' && typeof show.emails !== 'boolean') out.show.emails = show.email
  if (typeof show.website === 'boolean' && typeof show.websites !== 'boolean') out.show.websites = show.website
  if (typeof show.phone === 'boolean' && typeof show.phones !== 'boolean') {
    const keep = (k: PhoneKind) => (k === 'mobile' ? show.mobile !== false : show.phone !== false)
    if (!show.phone && show.mobile === false) out.show.phones = false
    else if (show.phone === false || show.mobile === false) out.phones = cardPhones(card).filter((p) => keep(p.kind))
  }
  return out
}

export function loadSig(card: Card): SigOptions {
  const fromServer = card.signature_options
  if (fromServer && Object.keys(fromServer).length > 0) {
    return migrateSig(card, fromServer as Record<string, unknown>)
  }
  try {
    const raw = localStorage.getItem('wc_sig_' + card.id)
    if (raw) return migrateSig(card, JSON.parse(raw) as Record<string, unknown>)
  } catch {
    /* corrupted preferences: start again from the defaults */
  }
  return sigDefaults(card)
}

/** Configuration sent to the renderer; empty values are left to the server defaults. */
export function sigConfig(o: SigOptions, card: Card, labels: { phone: (k: PhoneKind) => string; card: string }): Record<string, unknown> {
  const { phones, emails, websites, socials, disclaimer, card_label, ...rest } = o
  const cfg: Record<string, unknown> = { ...rest, card_label: card_label || labels.card }
  // Phones are always sent so their default labels follow the interface language.
  cfg.phones = (phones ?? cardPhones(card)).filter((p) => p.value.trim()).map((p) => ({ ...p, label: p.label.trim() || labels.phone(p.kind) }))
  if (emails) cfg.emails = emails.filter((e) => e.value.trim())
  if (websites) cfg.websites = websites.filter((e) => e.value.trim())
  if (socials) cfg.socials = socials.filter((s) => s.on).map(({ name, url }) => ({ name, url }))
  if (disclaimer.trim()) cfg.disclaimer = disclaimer
  for (const k of Object.keys(cfg)) if (cfg[k] === '' || cfg[k] === undefined) delete cfg[k]
  return cfg
}

export function encodeCfg(cfg: Record<string, unknown>): string {
  const bytes = new TextEncoder().encode(JSON.stringify(cfg))
  let bin = ''
  for (const b of bytes) bin += String.fromCharCode(b)
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
}

export function move<T>(list: T[], i: number, delta: number): T[] {
  const j = i + delta
  if (j < 0 || j >= list.length) return list
  const out = list.slice()
  ;[out[i], out[j]] = [out[j], out[i]]
  return out
}
