import type { User } from './types'

/** Role/mailbox words that must never be used as a person's name in a greeting. */
const GENERIC_NAMES = new Set([
  'accueil',
  'admin',
  'administrateur',
  'administrator',
  'bonjour',
  'billing',
  'commercial',
  'compta',
  'comptabilite',
  'contact',
  'contacts',
  'direction',
  'equipe',
  'facturation',
  'hello',
  'help',
  'info',
  'infos',
  'mail',
  'marketing',
  'noreply',
  'no-reply',
  'office',
  'postmaster',
  'root',
  'sales',
  'secretariat',
  'service',
  'support',
  'team',
  'test',
  'user',
  'webmaster',
])

function normalize(s: string): string {
  return s
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '')
    .toLowerCase()
}

/** True when `s` looks like a real person's first name (not an e-mail, a role or a mailbox word). */
export function isUsableFirstName(s: string | undefined | null): boolean {
  const v = (s ?? '').trim()
  if (!v || v.includes('@') || /\d/.test(v)) return false
  return !GENERIC_NAMES.has(normalize(v))
}

/** First word of the user's display name, or '' when it is missing or generic. */
export function userGreetingFirst(user: Pick<User, 'display_name'>): string {
  const first = (user.display_name ?? '').trim().split(/\s+/)[0] ?? ''
  return isUsableFirstName(first) ? first : ''
}

/**
 * Name used in the dashboard greeting: the user's first name, else the first name on one of
 * their own cards, else the organisation name, else '' (neutral greeting).
 * The e-mail local part is never used (it is often a mailbox such as contact@ or info@).
 */
export function dashboardGreetingName(user: Pick<User, 'display_name'> | undefined, opts: { cardFirstNames?: (string | undefined)[]; orgName?: string } = {}): string {
  const fromUser = user ? userGreetingFirst(user) : ''
  if (fromUser) return fromUser
  for (const raw of opts.cardFirstNames ?? []) {
    const first = (raw ?? '').trim().split(/\s+/)[0] ?? ''
    if (isUsableFirstName(first)) return first
  }
  return opts.orgName?.trim() ?? ''
}
