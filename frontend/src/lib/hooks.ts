import { useCallback, useEffect, useLayoutEffect, useRef, useState, type DependencyList, type RefObject } from 'react'

/**
 * Applies CSS custom properties through the CSSOM. The CSP forbids style
 * attributes, but element.style.setProperty is allowed, so every dynamic
 * colour or size goes through this hook instead of a style prop.
 */
export function useCssVars<T extends HTMLElement>(vars: Record<string, string | number | undefined | null>): RefObject<T | null> {
  const ref = useRef<T>(null)
  const key = JSON.stringify(vars)
  useLayoutEffect(() => {
    const el = ref.current
    if (!el) return
    const entries = JSON.parse(key) as Record<string, string | number | null>
    for (const [k, v] of Object.entries(entries)) {
      if (v === null || v === undefined || v === '') el.style.removeProperty(k)
      else el.style.setProperty(k, String(v))
    }
  }, [key])
  return ref
}

export type AsyncState<T> = {
  data: T | undefined
  error: unknown
  loading: boolean
  reload: () => void
  setData: (v: T | ((prev: T | undefined) => T)) => void
}

export function useAsync<T>(fn: () => Promise<T>, deps: DependencyList): AsyncState<T> {
  const [data, setData] = useState<T | undefined>(undefined)
  const [error, setError] = useState<unknown>(undefined)
  const [loading, setLoading] = useState(true)
  const [tick, setTick] = useState(0)
  const fnRef = useRef(fn)
  fnRef.current = fn
  useEffect(() => {
    let cancelled = false
    setLoading(true)
    setError(undefined)
    fnRef
      .current()
      .then((v) => {
        if (!cancelled) setData(v)
      })
      .catch((e) => {
        if (!cancelled) setError(e)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [...deps, tick])
  const reload = useCallback(() => setTick((t) => t + 1), [])
  return { data, error, loading, reload, setData: setData as AsyncState<T>['setData'] }
}

export function useDocumentTitle(title: string) {
  useEffect(() => {
    if (title) document.title = title
  }, [title])
}

export function useDebounced<T>(value: T, ms: number): T {
  const [v, setV] = useState(value)
  useEffect(() => {
    const t = window.setTimeout(() => setV(value), ms)
    return () => window.clearTimeout(t)
  }, [value, ms])
  return v
}

export async function copyText(text: string): Promise<boolean> {
  try {
    await navigator.clipboard.writeText(text)
    return true
  } catch {
    const ta = document.createElement('textarea')
    ta.value = text
    ta.setAttribute('readonly', '')
    ta.className = 'sr-only'
    document.body.appendChild(ta)
    ta.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(ta)
    return ok
  }
}

export function downloadBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  document.body.appendChild(a)
  a.click()
  a.remove()
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}
