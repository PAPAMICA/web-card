import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { addressLines, channelUrl, channels, displayName, isLight, mapsUrl, networkIcon, safeHref, str, telHref } from '../lib/card'
import { useCssVars } from '../lib/hooks'
import type { PublicCard } from '../lib/types'
import { LeadForm, track } from './parts'
import { ShareSheet } from './ShareSheet'
import type { CardMode } from './ModernCard'

function num(v: unknown, def: number): number {
  const n = Number(v)
  return Number.isFinite(n) && n > 0 ? n : def
}

/** Historical "Classic" design of the imported cards (legacy Angular template). */
export function ClassicCard({ card, mode }: { card: PublicCard; mode: CardMode }) {
  const { t } = useTranslation()
  const d = card.data
  const live = mode === 'public'
  const [welcome, setWelcome] = useState(live)
  const [shareOpen, setShareOpen] = useState(false)
  const avatar = card.assets.avatar
  const welcomeImg = card.assets.welcome || avatar
  const welcomeExtra = d.welcome_extra ?? {}
  const ref = useCssVars<HTMLDivElement>({
    '--wc-color1': card.color1,
    '--wc-color2': card.color2,
    '--wc-avatar': avatar ? `url("${avatar}")` : null,
    '--wc-welcome-bg': welcomeExtra.background || '#ffffff',
    '--wc-welcome-size': num(welcomeExtra.zoom, 50) * 2 + 'px',
    '--wc-fab-text': isLight(card.color2) ? '#111111' : '#ffffff',
  })

  useEffect(() => {
    if (!live || d.showPreview === 'infinite') return
    const ms = typeof d.showPreview === 'number' && d.showPreview > 0 ? d.showPreview * 800 : 900
    const id = window.setTimeout(() => setWelcome(false), ms)
    return () => window.clearTimeout(id)
  }, [live, d.showPreview])

  const name = displayName(d)
  const phones = (d.phones ?? []).filter((p) => p.value)
  const emails = (d.emails ?? []).filter((e) => e.value)
  const addresses = d.addresses ?? []
  const socials = channels(d)
  const links = (d.links ?? []).filter((l) => l.url)
  const showDirections = d.show_directions !== false
  const href = (u: string) => (live ? u : undefined)
  const mainPhone = phones.find((p) => p.type === 'mobile') ?? phones[0]

  return (
    <div ref={ref} className="wc-classic-scope">
      <div id="dvcard-body" className="whiteTheme">
        {welcome && welcomeImg && (
          <div className="loading-welcome welcome-screen active">
            <div className="progress">
              <div className="loading-bar indeterminate" />
            </div>
            <div className="helper" />
            <img id="welcomeImg" src={welcomeImg} alt="" className={d.showPreview === 'infinite' ? 'wc-welcome-pulse' : undefined} />
          </div>
        )}
        <div className="vcard-template style2" id="rootElement">
          <div className="bgd-shadow" />
          <div className="page-home page">
            <div className="vcard-header gradient-red-orange-bg">
              <div className="vcard-header-wrapper">
                <div className="vcard-top-info">
                  <div className="img" role="img" aria-label={name} />
                  <h2 className="name dynamicTextColor">{name}</h2>
                  <h6 className="title dynamicTextColor">{str(d.job)}</h6>
                </div>
                <div className="vcard-functions">
                  <div className="vcard-functions-wrapper">
                    {mainPhone && (
                      <a className="header-button" href={href(telHref(mainPhone.value))} onClick={() => track(card.public_id, 'contact.click', 'phone', live)}>
                        <i className="icon-phone dynamicTextColor" />
                        <small className="dynamicTextColor">{t('card.call')}</small>
                      </a>
                    )}
                    {emails[0] && (
                      <a className="header-button" href={href('mailto:' + emails[0].value)} onClick={() => track(card.public_id, 'contact.click', 'email', live)}>
                        <i className="icon-send dynamicTextColor" />
                        <small className="dynamicTextColor">{t('card.email')}</small>
                      </a>
                    )}
                    {showDirections && addresses[0] && (
                      <a className="header-button" href={href(mapsUrl(addresses[0]))} target="_blank" rel="noopener noreferrer">
                        <i className="icon-map-pin dynamicTextColor" />
                        <small className="dynamicTextColor">{t('card.directions')}</small>
                      </a>
                    )}
                  </div>
                </div>
              </div>
            </div>
            <div className="vcard-body-wrapper">
              <div className="vcard-body">
                <div id="dvcard-details" className={d.sharing !== false ? 'vcard-details--share' : undefined}>
                  {socials.length > 0 && (
                    <div className="vcard-row">
                      <div className="vcard-social">
                        <div className="socialMedia-container">
                          <i className="icon-social-media" />
                          <div className="channels-padding mt-0">
                            {socials.map((c, i) => (
                              <a key={i} href={href(safeHref(channelUrl(c)))} className="channel-container" target="_blank" rel="noopener noreferrer" aria-label={c.name} onClick={() => track(card.public_id, 'link.click', c.name, live)}>
                                <div className="table-cell-middle pl-55 pos-relative">
                                  <div className={'channel-bgd-' + networkIcon(c.name).replace('-', '')}>
                                    <i className={'icon-social-' + networkIcon(c.name)} />
                                  </div>
                                </div>
                              </a>
                            ))}
                          </div>
                        </div>
                      </div>
                    </div>
                  )}
                  {str(d.bio) && (
                    <>
                      <div className="vcard-row">
                        <i className="icon icon-underline" />
                        <h4>{str(d.bio)}</h4>
                      </div>
                      <div className="vcard-separator" />
                    </>
                  )}
                  {phones.map((p, i) => (
                    <div key={'p' + i} className={i === 0 ? 'vcard-row' : 'vcard-row pt0'}>
                      {i === 0 && <i className={p.type === 'fax' ? 'icon icon-fax' : 'icon icon-phone'} />}
                      <h4>{p.type === 'fax' ? p.value : <a href={href(telHref(p.value))}>{p.value}</a>}</h4>
                      <small>{p.label || t('card.phoneTypes.' + p.type, { defaultValue: p.type })}</small>
                    </div>
                  ))}
                  {phones.length > 0 && <div className="vcard-separator" />}
                  {emails.map((e, i) => (
                    <div key={'e' + i} className={i === 0 ? 'vcard-row' : 'vcard-row pt0'}>
                      {i === 0 && <i className="icon icon-mail" />}
                      <h4>
                        <a href={href('mailto:' + e.value)}>{e.value}</a>
                      </h4>
                      <small>{e.label || t('card.emailTypes.' + e.type, { defaultValue: e.type })}</small>
                    </div>
                  ))}
                  {str(d.company) && (
                    <>
                      <div className="vcard-separator" />
                      <div className="vcard-row">
                        <i className="icon icon-work" />
                        <h4>{str(d.company)}</h4>
                        {str(d.job) && <small>{str(d.job)}</small>}
                      </div>
                    </>
                  )}
                  {addresses.map((a, i) => (
                    <div key={'a' + i}>
                      <div className="vcard-separator" />
                      <div className="vcard-row">
                        <i className="icon icon-event-location" />
                        {addressLines(a).map((l, j) => (
                          <h4 key={j}>{l}</h4>
                        ))}
                        <small>{a.label || t('card.addressTypes.' + a.type, { defaultValue: a.type })}</small>
                        {showDirections && (
                          <div className="floated-container">
                            <a className="event-slim-button ripplelink left_15 mt-10" href={href(mapsUrl(a))} target="_blank" rel="noopener noreferrer">
                              {t('card.showOnMap')}
                            </a>
                          </div>
                        )}
                      </div>
                    </div>
                  ))}
                  {str(d.website) && (
                    <>
                      <div className="vcard-separator" />
                      <div className="vcard-row">
                        <i className="icon icon-earth" />
                        <h4>
                          <a href={href(safeHref(str(d.website)))} target="_blank" rel="noopener noreferrer">
                            {str(d.website)}
                          </a>
                        </h4>
                        <small>{t('card.website')}</small>
                      </div>
                    </>
                  )}
                  {links.map((l, i) => (
                    <div key={'l' + i} className="vcard-row pt0">
                      <h4>
                        <a href={href(safeHref(l.url))} target="_blank" rel="noopener noreferrer" onClick={() => track(card.public_id, 'link.click', l.label || l.url, live)}>
                          {l.label || l.url}
                        </a>
                      </h4>
                    </div>
                  ))}
                  {(card.wallet.apple || card.wallet.google) && (
                    <div className="vcard-row wc-classic-wallet">
                      {card.wallet.apple && (
                        <a className="event-slim-button" href={href(`/${card.public_id}/wallet.pkpass`)}>
                          {t('card.appleWallet')}
                        </a>
                      )}
                      {card.wallet.google && (
                        <a className="event-slim-button" href={href(`/${card.public_id}/wallet/google`)}>
                          {t('card.googleWallet')}
                        </a>
                      )}
                    </div>
                  )}
                  {card.lead_form && (
                    <div className="vcard-row wc-classic-lead">
                      <LeadForm publicId={card.public_id} consentText={card.lead_form.consent_text} consentVersion={card.lead_form.consent_version} preview={!live} />
                    </div>
                  )}
                  {card.brand?.legal_footer && <p className="wc-classic-legal">{card.brand.legal_footer}</p>}

                  <div className="vcard-row follow-scroll contactData-container fixed-button">
                    <div className="fabs" id="saveContact">
                      <a href={href(card.links.vcard)} className="fab wc-fab-download" onClick={() => track(card.public_id, 'contact.click', 'vcard', live)}>
                        <span className="hidden-xs">
                          <i className="prime iconFab icon-fab-share-add" />
                          {t('card.save')}
                        </span>
                        <i className="prime iconFab icon-fab-share-add visible-xs" />
                      </a>
                    </div>
                  </div>
                  {d.sharing !== false && (
                    <div className="vcard-row follow-scroll share-container fixed-button fixed-button--share-button">
                      <div className="fabs" id="shareFab">
                        <button type="button" className="fab white-bgd" onClick={() => live && setShareOpen(true)}>
                          <span className="hidden-xs">
                            <i className="prime icon iconFab icon-fab-share" />
                            {t('card.sharePage')}
                          </span>
                          <i className="prime icon iconFab icon-fab-share visible-xs" />
                        </button>
                      </div>
                    </div>
                  )}
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
      {live && shareOpen && <ShareSheet url={card.url} name={name} onClose={() => setShareOpen(false)} onShare={(m) => track(card.public_id, 'share', m, true)} />}
    </div>
  )
}
