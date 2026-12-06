import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { cx } from '../components/ui'
import { IconDownload, IconGlobe, IconLink, IconMail, IconPhone, IconPin, IconPlay, IconQr, IconShare, IconWallet } from '../components/icons'
import { addressLines, channelUrl, channels, displayName, fontClass, initials, mapsUrl, safeHref, str, telHref, youtubeEmbed } from '../lib/card'
import { useCssVars } from '../lib/hooks'
import type { PublicCard } from '../lib/types'
import { LeadForm, SocialIcon, track } from './parts'
import { ShareSheet } from './ShareSheet'

export type CardMode = 'public' | 'preview' | 'thumb'

export function ModernCard({ card, mode }: { card: PublicCard; mode: CardMode }) {
  const { t } = useTranslation()
  const d = card.data
  const live = mode === 'public'
  const name = displayName(d) || t('card.unnamed')
  const [shareOpen, setShareOpen] = useState(false)
  const ref = useCssVars<HTMLDivElement>({
    '--c1': card.color1,
    '--c2': card.color2,
    '--accent': card.accent_color || null,
    '--banner': card.assets.banner ? `url("${card.assets.banner}")` : null,
  })
  const phones = (d.phones ?? []).filter((p) => p.value)
  const emails = (d.emails ?? []).filter((e) => e.value)
  const addresses = d.addresses ?? []
  const links = (d.links ?? []).filter((l) => l.url)
  const socials = channels(d)
  const primaryPhone = phones.find((p) => p.type === 'mobile') ?? phones[0]
  const primaryEmail = emails[0]
  const firstAddress = addresses[0]
  const showDirections = d.show_directions !== false
  const href = (u: string) => (live ? u : undefined)
  const onLink = (target: string) => () => track(card.public_id, 'link.click', target, live)
  const vcard = card.links.vcard
  const video = live && card.video_url ? youtubeEmbed(card.video_url) : ''
  const jobLine = [str(d.job), str(d.department)].filter(Boolean).join(' · ')

  return (
    <div ref={ref} className={cx('wc-card', `wc-theme-${card.theme}`, fontClass(card.font_family), `wc-mode-${card.color_mode || 'light'}`, mode === 'thumb' && 'wc-thumb')}>
      <div className={cx('wc-banner', card.assets.banner && 'wc-banner-img')} />
      <div className="wc-head">
        <div className="wc-avatar">{card.assets.avatar ? <img src={card.assets.avatar} alt={name} /> : <span>{initials(d)}</span>}</div>
        <h1 className="wc-name">
          {str(d.prefix) && <span className="wc-prefix">{str(d.prefix)} </span>}
          {name}
          {str(d.suffix) && <span className="wc-prefix">, {str(d.suffix)}</span>}
        </h1>
        {str(d.pronouns) && <p className="wc-pronouns">{str(d.pronouns)}</p>}
        {jobLine && <p className="wc-job">{jobLine}</p>}
        {str(d.company) && displayName(d) !== str(d.company) && <p className="wc-company">{str(d.company)}</p>}
        {str(d.headline) && <p className="wc-headline">{str(d.headline)}</p>}
        <CardLogo light={card.assets.logo} dark={card.assets.logo_dark} mode={card.color_mode} alt={str(d.company) || ''} />
      </div>

      <div className="wc-actions">
        {primaryPhone && (
          <a className="wc-action" href={href(telHref(primaryPhone.value))} onClick={() => track(card.public_id, 'contact.click', 'phone', live)}>
            <IconPhone size={20} />
            <span>{t('card.call')}</span>
          </a>
        )}
        {primaryEmail && (
          <a className="wc-action" href={href('mailto:' + primaryEmail.value)} onClick={() => track(card.public_id, 'contact.click', 'email', live)}>
            <IconMail size={20} />
            <span>{t('card.email')}</span>
          </a>
        )}
        {firstAddress && showDirections && (
          <a className="wc-action" href={href(mapsUrl(firstAddress))} target="_blank" rel="noopener noreferrer" onClick={() => track(card.public_id, 'contact.click', 'map', live)}>
            <IconPin size={20} />
            <span>{t('card.directions')}</span>
          </a>
        )}
        {d.sharing !== false && (
          <button type="button" className="wc-action" onClick={() => live && setShareOpen(true)}>
            <IconShare size={20} />
            <span>{t('card.share')}</span>
          </button>
        )}
      </div>

      <a className="wc-save" href={href(vcard)} onClick={() => track(card.public_id, 'contact.click', 'vcard', live)}>
        <IconDownload size={20} />
        {t('card.save')}
      </a>

      {str(d.bio) && <p className="wc-bio">{str(d.bio)}</p>}

      {video && (
        <div className="wc-video">
          <iframe src={video} title="Video" loading="lazy" allow="encrypted-media; picture-in-picture" allowFullScreen />
        </div>
      )}
      {!live && card.video_url && (
        <div className="wc-row">
          <IconPlay size={18} />
          <span className="wc-muted">{t('card.video')}</span>
        </div>
      )}

      {(phones.length > 0 || emails.length > 0 || addresses.length > 0 || str(d.website)) && (
        <div className="wc-section">
          {phones.map((p, i) => (
            <a key={'p' + i} className="wc-row" href={href(telHref(p.value))}>
              <IconPhone size={18} />
              <span className="wc-row-main">{p.value}</span>
              <span className="wc-row-label">{p.label || t('card.phoneTypes.' + p.type, { defaultValue: p.type })}</span>
            </a>
          ))}
          {emails.map((e, i) => (
            <a key={'e' + i} className="wc-row" href={href('mailto:' + e.value)}>
              <IconMail size={18} />
              <span className="wc-row-main">{e.value}</span>
              <span className="wc-row-label">{e.label || t('card.emailTypes.' + e.type, { defaultValue: e.type })}</span>
            </a>
          ))}
          {addresses.map((a, i) => (
            <a key={'a' + i} className="wc-row" href={showDirections ? href(mapsUrl(a)) : undefined} target="_blank" rel="noopener noreferrer">
              <IconPin size={18} />
              <span className="wc-row-main wc-multiline">{addressLines(a).join('\n')}</span>
              <span className="wc-row-label">{a.label || t('card.addressTypes.' + a.type, { defaultValue: a.type })}</span>
            </a>
          ))}
          {str(d.website) && (
            <a className="wc-row" href={href(safeHref(str(d.website)))} target="_blank" rel="noopener noreferrer" onClick={onLink('website')}>
              <IconGlobe size={18} />
              <span className="wc-row-main">{str(d.website).replace(/^https?:\/\//, '')}</span>
              <span className="wc-row-label">{t('card.website')}</span>
            </a>
          )}
        </div>
      )}

      {links.length > 0 && (
        <div className="wc-links">
          {links.map((l, i) => (
            <a key={i} className="wc-link" href={href(safeHref(l.url))} target="_blank" rel="noopener noreferrer" onClick={onLink(l.label || l.url)}>
              <IconLink size={18} />
              <span>{l.label || l.url.replace(/^https?:\/\//, '')}</span>
            </a>
          ))}
        </div>
      )}

      {socials.length > 0 && (
        <div className="wc-socials">
          {socials.map((c, i) => (
            <a key={i} className="wc-social" href={href(safeHref(channelUrl(c)))} target="_blank" rel="noopener noreferrer" title={c.label || c.name} aria-label={c.label || c.name} onClick={onLink(c.name)}>
              <SocialIcon name={c.name} />
            </a>
          ))}
        </div>
      )}

      {(card.wallet.apple || card.wallet.google) && (
        <div className="wc-wallet">
          {card.wallet.apple && (
            <a className="wc-wallet-btn" href={href(`/${card.public_id}/wallet.pkpass`)}>
              <IconWallet size={18} />
              {t('card.appleWallet')}
            </a>
          )}
          {card.wallet.google && (
            <a className="wc-wallet-btn" href={href(`/${card.public_id}/wallet/google`)} rel="noopener">
              <IconWallet size={18} />
              {t('card.googleWallet')}
            </a>
          )}
        </div>
      )}

      {d.show_qr !== false && mode !== 'thumb' && (
        <div className="wc-qr">
          {live ? <img src={`${card.links.qr}${card.links.qr.includes('?') ? '&' : '?'}size=240`} alt={t('card.qrAlt')} width={120} height={120} loading="lazy" /> : <IconQr size={72} />}
        </div>
      )}

      {card.lead_form && mode !== 'thumb' && <LeadForm publicId={card.public_id} consentText={card.lead_form.consent_text} consentVersion={card.lead_form.consent_version} preview={!live} />}

      <footer className="wc-footer">
        {card.brand?.legal_footer && <p className="wc-legal">{card.brand.legal_footer}</p>}
        <a href={live ? '/' : undefined} className="wc-powered">
          {t('card.poweredBy')}
        </a>
      </footer>

      {live && shareOpen && <ShareSheet url={card.url} name={name} onClose={() => setShareOpen(false)} onShare={(m) => track(card.public_id, 'share', m, true)} />}
    </div>
  )
}

/** The logo is never put on a plate: the variant made for the card background is shown instead. */
function CardLogo({ light, dark, mode, alt }: { light?: string; dark?: string; mode: string; alt: string }) {
  if (!light) return null
  if (!dark || mode === 'light' || !mode) return <img className="wc-logo" src={light} alt={alt} />
  if (mode === 'dark') return <img className="wc-logo" src={dark} alt={alt} />
  return (
    <picture>
      <source media="(prefers-color-scheme: dark)" srcSet={dark} />
      <img className="wc-logo" src={light} alt={alt} />
    </picture>
  )
}
