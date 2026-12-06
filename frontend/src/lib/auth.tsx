import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, ApiError } from './api'
import type { Organization, User } from './types'
import { setLang, type Lang } from '../i18n'

type Me = { user: User; organizations: Organization[] }

type AuthState = {
  me: Me | null
  loading: boolean
  error: unknown
  refresh: () => Promise<void>
  orgId: string | null
  org: Organization | null
  setOrgId: (id: string) => void
  logout: () => Promise<void>
}

const Ctx = createContext<AuthState | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [me, setMe] = useState<Me | null>(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<unknown>(null)
  const [orgId, setOrgIdState] = useState<string | null>(() => localStorage.getItem('wc_org'))

  const refresh = useCallback(async () => {
    try {
      const m = await api.get<Me>('/me')
      setMe(m)
      setError(null)
      if (m.user.locale === 'fr' || m.user.locale === 'en') setLang(m.user.locale as Lang)
    } catch (e) {
      setMe(null)
      if (!(e instanceof ApiError && e.status === 401)) setError(e)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void refresh()
  }, [refresh])

  const org = useMemo(() => {
    if (!me || me.organizations.length === 0) return null
    return me.organizations.find((o) => o.id === orgId) ?? me.organizations[0]
  }, [me, orgId])

  const setOrgId = useCallback((id: string) => {
    localStorage.setItem('wc_org', id)
    setOrgIdState(id)
  }, [])

  const logout = useCallback(async () => {
    try {
      await api.post('/auth/logout')
    } finally {
      setMe(null)
      window.location.assign('/login')
    }
  }, [])

  const value = useMemo<AuthState>(
    () => ({ me, loading, error, refresh, orgId: org?.id ?? null, org, setOrgId, logout }),
    [me, loading, error, refresh, org, setOrgId, logout],
  )
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>
}

export function useAuth(): AuthState {
  const v = useContext(Ctx)
  if (!v) throw new Error('useAuth outside AuthProvider')
  return v
}

export function canManageCards(o: Organization | null, u?: User | null): boolean {
  return Boolean(u?.is_super_admin) || o?.role === 'owner' || o?.role === 'editor'
}

export function canManageOrg(o: Organization | null, u?: User | null): boolean {
  return Boolean(u?.is_super_admin) || o?.role === 'owner'
}
