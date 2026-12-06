import type { DailyPoint } from './types'

export function lastNDays(points: DailyPoint[], n: number): DailyPoint[] {
  if (points.length <= n) return points
  return points.slice(-n)
}

export function sumDaily(points: DailyPoint[], field: 'views' | 'saves' | 'leads'): number {
  return points.reduce((acc, p) => acc + p[field], 0)
}

/** Last `window` days vs the `window` days before that. */
export function compareWindows(points: DailyPoint[], window = 30): { current: DailyPoint[]; previous: DailyPoint[] } {
  const cur = lastNDays(points, window)
  const need = window * 2
  const slice = points.length >= need ? points.slice(-need) : points
  const previous = slice.length > window ? slice.slice(0, slice.length - window) : []
  return { current: cur, previous }
}

export function trendPct(current: number, previous: number): number | null {
  if (previous === 0) return current > 0 ? 100 : null
  return ((current - previous) / previous) * 100
}

/** Normalized heights 0–1 for sparklines (length capped). */
export function sparklineValues(points: DailyPoint[], field: 'views' | 'saves' | 'leads', maxLen = 30): number[] {
  const slice = lastNDays(points, maxLen)
  const raw = slice.map((p) => p[field])
  const max = Math.max(1, ...raw)
  return raw.map((v) => v / max)
}