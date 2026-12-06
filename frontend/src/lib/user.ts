import type { User } from './types'

const PLACEHOLDER_NAMES = new Set(['administrateur', 'administrator', 'admin'])

/** Display name suitable for greetings — never the default « Administrateur » seed label. */
export function userGreetingName(user: User): string {
  const dn = user.display_name.trim()
  if (dn && !PLACEHOLDER_NAMES.has(dn.toLowerCase())) return dn
  const local = user.email.split('@')[0]?.trim()
  return local || user.email
}

export function userGreetingFirst(user: User): string {
  const full = userGreetingName(user)
  const first = full.split(/\s+/)[0]
  return first || full
}