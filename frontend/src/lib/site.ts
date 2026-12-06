import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { api } from './api'
import type { SiteConfig } from './types'

let cache: Promise<SiteConfig> | null = null

export function loadSite(): Promise<SiteConfig> {
  if (!cache) {
    cache = api.get<SiteConfig>('/site').catch((e) => {
      cache = null
      throw e
    })
  }
  return cache
}

export function useSite(): SiteConfig | null {
  const [s, setS] = useState<SiteConfig | null>(null)
  useEffect(() => {
    let live = true
    loadSite()
      .then((v) => live && setS(v))
      .catch(() => {})
    return () => {
      live = false
    }
  }, [])
  return s
}

/** Prefixes a site path with /en when the English site is shown. */
export function useSitePath() {
  const { i18n } = useTranslation()
  const en = i18n.language === 'en'
  return (p: string) => (en ? (p === '/' ? '/en' : '/en' + p) : p)
}

export function formatDate(v: string | undefined, lang: string, withTime = false): string {
  if (!v) return '—'
  const d = new Date(v)
  if (Number.isNaN(d.getTime())) return '—'
  return d.toLocaleString(lang === 'en' ? 'en-GB' : 'fr-CH', withTime ? { dateStyle: 'medium', timeStyle: 'short' } : { dateStyle: 'medium' })
}

export function formatNumber(n: number, lang: string): string {
  return n.toLocaleString(lang === 'en' ? 'en-GB' : 'fr-CH')
}

export function formatBytes(n: number, lang: string): string {
  const en = lang === 'en'
  if (n >= 1 << 20) return Math.round(n / (1 << 20)) + (en ? ' MB' : ' Mo')
  return Math.round(n / 1024) + (en ? ' KB' : ' Ko')
}
