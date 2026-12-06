type CardLike = Record<string, unknown>

export type SignatureTemplate = 'compact' | 'wide' | 'stacked'

export function cardToSignatureData(card: CardLike) {
  return {
    firstname: card.firstname,
    lastname: card.lastname,
    job: card.job,
    company: card.company,
    email: card.email,
    numbers_mobile: card.numbers_mobile,
    numbers_phone: card.numbers_phone,
    website: card.website,
    bio: card.bio,
  }
}

function allowedHref(href: string): boolean {
  const h = href.trim().toLowerCase()
  return (
    h.startsWith('https://') ||
    h.startsWith('http://') ||
    h.startsWith('mailto:') ||
    h.startsWith('tel:')
  )
}

function escapeHtml(s: string): string {
  return s
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#39;')
}

export function buildSignatureHtml(card: CardLike, options: {
  template: SignatureTemplate
  color: string
  bannerUrl?: string
  cardUrl?: string
  photoUrl?: string
}) {
  const name = escapeHtml(`${card.firstname ?? ''} ${card.lastname ?? ''}`.trim() || String(card.company ?? ''))
  const job = escapeHtml(String(card.job ?? ''))
  const company = escapeHtml(String(card.company ?? ''))
  const email = escapeHtml(String(card.email ?? ''))
  const phone = escapeHtml(String(card.numbers_mobile ?? card.numbers_phone ?? ''))
  const website = escapeHtml(String(card.website ?? ''))
  const color = escapeHtml(options.color)

  const link = (href: string, label: string) => {
    if (!href || !allowedHref(href)) return escapeHtml(label)
    const safeHref = escapeHtml(href)
    const safeLabel = escapeHtml(label)
    return `<a href="${safeHref}" style="color:${color};text-decoration:none;">${safeLabel}</a>`
  }

  const cardLink = options.cardUrl && allowedHref(options.cardUrl) ? link(options.cardUrl, 'Carte web') : ''
  const photo =
    options.photoUrl && allowedHref(options.photoUrl)
      ? `<img src="${escapeHtml(options.photoUrl)}" alt="" width="72" height="72" style="border-radius:50%;display:block;" />`
      : ''

  if (options.template === 'wide') {
    return `<table cellpadding="0" cellspacing="0" border="0" style="font-family:Arial,sans-serif;font-size:14px;color:#333;">
      <tr>
        ${photo ? `<td style="padding-right:12px;vertical-align:top;">${photo}</td>` : ''}
        <td>
          <motion-line style="font-size:18px;font-weight:bold;color:${color};">${name}</motion-line>
          <div>${job}${company ? ` — ${company}` : ''}</div>
          <div>${link(`mailto:${email}`, email)} · ${phone}</div>
          <div>${link(website, website)} ${cardLink ? '· ' + cardLink : ''}</div>
        </td>
      </tr>
    </table>`.replace(/<motion-line/g, '<div').replace(/<\/motion-line>/g, '</div>')
  }

  if (options.template === 'stacked') {
    const banner =
      options.bannerUrl && allowedHref(options.bannerUrl)
        ? `<tr><td><img src="${escapeHtml(options.bannerUrl)}" alt="" width="520" style="max-width:100%;display:block;border:0;" /></td></tr>`
        : ''
    return `<table cellpadding="0" cellspacing="0" border="0" style="font-family:Arial,sans-serif;font-size:13px;color:#333;">
      ${banner}
      <tr><td style="padding-top:10px;font-size:17px;font-weight:bold;color:${color};">${name}</td></tr>
      <tr><td>${job} · ${company}</td></tr>
      <tr><td>${phone}</td></tr>
      <tr><td>${link(`mailto:${email}`, email)}</td></tr>
      <tr><td>${link(website, website)}</td></tr>
      <tr><td>${cardLink}</td></tr>
    </table>`
  }

  return `<table cellpadding="0" cellspacing="0" border="0" style="font-family:Arial,sans-serif;font-size:13px;color:#333;">
    <tr>
      <td style="border-left:4px solid ${color};padding-left:12px;vertical-align:top;">
        ${photo}
        <div style="font-size:16px;font-weight:bold;color:${color};padding-top:6px;">${name}</div>
        <div>${job}</div>
        <div>${company}</div>
        <div style="padding-top:6px;">${link(`mailto:${email}`, email)}</div>
        <div>${phone}</div>
        <div>${link(website, website)}</div>
        <div>${cardLink}</div>
      </td>
    </tr>
  </table>`
}