import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { IconChart, IconDownload, IconEye, IconInbox, IconWallet } from '../components/icons'
import { EmptyState, Panel, Segmented, StatCard } from '../components/ui'
import { useCssVars } from '../lib/hooks'
import { formatDate, formatNumber } from '../lib/site'
import type { Analytics, DailyPoint } from '../lib/types'

export const PERIODS = ['7', '30', '90', '365'] as const
export type Period = (typeof PERIODS)[number]

export function PeriodPicker({ value, onChange }: { value: Period; onChange: (p: Period) => void }) {
  const { t } = useTranslation()
  return <Segmented value={value} onChange={onChange} label={t('analytics.period')} items={PERIODS.map((p) => ({ id: p, label: t('analytics.days', { count: Number(p) }) }))} />
}

function Bar({ value, max, label }: { value: number; max: number; label: string }) {
  const ref = useCssVars<HTMLDivElement>({ '--h': max ? `${Math.max(2, (value / max) * 100)}%` : '2%' })
  return <div ref={ref} className="bar" title={label} />
}

export function BarChart({ points }: { points: DailyPoint[] }) {
  const { t, i18n } = useTranslation()
  const max = Math.max(1, ...points.map((p) => p.views))
  if (points.every((p) => p.views === 0)) return <EmptyState icon={<IconChart />} title={t('analytics.noData')} description={t('analytics.noDataText')} />
  return (
    <div>
      <div className="bar-chart" role="img" aria-label={t('analytics.chartLabel')}>
        {points.map((p) => (
          <Bar key={p.day} value={p.views} max={max} label={`${formatDate(p.day, i18n.language)} · ${t('analytics.viewsCount', { count: p.views })}`} />
        ))}
      </div>
      <div className="mt-2 flex justify-between text-xs text-muted">
        <span>{points[0] && formatDate(points[0].day, i18n.language)}</span>
        <span>{points.length > 0 && formatDate(points[points.length - 1].day, i18n.language)}</span>
      </div>
    </div>
  )
}

function Meter({ label, value, max }: { label: string; value: number; max: number }) {
  const { i18n } = useTranslation()
  const ref = useCssVars<HTMLDivElement>({ '--w': max ? `${(value / max) * 100}%` : '0%' })
  return (
    <div>
      <div className="mb-1 flex justify-between gap-2 text-sm">
        <span className="truncate">{label}</span>
        <span className="font-medium tabular-nums">{formatNumber(value, i18n.language)}</span>
      </div>
      <div ref={ref} className="meter" />
    </div>
  )
}

export function AnalyticsView({ summary, extra }: { summary: Analytics; extra?: ReactNode }) {
  const { t, i18n } = useTranslation()
  const sources = Object.entries(summary.sources ?? {}).sort((a, b) => b[1] - a[1])
  const maxSource = Math.max(0, ...sources.map((s) => s[1]))
  const top = summary.top_cards ?? []
  const maxTop = Math.max(0, ...top.map((c) => c.views))
  const n = (v: number) => formatNumber(v, i18n.language)
  return (
    <div className="grid gap-6">
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <StatCard label={t('analytics.views')} value={n(summary.views)} icon={<IconEye size={18} />} />
        <StatCard label={t('analytics.vcardSaves')} value={n(summary.vcard_saves)} icon={<IconDownload size={18} />} />
        <StatCard label={t('analytics.walletSaves')} value={n(summary.wallet_saves)} icon={<IconWallet size={18} />} />
        <StatCard label={t('analytics.leads')} value={n(summary.leads)} icon={<IconInbox size={18} />} />
      </div>
      <Panel title={t('analytics.viewsPerDay')}>
        <BarChart points={summary.daily ?? []} />
      </Panel>
      <div className="grid gap-6 lg:grid-cols-2">
        <Panel title={t('analytics.sources')} description={t('analytics.sourcesHint')}>
          {sources.length === 0 ? (
            <p className="text-sm text-muted">{t('analytics.noData')}</p>
          ) : (
            <div className="grid gap-3">
              {sources.map(([k, v]) => (
                <Meter key={k} label={t('analytics.src.' + k, { defaultValue: k })} value={v} max={maxSource} />
              ))}
            </div>
          )}
        </Panel>
        {top.length > 0 ? (
          <Panel title={t('analytics.topCards')}>
            <div className="grid gap-3">
              {top.map((c) => (
                <Meter key={c.card_id} label={c.name || '—'} value={c.views} max={maxTop} />
              ))}
            </div>
          </Panel>
        ) : (
          extra
        )}
      </div>
    </div>
  )
}
