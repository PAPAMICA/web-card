export type User = {
  id: string
  email: string
  display_name: string
  is_super_admin: boolean
}

export type Organization = { id: string; name: string; plan_id: string }

export type OrgWebhookConfig = { url: string; secret_configured: boolean }

export type OrgWebhookForm = {
  url: string
  secret: string
  secretConfigured: boolean
}

export function orgWebhookToForm(w: OrgWebhookConfig): OrgWebhookForm {
  return {
    url: w.url ?? '',
    secret: '',
    secretConfigured: Boolean(w.secret_configured),
  }
}

export const emptyOrgWebhookForm = (): OrgWebhookForm => ({
  url: '',
  secret: '',
  secretConfigured: false,
})
export type ContactCard = {
  id: string
  organization_id: string
  public_id: string
  slug?: string | null
  theme: string
  color_mode: string
  color1: string
  color2: string
  data: Record<string, unknown>
  wallet?: Record<string, unknown>
  profile?: string
  font_family?: string
  video_url?: string | null
  view_count: number
  download_count: number
}

async function api<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
    ...init,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({}))
    throw new Error((err as { error?: string }).error ?? res.statusText)
  }
  return res.json() as Promise<T>
}

export const client = {
  me: () => api<User>('/api/me'),
  requestMagicLink: (email: string) =>
    api<{ status: string }>('/api/auth/magic-link', { method: 'POST', body: JSON.stringify({ email }) }),
  orgs: () => api<Organization[]>('/api/orgs'),
  cards: (orgId: string) => api<ContactCard[]>(`/api/orgs/${orgId}/cards`),
  createCard: (orgId: string) => api<ContactCard>(`/api/orgs/${orgId}/cards`, { method: 'POST', body: '{}' }),
  updateCard: (cardId: string, body: unknown) =>
    api<ContactCard>(`/api/cards/${cardId}`, { method: 'PUT', body: JSON.stringify(body) }),
  getCard: (cardId: string) => api<ContactCard>(`/api/cards/${cardId}`),
  orgQuota: (orgId: string) =>
    api<{ plan: { id: string; name: string; max_cards: number }; card_count: number; can_create: boolean }>(
      `/api/orgs/${orgId}/quota`,
    ),
  publicCard: async (publicId: string) => {
    const res = await fetch(`/${publicId}/json_data.js`)
    if (!res.ok) throw new Error('Fiche introuvable')
    const text = await res.text()
    const json = text.replace(/^json_data\s*=\s*/, '').replace(/;\s*$/, '')
    return JSON.parse(json) as Record<string, unknown>
  },
  adminOrgs: () => api<Organization[]>('/api/admin/orgs'),
  adminCreateOrg: (name: string, owner_email: string) =>
    api<Organization>('/api/admin/orgs', { method: 'POST', body: JSON.stringify({ name, owner_email }) }),
  adminUsers: () => api<User[]>('/api/admin/users'),
  adminCards: () => api<ContactCard[]>('/api/admin/cards'),
  adminInvite: (organization_id: string, email: string, role: string) =>
    api<{ status: string }>('/api/admin/invitations', {
      method: 'POST',
      body: JSON.stringify({ organization_id, email, role }),
    }),
  adminPlans: () => api<{ id: string; name: string; max_cards: number }[]>('/api/admin/plans'),
  adminSetPlan: (orgId: string, plan_id: string) =>
    api<unknown>(`/api/admin/orgs/${orgId}/plan`, { method: 'PATCH', body: JSON.stringify({ plan_id }) }),
  walletCapabilities: () => api<{ apple: boolean; google: boolean }>('/api/wallet/capabilities'),
  orgAnalytics: (orgId: string) =>
    api<{ views: number; vcard_saves: number; wallet_saves: number; leads: number }>(`/api/orgs/${orgId}/analytics`),
  orgContacts: (orgId: string) => api<unknown[]>(`/api/orgs/${orgId}/contacts`),
  orgBrand: (orgId: string) => api<Record<string, string>>(`/api/orgs/${orgId}/brand`),
  setOrgBrand: (orgId: string, body: Record<string, string>) =>
    api<unknown>(`/api/orgs/${orgId}/brand`, { method: 'PUT', body: JSON.stringify(body) }),
  orgWebhook: (orgId: string) => api<OrgWebhookConfig>(`/api/orgs/${orgId}/webhook`),
  setOrgWebhook: (orgId: string, url: string, secret: string) =>
    api<{ status: string }>(`/api/orgs/${orgId}/webhook`, { method: 'PUT', body: JSON.stringify({ url, secret }) }),
  directory: (orgId: string, q: string) =>
    api<ContactCard[]>(`/api/orgs/${orgId}/directory?q=${encodeURIComponent(q)}`),
  importCardsCsv: async (orgId: string, file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    const res = await fetch(`/api/orgs/${orgId}/cards/import`, { method: 'POST', body: fd, credentials: 'include' })
    if (!res.ok) throw new Error('import')
    const j = (await res.json()) as { created: number }
    return j.created
  },
  publicCardBySlug: async (slug: string) => {
    const res = await fetch(`/card/${encodeURIComponent(slug)}/json_data.js`)
    if (!res.ok) throw new Error('Fiche introuvable')
    const text = await res.text()
    const json = text.replace(/^json_data\s*=\s*/, '').replace(/;\s*$/, '')
    return JSON.parse(json) as Record<string, unknown>
  },
  virtualBackgroundUrl: (cardId: string, theme = 'brand', qr = true) =>
    `/api/cards/${cardId}/virtual-background.png?theme=${encodeURIComponent(theme)}&qr=${qr ? '1' : '0'}`,
}