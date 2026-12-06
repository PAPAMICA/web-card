import { useEffect, useMemo, useState } from 'react'
import { channelIconClass, channelLink, type SocialChannel } from '../lib/channels'

type Props = {
  data: Record<string, unknown>
  publicId: string
  preview?: boolean
}

function str(d: Record<string, unknown>, k: string) {
  return String(d[k] ?? '').trim()
}

function extraNum(extra: unknown, key: string, def: number) {
  if (extra && typeof extra === 'object' && key in extra) {
    const v = Number((extra as Record<string, unknown>)[key])
    return Number.isFinite(v) ? v : def
  }
  return def
}

function channels(data: Record<string, unknown>): SocialChannel[] {
  const code = data.code as { channels?: SocialChannel[] } | undefined
  return code?.channels?.filter((c) => c.link && !String(c.link).startsWith('<')) ?? []
}

export function ClassicCard({ data, publicId, preview }: Props) {
  const [welcomeOn, setWelcomeOn] = useState(true)
  const [shareOpen, setShareOpen] = useState(false)
  const [copied, setCopied] = useState(false)

  const showPreview = data.showPreview
  const welcomeExtra = data.welcome_extra
  const pageUrl = typeof window !== 'undefined' ? window.location.href : str(data, 'url')
  const vcardHref = preview ? '#' : `/${publicId}/vcard.vcf`
  const sharing = data.sharing !== false
  const showDirections = Boolean(data.show_directions)

  const avatarUrl = str(data, 'avatar') || `/${publicId}/assets/avatar.jpg`
  const welcomeUrl = str(data, 'welcome_screen') || avatarUrl

  useEffect(() => {
    const linkBase = document.createElement('link')
    linkBase.rel = 'stylesheet'
    const urls = ['/classic/styles.css', '/classic/extras.css', `/${publicId}/card.css`]
    const links = urls.map((href) => {
      const el = document.createElement('link')
      el.rel = 'stylesheet'
      el.href = href
      document.head.appendChild(el)
      return el
    })
    return () => links.forEach((el) => document.head.removeChild(el))
  }, [publicId])

  useEffect(() => {
    if (showPreview === 'infinite') return
    const ms = typeof showPreview === 'number' ? showPreview * 800 : 1200
    const t = window.setTimeout(() => setWelcomeOn(false), ms)
    return () => window.clearTimeout(t)
  }, [showPreview])

  const name = useMemo(() => {
    const n = `${str(data, 'firstname')} ${str(data, 'lastname')}`.trim()
    return n || str(data, 'company')
  }, [data])

  const hasContact = Boolean(
    str(data, 'numbers_mobile') || str(data, 'numbers_phone') || str(data, 'email') ||
      ((str(data, 'city') || str(data, 'street')) && showDirections),
  )

  async function copyUrl() {
    await navigator.clipboard.writeText(pageUrl)
    setCopied(true)
    window.setTimeout(() => setCopied(false), 2000)
  }

  const welcomeZoom = extraNum(welcomeExtra, 'zoom', 50) * 2

  return (
    <div className="wc-classic-scope">
      <div id="dvcard-body" className="whiteTheme">
        {welcomeOn && (
          <div className={`loading-welcome welcome-screen${welcomeOn ? ' active' : ''}`}>
            <div className="progress">
              <div className="loading-bar indeterminate" />
            </div>
            <div className="helper" />
            <img
              id="welcomeImg"
              src={welcomeUrl}
              alt=""
              width={welcomeZoom}
              height={welcomeZoom}
              className={showPreview === 'infinite' ? 'wc-welcome-pulse' : undefined}
            />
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
                  <h6 className="title dynamicTextColor">{str(data, 'job')}</h6>
                </div>
                {hasContact && (
                  <div className="vcard-functions">
                    <div className="vcard-functions-wrapper">
                      {(str(data, 'numbers_mobile') || str(data, 'numbers_phone')) && (
                        <a className="header-button" href={`tel:${str(data, 'numbers_mobile') || str(data, 'numbers_phone')}`}>
                          <i className="icon-phone dynamicTextColor" />
                          <small className="dynamicTextColor">Appeler</small>
                        </a>
                      )}
                      {str(data, 'email') && (
                        <a className="header-button" href={`mailto:${str(data, 'email')}`}>
                          <i className="icon-send dynamicTextColor" />
                          <small className="dynamicTextColor">Email</small>
                        </a>
                      )}
                      {showDirections && (str(data, 'street') || str(data, 'city')) && (
                        <a
                          className="header-button"
                          href={`https://maps.google.com/?q=${encodeURIComponent(
                            `${str(data, 'street')} ${str(data, 'city')} ${str(data, 'country')}`,
                          )}`}
                          target="_blank"
                          rel="noreferrer"
                        >
                          <i className="icon-map-pin dynamicTextColor" />
                          <small className="dynamicTextColor">Directions</small>
                        </a>
                      )}
                    </div>
                  </div>
                )}
              </div>
            </div>
            <div className="vcard-body-wrapper">
              <div className="vcard-body">
                <div id="dvcard-details" className={sharing ? 'vcard-details--share' : undefined}>
                  {channels(data).length > 0 && (
                    <div className="vcard-row">
                      <div className="vcard-social">
                        <div className="socialMedia-container">
                          <i className="icon-social-media" />
                          <div className="channels-padding mt-0">
                            {channels(data).map((ch) => (
                              <a
                                key={ch.name + ch.link}
                                href={channelLink(ch)}
                                className="channel-container"
                                target="_blank"
                                rel="noreferrer"
                              >
                                <div className="table-cell-middle pl-55 pos-relative">
                                  <div className={channelIconClass(ch.name)}>
                                    {ch.name !== 'Snapchat' && (
                                      <i className={`icon-social-${channelIconClass(ch.name).replace('channel-bgd-', '')}`} />
                                    )}
                                  </div>
                                </div>
                              </a>
                            ))}
                          </div>
                        </div>
                      </div>
                    </div>
                  )}
                  {str(data, 'bio') && (
                    <>
                      <div className="vcard-row">
                        <i className="icon icon-underline" />
                        <h4>{str(data, 'bio')}</h4>
                      </div>
                      <div className="vcard-separator" />
                    </>
                  )}
                  {str(data, 'numbers_mobile') && (
                    <div className="vcard-row">
                      <i className="icon icon-phone" />
                      <h4><a href={`tel:${str(data, 'numbers_mobile')}`}>{str(data, 'numbers_mobile')}</a></h4>
                      <small>Mobile</small>
                    </div>
                  )}
                  {str(data, 'numbers_phone') && (
                    <div className="vcard-row pt0">
                      {!str(data, 'numbers_mobile') && <i className="icon icon-phone" />}
                      <h4><a href={`tel:${str(data, 'numbers_phone')}`}>{str(data, 'numbers_phone')}</a></h4>
                      <small>Téléphone</small>
                    </div>
                  )}
                  {str(data, 'numbers_fax') && (
                    <div className="vcard-row pt0">
                      <h4>{str(data, 'numbers_fax')}</h4>
                      <small>Fax</small>
                    </div>
                  )}
                  {(str(data, 'numbers_mobile') || str(data, 'numbers_phone')) && <div className="vcard-separator" />}
                  {str(data, 'email') && (
                    <div className="vcard-row">
                      <i className="icon icon-mail" />
                      <h4><a href={`mailto:${str(data, 'email')}`}>{str(data, 'email')}</a></h4>
                      <small>Email</small>
                    </div>
                  )}
                  {(str(data, 'street') || str(data, 'company')) && <div className="vcard-separator" />}
                  {str(data, 'company') && (
                    <div className="vcard-row">
                      <i className="icon icon-work" />
                      <h4>{str(data, 'company')}</h4>
                      {str(data, 'job') && <small>{str(data, 'job')}</small>}
                    </div>
                  )}
                  {(str(data, 'venue') || str(data, 'city') || str(data, 'street')) && (
                    <>
                      <div className="vcard-separator" />
                      <div className="vcard-row">
                        <i className="icon icon-event-location" />
                        {str(data, 'venue') && <h4>{str(data, 'venue')}</h4>}
                        <h4>{str(data, 'street')} {str(data, 'street_number')}</h4>
                        <h4>
                          {str(data, 'city')}
                          {(str(data, 'state') || str(data, 'zip')) && (
                            <span>, {str(data, 'state')} {str(data, 'zip')}</span>
                          )}
                        </h4>
                        <h4>{str(data, 'country')}</h4>
                        {showDirections && str(data, 'city') && (
                          <MapLink data={data} />
                        )}
                      </div>
                    </>
                  )}
                  {str(data, 'website') && (
                    <>
                      <div className="vcard-separator" />
                      <div className="vcard-row">
                        <i className="icon icon-earth" />
                        <h4><a href={str(data, 'website')} target="_blank" rel="noreferrer">{str(data, 'website')}</a></h4>
                        <small>Site web</small>
                      </div>
                    </>
                  )}
                  <ClassicFabs
                    vcardHref={vcardHref}
                    sharing={sharing}
                    shareOpen={shareOpen}
                    setShareOpen={setShareOpen}
                    pageUrl={pageUrl}
                    copied={copied}
                    copyUrl={copyUrl}
                  />
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

function MapLink({ data }: { data: Record<string, unknown> }) {
  const q = encodeURIComponent(`${str(data, 'street')} ${str(data, 'city')} ${str(data, 'country')}`)
  return (
    <div className="floated-container">
      <a
        className="event-slim-button ripplelink left_15 mt-10"
        href={`https://maps.google.com/?q=${q}`}
        target="_blank"
        rel="noreferrer"
      >
        Afficher sur la carte
      </a>
    </div>
  )
}

function ClassicFabs({
  vcardHref,
  sharing,
  shareOpen,
  setShareOpen,
  pageUrl,
  copied,
  copyUrl,
}: {
  vcardHref: string
  sharing: boolean
  shareOpen: boolean
  setShareOpen: (v: boolean) => void
  pageUrl: string
  copied: boolean
  copyUrl: () => void
}) {
  return (
    <>
      <div className="vcard-row follow-scroll contactData-container fixed-button">
        <div className="fabs" id="saveContact">
          <a href={vcardHref} className="fab wc-fab-download">
            <span className="hidden-xs">
              <i className="prime iconFab icon-fab-share-add" />
              Télécharger le contact
            </span>
            <i className="prime iconFab icon-fab-share-add visible-xs" />
          </a>
        </div>
      </div>
      {sharing && (
        <ShareFab
          shareOpen={shareOpen}
          setShareOpen={setShareOpen}
          pageUrl={pageUrl}
          copied={copied}
          copyUrl={copyUrl}
        />
      )}
    </>
  )
}

function ShareFab({
  shareOpen,
  setShareOpen,
  pageUrl,
  copied,
  copyUrl,
}: {
  shareOpen: boolean
  setShareOpen: (v: boolean) => void
  pageUrl: string
  copied: boolean
  copyUrl: () => void
}) {
  return (
    <div className="vcard-row follow-scroll share-container fixed-button fixed-button--share-button">
      <div className={`fabs${shareOpen ? ' open' : ''}`} id="shareFab">
        {shareOpen && (
          <div className="fixed-blur-bgd">
            <div className="chat">
              <div className="fab-body">
                <button type="button" className="iconFab icon-fab-close" onClick={() => setShareOpen(false)} aria-label="Fermer" />
                <div className="fab-header wc-fab-header-text">Partager</div>
                <ul className="ssk-block ssk-md">
                  <li>
                    <a href={`https://www.facebook.com/sharer/sharer.php?u=${encodeURIComponent(pageUrl)}`} target="_blank" rel="noreferrer">Facebook</a>
                  </li>
                  <li>
                    <a href={`https://twitter.com/intent/tweet?url=${encodeURIComponent(pageUrl)}`} target="_blank" rel="noreferrer">Twitter</a>
                  </li>
                  <li>
                    <a href={`https://wa.me/?text=${encodeURIComponent(pageUrl)}`} target="_blank" rel="noreferrer">Whatsapp</a>
                  </li>
                  <li>
                    <a href={`mailto:?body=${encodeURIComponent(pageUrl)}`}>Email</a>
                  </li>
                  <li>
                    <input id="shortUrl" value={pageUrl} readOnly />
                    <button type="button" id="copyButton" onClick={() => void copyUrl()}>Copier</button>
                    {copied && <div className="ifCopySucceed">Lien copié !</div>}
                  </li>
                </ul>
              </div>
            </div>
          </div>
        )}
        <button type="button" className="fab white-bgd" onClick={() => setShareOpen(!shareOpen)}>
          <span className="hidden-xs">
            <i className="prime icon iconFab icon-fab-share" />
            Partager cette page
          </span>
          <i className="prime icon iconFab icon-fab-share visible-xs" />
        </button>
      </div>
    </div>
  )
}