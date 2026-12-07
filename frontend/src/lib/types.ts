export type Role = 'owner' | 'editor' | 'member'

export type User = {
  id: string
  email: string
  display_name: string
  is_super_admin: boolean
  locale: string
  notify_lead_emails: boolean
  disabled_at?: string
  last_login_at?: string
  created_at: string
}

export type ContactSummary = {
  total: number
  unseen: number
}

export type Organization = {
  id: string
  name: string
  disabled_at?: string
  created_at: string
  role?: Role
  card_count: number
  member_count: number
}

export type Phone = { type: string; value: string; label?: string }
export type Email = { type: string; value: string; label?: string }
export type Address = {
  type: string
  label?: string
  venue?: string
  street?: string
  street_number?: string
  pobox?: string
  ext?: string
  zip?: string
  city?: string
  state?: string
  country?: string
}
export type Link = { label: string; url: string }
export type Channel = { name: string; link: string; label: string; input_prefix_label: string }

export type CardData = {
  firstname?: string
  lastname?: string
  prefix?: string
  suffix?: string
  pronouns?: string
  job?: string
  company?: string
  department?: string
  headline?: string
  website?: string
  bio?: string
  note?: string
  phones?: Phone[]
  emails?: Email[]
  addresses?: Address[]
  links?: Link[]
  code?: { channels?: Channel[] }
  sharing?: boolean
  show_directions?: boolean
  leads_enabled?: boolean
  seo_index?: boolean
  show_qr?: boolean
  show_wallet?: boolean
  showPreview?: number | 'infinite'
  avatar_extra?: { zoom?: number; background?: string }
  welcome_extra?: { zoom?: number; background?: string }
  [key: string]: unknown
}

export type CardAssets = { avatar: string; welcome: string; logo: string; logo_dark?: string; banner: string; sig_photo?: string; sig_logo?: string }

export type WalletStyle = {
  theme: 'classic' | 'modern' | 'minimal' | 'dark'
  background_color: string
  foreground_color: string
  label_color: string
}

export type Brand = {
  theme?: string
  color1?: string
  color2?: string
  font_family?: string
  company?: string
  website?: string
  logo_url?: string
  logo_dark_url?: string
  legal_footer?: string
  lock_theme?: boolean
  lock_colors?: boolean
  lock_font?: boolean
  lock_company?: boolean
  lock_logo?: boolean
}

export type Card = {
  id: string
  organization_id: string
  organization_name?: string
  public_id: string
  public_path_id?: string
  has_original_vcard: boolean
  vcard_pristine: boolean
  slug?: string
  label: string
  source: 'app' | 'legacy_import' | 'csv_import'
  theme: string
  color_mode: 'light' | 'dark' | 'auto'
  color1: string
  color2: string
  accent_color: string
  qr_style: Partial<QrStyle>
  vbg_options?: Record<string, unknown>
  signature_options?: Record<string, unknown>
  design_id?: string
  design_name?: string
  data: CardData
  wallet: WalletStyle
  profile: 'personal' | 'professional'
  owner_user_id?: string
  owner_email?: string
  font_family: string
  video_url?: string
  view_count: number
  download_count: number
  disabled_at?: string
  deleted_at?: string
  created_at: string
  updated_at: string
  url: string
  assets: CardAssets
  has_own_logo?: boolean
  logo_mode?: 'org' | 'none'
  can_delete: boolean
  brand?: Brand
}

export type PublicCard = {
  public_id: string
  slug?: string
  url: string
  theme: string
  color_mode: string
  color1: string
  color2: string
  accent_color?: string
  font_family: string
  profile: string
  video_url?: string
  data: CardData
  assets: CardAssets
  wallet: { apple?: boolean; google?: boolean }
  lead_form?: { consent_text: string; consent_version: string }
  brand?: { legal_footer?: string; company?: string }
  links: { vcard: string; qr: string }
}

export type Member = {
  user_id: string
  email: string
  display_name: string
  role: Role
  joined_at: string
  last_login_at?: string
}

export type Invitation = {
  id: string
  organization_id: string
  organization_name: string
  email: string
  role: Role
  expires_at: string
  accepted_at?: string
  revoked_at?: string
  created_by: string
  created_at: string
  status: 'pending' | 'accepted' | 'revoked' | 'expired'
  locale: 'fr' | 'en'
  cards: { id: string; public_id: string; label: string }[]
}

export type QrStyle = {
  dots: 'square' | 'rounded' | 'dots' | 'classy' | 'classy-rounded' | 'extra-rounded'
  corners: 'square' | 'extra-rounded' | 'dot'
  cornerDots: 'square' | 'dot'
  color: string
  color2: string
  gradient: 'none' | 'linear' | 'radial'
  eyeFrame: string
  eyeCenter: string
  background: string
  transparent: boolean
  margin: number
  logo: 'none' | 'logo' | 'avatar'
}

export type Design = {
  id: string
  organization_id?: string
  name: string
  theme: string
  color_mode: 'light' | 'dark' | 'auto'
  color1: string
  color2: string
  accent_color: string
  font_family: string
  include_logo: boolean
  include_banner: boolean
  logo?: string
  logo_dark?: string
  banner?: string
  card_count: number
  updated_at: string
}

export type PaletteSuggestion = {
  source: string
  primary: string
  secondary: string
  accent: string
  colors: string[]
  primary_contrast: number
  accent_contrast: number
  adjusted: boolean
}

export type DailyPoint = { day: string; views: number; saves: number; leads: number }
export type Analytics = {
  views: number
  vcard_saves: number
  wallet_saves: number
  leads: number
  daily: DailyPoint[]
  sources: Record<string, number>
  top_cards?: { card_id: string; name: string; views: number }[]
}

export type Contact = {
  id: string
  card_id?: string
  card_name: string
  data: Record<string, string>
  notes: string
  tags: string[]
  consent_text: string
  consent_version: string
  consented_at?: string
  created_at: string
  updated_at: string
}

export type WebhookDelivery = { event: string; status_code: number; error: string; duration_ms: number; created_at: string }

export type SiteConfig = {
  base_url: string
  legal: Record<'company' | 'address' | 'email' | 'phone' | 'registry' | 'director' | 'host', string>
  wallet: { apple: boolean; google: boolean }
  max_upload_bytes: number
  max_csv_rows: number
  consent_version: string
}

export type ShareInfo = {
  url: string
  public_id_url: string
  nfc_url: string
  qr_url: string
  vcard_url: string
  embed_url: string
  embed_iframe: string
  embed_link: string
  links: Record<string, string>
}

export type AccessRequest = {
  id: string
  name: string
  email: string
  company: string
  phone: string
  message: string
  team_size: string
  locale: string
  status: 'pending' | 'approved' | 'rejected'
  admin_note: string
  organization_id?: string
  handled_by: string
  handled_at?: string
  created_at: string
}

export type ContactMessage = {
  id: string
  name: string
  email: string
  subject: string
  message: string
  locale: string
  status: 'new' | 'handled'
  created_at: string
}

export type AuditEntry = {
  id: number
  actor_user_id?: string
  actor_email: string
  action: string
  target_type: string
  target_id: string
  organization_id?: string
  meta: Record<string, unknown>
  ip: string
  created_at: string
}

export type GlobalStats = {
  users: number
  active_users_30d: number
  organizations: number
  cards: number
  live_cards: number
  legacy_cards: number
  views_30d: number
  saves_30d: number
  leads_30d: number
  pending_access_requests: number
  new_messages: number
  pending_invitations: number
}

export type UserRow = User & { org_count: number; card_count: number }

export type LegacyConvertPreview = {
  rows: { source: string; target: string; value?: string; warn?: boolean; warn_note?: string }[]
  warnings: string[]
  unmapped_keys: string[]
  theme: string
  public_url_id: string
}

export type LegacyStatus = {
  id: string
  public_id: string
  name: string
  organization: string
  organization_id: string
  owner_user_id?: string
  owner_email?: string
  url: string
  live: boolean
  has_original_vcard: boolean
  original_readable: boolean
  vcard_pristine: boolean
  avatar_ok: boolean
  welcome_ok: boolean
  phones: number
  emails: number
  addresses: number
  has_note: boolean
  converted: boolean
  converted_at?: string
  converted_card_id?: string
  converted_card_url?: string
}

export type Session = { id: string; user_agent: string; ip: string; created_at: string; expires_at: string; current: boolean }
