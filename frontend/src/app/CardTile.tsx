import type { MouseEvent } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCopy, IconEdit, IconExternal, IconQr } from '../components/icons'
import { Badge, useToast } from '../components/ui'
import { displayName, initials, isLight, str, THEMES } from '../lib/card'
import { copyText, useCssVars } from '../lib/hooks'
import type { Card } from '../lib/types'

export function cardStatus(c: Card): 'live' | 'disabled' | 'deleted' {
  if (c.deleted_at) return 'deleted'
  if (c.disabled_at) return 'disabled'
  return 'live'
}

export function CardBadges({ card }: { card: Card }) {
  const { t } = useTranslation()
  const st = cardStatus(card)
  return (
    <div className="flex flex-wrap gap-1">
      <Badge tone={st === 'live' ? 'success' : st === 'disabled' ? 'warning' : 'danger'}>{t('cards.status.' + st)}</Badge>
      {card.source === 'legacy_import' && <Badge tone="info">{t('cards.legacy')}</Badge>}
      {card.source === 'csv_import' && <Badge>{t('cards.csv')}</Badge>}
      {card.profile === 'personal' && <Badge>{t('cards.personal')}</Badge>}
      {card.design_name && <Badge tone="brand">{t('designs.badge', { name: card.design_name })}</Badge>}
    </div>
  )
}

function themeLabel(card: Card, t: (k: string) => string): string {
  const th = card.theme || 'modern'
  if ((THEMES as readonly string[]).includes(th)) return t('themes.' + th + '.name')
  return th
}

function coverUrl(card: Card): string {
  return card.assets.banner || card.assets.welcome || ''
}

function pickLogo(card: Card): string {
  return card.assets.logo || ''
}

export function CardTile({ card, to, quickActions }: { card: Card; to: string; quickActions?: boolean }) {
  const { t } = useTranslation()
  const toast = useToast()
  const cover = coverUrl(card)
  const bannerVars = { '--c1': card.color1, '--c2': card.color2 }
  const bannerRef = useCssVars<HTMLDivElement>(bannerVars)
  const name = displayName(card.data) || t('card.unnamed')
  const design = themeLabel(card, t)
  const logo = pickLogo(card)
  const logoOnLight = isLight(card.color1) || isLight(card.color2)

  async function copyLink(e: MouseEvent) {
    e.preventDefault()
    e.stopPropagation()
    const url = card.url?.trim()
    if (!url) return
    if (await copyText(url)) toast(t('common.copied'))
  }

  const body = (
    <>
      <div ref={bannerRef} className={cxBanner(cover)}>
        {cover ? <img src={cover} alt="" className="tile-banner-photo" /> : null}
        {logo ? <img src={logo} alt="" className={cx('tile-banner-logo', logoOnLight && 'tile-banner-logo-dark')} /> : null}
      </div>
      <div className="tile-body">
        <div className="tile-head">
          <div className={cx('tile-avatar', card.assets.avatar && 'tile-avatar-photo')}>
            {card.assets.avatar ? <img src={card.assets.avatar} alt="" /> : initials(card.data)}
          </div>
          <div className="tile-head-text min-w-0 flex-1">
            <p className="truncate font-semibold text-ink" title={card.label || name}>
              {card.label || name}
            </p>
            <p className="truncate text-sm text-muted" title={[str(card.data.job), str(card.data.company)].filter(Boolean).join(' · ')}>
              {[str(card.data.job), str(card.data.company)].filter(Boolean).join(' · ') || '—'}
            </p>
          </div>
        </div>
        <TileMetaRow card={card} design={design} quickActions={quickActions} />
      </div>
    </>
  )

  if (quickActions) {
    return (
      <article className="card-tile card-tile-rich">
        <Link to={to} className="card-tile-main">
          {body}
        </Link>
        <div className="tile-actions">
          <Link to={to} className="icon-btn tile-action" title={t('dashboard.cardActions.open')}>
            <IconExternal size={16} />
            <span className="sr-only">{t('dashboard.cardActions.open')}</span>
          </Link>
          <Link to={`/app/cards/${card.id}`} className="icon-btn tile-action" title={t('dashboard.cardActions.edit')}>
            <IconEdit size={16} />
            <span className="sr-only">{t('dashboard.cardActions.edit')}</span>
          </Link>
          <Link to={`/app/cards/${card.id}/share`} className="icon-btn tile-action" title={t('dashboard.cardActions.share')}>
            <IconQr size={16} />
            <span className="sr-only">{t('dashboard.cardActions.share')}</span>
          </Link>
          <button type="button" className="icon-btn tile-action" title={t('dashboard.cardActions.copy')} onClick={(e) => void copyLink(e)}>
            <IconCopy size={16} />
            <span className="sr-only">{t('dashboard.cardActions.copy')}</span>
          </button>
        </div>
      </article>
    )
  }

  return (
    <Link to={to} className="card-tile">
      {body}
    </Link>
  )
}

function cx(...parts: (string | false | undefined)[]) {
  return parts.filter(Boolean).join(' ')
}

function cxBanner(cover: string) {
  return cover ? 'tile-banner tile-banner-cover' : 'tile-banner'
}

function TileMetaRow({ card, design, quickActions }: { card: Card; design: string; quickActions?: boolean }) {
  const { t } = useTranslation()
  return (
    <div className="mt-3 flex items-end justify-between gap-2">
      <div className="min-w-0 flex-1">
        <span className="theme-chip" title={design}>
          {design}
        </span>
        {!quickActions && (
          <div className="mt-2 flex items-center justify-between gap-2">
            <CardBadges card={card} />
            <span className="shrink-0 text-xs text-muted">{t('cards.views', { count: card.view_count })}</span>
          </div>
        )}
      </div>
      {quickActions && <span className="shrink-0 text-xs tabular-nums text-muted">{t('cards.views', { count: card.view_count })}</span>}
    </div>
  )
}