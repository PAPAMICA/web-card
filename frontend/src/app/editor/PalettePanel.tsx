import { useTranslation } from 'react-i18next'
import { Badge, Button, Panel, Spinner } from '../../components/ui'
import { contrast, level } from '../../lib/color'
import { useCssVars } from '../../lib/hooks'
import type { PaletteSuggestion } from '../../lib/types'

export function ContrastBadge({ fg, bg, min = 4.5 }: { fg: string; bg: string; min?: number }) {
  const { t } = useTranslation()
  const ratio = contrast(fg, bg)
  const lv = level(ratio)
  const ok = ratio >= min
  return (
    <Badge tone={ok ? 'success' : lv === 'large' ? 'warning' : 'danger'}>
      {t('palette.ratio', { ratio: ratio.toFixed(1) })} · {t('palette.level.' + lv)}
    </Badge>
  )
}

function Chip({ color, label }: { color: string; label?: string }) {
  const ref = useCssVars<HTMLSpanElement>({ '--chip': color })
  return (
    <span className="inline-flex items-center gap-1.5 text-xs text-muted">
      <span ref={ref} className="palette-chip" aria-hidden="true" />
      {label ?? color}
    </span>
  )
}

/** Shows the colours detected in the logo and lets the user apply them. */
export function PalettePanel({
  palette,
  loading,
  disabled,
  current,
  onApply,
  onDetect,
}: {
  palette?: PaletteSuggestion
  loading: boolean
  disabled?: boolean
  current: { color1: string; color2: string; accent: string }
  onApply: (p: PaletteSuggestion) => void
  onDetect: () => void
}) {
  const { t } = useTranslation()
  const has = Boolean(palette && palette.primary)
  const applied = has && palette!.primary === current.color1 && palette!.secondary === current.color2 && palette!.accent === current.accent
  return (
    <Panel
      title={t('palette.title')}
      description={t('palette.hint')}
      actions={
        <Button variant="ghost" size="sm" onClick={onDetect} disabled={loading}>
          {loading ? <Spinner small /> : t('palette.detect')}
        </Button>
      }
    >
      {!has && !loading && <p className="text-sm text-muted">{t('palette.none')}</p>}
      {has && (
        <div className="grid gap-3">
          <div className="flex flex-wrap gap-3">
            <Chip color={palette!.primary} label={t('palette.primary') + ' ' + palette!.primary} />
            <Chip color={palette!.secondary} label={t('palette.secondary') + ' ' + palette!.secondary} />
            <Chip color={palette!.accent} label={t('palette.accent') + ' ' + palette!.accent} />
          </div>
          {palette!.colors.length > 0 && (
            <div className="flex flex-wrap items-center gap-2">
              <span className="text-xs text-muted">{t('palette.detected')}</span>
              {palette!.colors.map((c) => (
                <Chip key={c} color={c} />
              ))}
            </div>
          )}
          <div className="flex flex-wrap items-center gap-2 text-xs text-muted">
            <span>{t('palette.whiteOnPrimary')}</span>
            <ContrastBadge fg="#ffffff" bg={palette!.primary} />
            {palette!.adjusted && <span>{t('palette.adjusted')}</span>}
          </div>
          <div>
            <Button size="sm" onClick={() => onApply(palette!)} disabled={disabled || applied}>
              {applied ? t('palette.applied') : t('palette.apply')}
            </Button>
          </div>
        </div>
      )}
    </Panel>
  )
}
