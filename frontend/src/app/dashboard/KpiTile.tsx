import { useId, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import type { Trend } from '../../lib/analyticsDash'

/** Full-width area sparkline (values normalised 0–1); flat dashed baseline when there is no data. */
export function AreaSparkline({ values }: { values: number[] }) {
  const gid = 'dash-spark-' + useId().replace(/[^a-zA-Z0-9_-]/g, '')
  const hasData = values.length > 1 && values.some((v) => v > 0)
  if (!hasData) {
    return (
      <svg className="dash-spark dash-spark-empty" viewBox="0 0 100 40" preserveAspectRatio="none" aria-hidden="true" focusable="false">
        <line x1="0" y1="38" x2="100" y2="38" vectorEffect="non-scaling-stroke" />
      </svg>
    )
  }
  const step = 100 / (values.length - 1)
  const pts = values.map((v, i) => [i * step, 37 - v * 31] as const)
  const line = pts.map(([x, y], i) => `${i ? 'L' : 'M'}${x.toFixed(2)},${y.toFixed(2)}`).join(' ')
  const area = `${line} L100,40 L0,40 Z`
  return (
    <svg className="dash-spark" viewBox="0 0 100 40" preserveAspectRatio="none" aria-hidden="true" focusable="false">
      <defs>
        <linearGradient id={gid} x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" className="dash-spark-stop-top" />
          <stop offset="100%" className="dash-spark-stop-bottom" />
        </linearGradient>
      </defs>
      <path d={area} fill={`url(#${gid})`} />
      <path d={line} className="dash-spark-line" vectorEffect="non-scaling-stroke" />
    </svg>
  )
}

function TrendArrow({ dir }: { dir: Trend['dir'] }) {
  const d = dir === 'up' ? 'M4 12 12 4M6 4h6v6' : dir === 'down' ? 'M4 4l8 8M12 6v6H6' : 'M3 8h10M9 4l4 4-4 4'
  return (
    <svg width="12" height="12" viewBox="0 0 16 16" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={d} />
    </svg>
  )
}

export function TrendBadge({ trend, current }: { trend: Trend; current: number }) {
  const { t } = useTranslation()
  if (trend.dir === 'flat' && current === 0) return <span className="dash-kpi-note">{t('dashboard.noData')}</span>
  const label =
    trend.dir === 'flat'
      ? t('dashboard.trendFlat')
      : trend.pct === null
        ? t('dashboard.trendNew')
        : t(trend.dir === 'up' ? 'dashboard.trendUp' : 'dashboard.trendDown', { pct: String(Math.round(Math.abs(trend.pct))) })
  return (
    <>
      <span className={'dash-trend dash-trend-' + trend.dir}>
        <TrendArrow dir={trend.dir} />
        {label}
      </span>
      <span className="dash-kpi-note">{t('dashboard.trendVs')}</span>
    </>
  )
}

export function KpiTile({ label, value, icon, meta, chart }: { label: string; value: ReactNode; icon: ReactNode; meta?: ReactNode; chart?: ReactNode }) {
  return (
    <div className="dash-kpi">
      <div className="dash-kpi-head">
        <span className="dash-kpi-icon">{icon}</span>
        <span className="dash-kpi-label" title={label}>
          {label}
        </span>
      </div>
      <div className="dash-kpi-value">{value}</div>
      <div className="dash-kpi-meta">{meta}</div>
      <div className="dash-kpi-chart">{chart}</div>
    </div>
  )
}
