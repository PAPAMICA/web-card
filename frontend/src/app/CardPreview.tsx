import type { MouseEvent } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCopy, IconEdit, IconExternal, IconEye, IconPlus, IconQr } from '../components/icons'
import { useToast } from '../components/ui'
import { coverLogo } from '../lib/coverLogo'
import { displayName, initials, str, THEMES } from '../lib/card'
import { copyText, useCssVars } from '../lib/hooks'
import type { Card } from '../lib/types'
import { cardStatus } from './CardTile'

function themeName(card: Card, t: (k: string) => string): string {
  if (card.design_name) return card.design_name
  const th = card.theme || 'modern'
  return (THEMES as readonly string[]).includes(th) ? t('themes.' + th + '.name') : th
}

export function CardPreview({ card, showSourceTags }: { card: Card; showSourceTags?: boolean }) {
  const { t } = useTranslation()
  const toast = useToast()
  const coverRef = useCssVars<HTMLDivElement>({ '--c1': card.color1, '--c2': card.color2 })
  const cover = card.assets.banner || card.assets.welcome
  const logo = coverLogo(card)
  const name = displayName(card.data) || card.label || t('card.unnamed')
  const job = str(card.data.job)
  const company = str(card.data.company)
  const status = cardStatus(card)
  const url = card.url?.trim()
  const editTo = `/app/cards/${card.id}`

  async function copyLink(e: MouseEvent) {
    e.preventDefault()
    if (url && (await copyText(url))) toast(t('common.copied'))
  }

  const sourceTags =
    showSourceTags &&
    (card.source === 'legacy_import' || card.source === 'csv_import' || card.profile === 'personal') && (
      <div className="dash-cp-tags">
        {card.source === 'legacy_import' && <span className="dash-cp-tag">{t('cards.legacy')}</span>}
        {card.source === 'csv_import' && <span className="dash-cp-tag">{t('cards.csv')}</span>}
        {card.profile === 'personal' && <span className="dash-cp-tag">{t('cards.personal')}</span>}
      </div>
    )

  return (
    <article className="dash-cp">
      <Link to={editTo} className="dash-cp-main" aria-label={t('dashboard.cardOpenAria', { name })}>
        <div ref={coverRef} className={cover ? 'dash-cp-cover dash-cp-cover-photo' : 'dash-cp-cover'}>
          {cover && <img src={cover} alt="" className="dash-cp-cover-img" loading="lazy" />}
          <span className={'dash-cp-status dash-cp-status-' + status}>
            <span className="dash-cp-dot" aria-hidden="true" />
            {t('cards.status.' + status)}
          </span>
          {logo && (
            <span className={logo.plate ? 'dash-cp-logo dash-cp-logo-plate' : 'dash-cp-logo'}>
              <img src={logo.src} alt="" loading="lazy" />
            </span>
          )}
        </div>
        <div className="dash-cp-body">
          <div className={card.assets.avatar ? 'dash-cp-avatar dash-cp-avatar-photo' : 'dash-cp-avatar'}>
            {card.assets.avatar ? <img src={card.assets.avatar} alt="" loading="lazy" /> : <span>{initials(card.data)}</span>}
          </div>
          <p className="dash-cp-name" title={name}>
            {name}
          </p>
          <p className="dash-cp-sub" title={job}>
            {job || '\u00a0'}
          </p>
          <p className="dash-cp-company" title={company}>
            {company || '\u00a0'}
          </p>
          <div className="dash-cp-meta">
            <span className="dash-cp-views">
              <IconEye size={14} />
              {t('cards.views', { count: card.view_count })}
            </span>
            <span className="dash-cp-design" title={themeName(card, t)}>
              {themeName(card, t)}
            </span>
          </div>
          {sourceTags}
        </div>
      </Link>
      <div className="dash-cp-actions">
        <Link to={editTo} className="dash-cp-action" aria-label={t('dashboard.cardActions.edit')} data-tip={t('dashboard.cardActions.edit')}>
          <IconEdit size={16} />
        </Link>
        <Link to={`${editTo}/share`} className="dash-cp-action" aria-label={t('dashboard.cardActions.share')} data-tip={t('dashboard.cardActions.share')}>
          <IconQr size={16} />
        </Link>
        <button type="button" className="dash-cp-action" aria-label={t('dashboard.cardActions.copy')} data-tip={t('dashboard.cardActions.copy')} disabled={!url} onClick={(e) => void copyLink(e)}>
          <IconCopy size={16} />
        </button>
        {url && status === 'live' ? (
          <a href={url} target="_blank" rel="noopener noreferrer" className="dash-cp-action" aria-label={t('dashboard.cardActions.openPublic')} data-tip={t('dashboard.cardActions.openPublic')}>
            <IconExternal size={16} />
          </a>
        ) : (
          <span className="dash-cp-action dash-cp-action-off" aria-hidden="true">
            <IconExternal size={16} />
          </span>
        )}
      </div>
    </article>
  )
}

export function NewCardTile({ onClick }: { onClick: () => void }) {
  const { t } = useTranslation()
  return (
    <button type="button" className="dash-cp-new" onClick={onClick}>
      <span className="dash-cp-new-icon">
        <IconPlus size={22} />
      </span>
      <span className="dash-cp-new-title">{t('dashboard.newCardTile')}</span>
      <span className="dash-cp-new-text">{t('dashboard.newCardTileText')}</span>
    </button>
  )
}