import { contrast } from './color'
import { isDarkBackground } from './logo'

export const VBG_TEMPLATES = ['studio', 'brand', 'panel', 'nameplate', 'horizon', 'frame'] as const
export type VbgTemplate = (typeof VBG_TEMPLATES)[number]

/** Template ids saved before the redesign, mapped to the closest current design. */
export const LEGACY_VBG_TEMPLATES: Record<string, VbgTemplate> = {
  minimal: 'studio',
  mono: 'studio',
  blur: 'studio',
  watermark: 'studio',
  light: 'studio',
  dark: 'studio',
  gradient: 'brand',
  brand: 'panel',
  block: 'panel',
  lowerthird: 'nameplate',
  corporate: 'horizon',
  geometric: 'frame',
  qrcorner: 'frame',
}

export function normalizeVbgTemplate(raw: unknown): VbgTemplate {
  const s = typeof raw === 'string' ? raw : ''
  if ((VBG_TEMPLATES as readonly string[]).includes(s)) return s as VbgTemplate
  return LEGACY_VBG_TEMPLATES[s] ?? 'studio'
}

export const VBG_PRESETS = {
  fhd: { w: 1920, h: 1080 },
  hd: { w: 1280, h: 720 },
  uhd: { w: 3840, h: 2160 },
  teams: { w: 1920, h: 1080 },
  zoom: { w: 1920, h: 1080 },
  meet: { w: 1920, h: 1080 },
} as const
export type VbgPreset = keyof typeof VBG_PRESETS

export const VBG_FONTS = {
  inter: "'Inter', system-ui, sans-serif",
  poppins: "'Poppins', system-ui, sans-serif",
  roboto: "'Roboto', system-ui, sans-serif",
  'source-serif': "'Source Serif 4', Georgia, serif",
  playfair: "'Playfair Display', Georgia, serif",
  jetbrains: "'JetBrains Mono', ui-monospace, monospace",
} as const
export type VbgFont = keyof typeof VBG_FONTS

export type LogoPos = 'tl' | 'tr' | 'bl' | 'br' | 'none'
export type QrPos = 'text' | 'corner'
export type Plate = 'photo' | 'logo' | 'none'

export type VbgOptions = {
  template: VbgTemplate
  tone: 'light' | 'dark'
  color1: string
  color2: string
  accent: string
  gradient: boolean
  side: 'left' | 'right'
  font: VbgFont
  plate: Plate
  showName: boolean
  showJob: boolean
  showCompany: boolean
  showPhone: boolean
  showEmail: boolean
  showWebsite: boolean
  tagline: string
  qr: boolean
  qrPos: QrPos
  qrLabel: boolean
  logoPos: LogoPos
  logoSize: number
  swap_photo_logo: boolean
}

export type VbgContent = {
  name: string
  job: string
  company: string
  phone: string
  email: string
  website: string
  qrCaption: string
}

export type VbgImages = {
  logo?: HTMLImageElement | null
  logoDark?: HTMLImageElement | null
  photo?: HTMLImageElement | null
  qr?: HTMLImageElement | null
}

/** Defaults for options added after the first saved designs, plus the mapping of retired ones. */
export function migrateVbgOptions(raw: Record<string, unknown>): Partial<VbgOptions> {
  const src = typeof raw.template === 'string' ? raw.template : typeof raw.style === 'string' ? raw.style : ''
  const out: Partial<VbgOptions> = { template: normalizeVbgTemplate(src) }
  if (src === 'dark') out.tone = 'dark'
  if (src === 'qrcorner') out.qrPos = 'corner'
  if (typeof raw.showContact === 'boolean') {
    for (const k of ['showPhone', 'showEmail', 'showWebsite'] as const) if (typeof raw[k] !== 'boolean') out[k] = raw.showContact
  }
  return out
}

const INK = '#111318'
const LIGHT = { top: '#f6f6f4', bottom: '#e8e9ec', surface: '#ffffff', muted: '#5b6270', line: '#111318' }
const DARK = { top: '#1b1e24', bottom: '#0f1115', surface: '#20242c', muted: '#a3aab6', line: '#ffffff' }

function onColor(bg: string): string {
  return contrast('#ffffff', bg) >= contrast(INK, bg) ? '#ffffff' : INK
}

function alpha(hex: string, a: number): string {
  const h = hex.replace('#', '')
  const n = parseInt(h.length === 3 ? h.replace(/./g, (c) => c + c) : h, 16)
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${a})`
}

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

function paintColor(ctx: CanvasRenderingContext2D, o: VbgOptions, x: number, y: number, w: number, h: number) {
  if (o.gradient) {
    const g = ctx.createLinearGradient(x, y, x + w, y + h)
    g.addColorStop(0, o.color1)
    g.addColorStop(1, o.color2)
    ctx.fillStyle = g
  } else {
    ctx.fillStyle = o.color1
  }
  ctx.fillRect(x, y, w, h)
}

function colorMid(o: VbgOptions): string {
  return o.gradient ? mix(o.color1, o.color2) : o.color1
}

function mix(a: string, b: string): string {
  const p = (h: string) => parseInt(h.replace('#', '').padEnd(6, '0').slice(0, 6), 16)
  const x = p(a)
  const y = p(b)
  const c = (sh: number) => Math.round((((x >> sh) & 255) + ((y >> sh) & 255)) / 2)
  return '#' + [16, 8, 0].map((sh) => c(sh).toString(16).padStart(2, '0')).join('')
}

/** Paints the neutral room shared by the light-surface templates. */
function room(ctx: CanvasRenderingContext2D, o: VbgOptions, W: number, H: number) {
  const t = o.tone === 'dark' ? DARK : LIGHT
  const g = ctx.createLinearGradient(0, 0, 0, H)
  g.addColorStop(0, t.top)
  g.addColorStop(1, t.bottom)
  ctx.fillStyle = g
  ctx.fillRect(0, 0, W, H)
  const glow = ctx.createRadialGradient(W / 2, H * 0.3, 0, W / 2, H * 0.3, W * 0.6)
  glow.addColorStop(0, o.tone === 'dark' ? 'rgba(255,255,255,0.05)' : 'rgba(255,255,255,0.7)')
  glow.addColorStop(1, 'rgba(255,255,255,0)')
  ctx.fillStyle = glow
  ctx.fillRect(0, 0, W, H)
}

type Zone = { x0: number; x1: number; y1: number; bg: string; ink: string; muted: string; accent: string; plate?: { r: number; bg: string } }

/** Paints the template and returns the zone the information block must sit in. */
function paint(ctx: CanvasRenderingContext2D, o: VbgOptions, W: number, H: number, s: number): Zone {
  const t = o.tone === 'dark' ? DARK : LIGHT
  const left = o.side === 'left'
  const M = 96 * s
  const col = W * 0.34
  const roomAccent = contrast(o.accent, t.top) >= 3 ? o.accent : contrast(o.color1, t.top) >= 3 ? o.color1 : t.line
  const neutral: Zone = { x0: left ? M : W - M - col, x1: left ? M + col : W - M, y1: H - M, bg: t.top, ink: o.tone === 'dark' ? '#ffffff' : INK, muted: t.muted, accent: roomAccent }
  switch (o.template) {
    case 'studio': {
      room(ctx, o, W, H)
      ctx.fillStyle = alpha(t.line, 0.06)
      ctx.fillRect(0, H * 0.74, W, Math.max(1, s))
      return neutral
    }
    case 'brand': {
      paintColor(ctx, o, 0, 0, W, H)
      const sheen = ctx.createRadialGradient(left ? W : 0, 0, 0, left ? W : 0, 0, W * 0.75)
      sheen.addColorStop(0, 'rgba(255,255,255,0.14)')
      sheen.addColorStop(1, 'rgba(255,255,255,0)')
      ctx.fillStyle = sheen
      ctx.fillRect(0, 0, W, H)
      const bg = colorMid(o)
      const ink = onColor(bg)
      ctx.strokeStyle = alpha(ink, 0.07)
      ctx.lineWidth = 2 * s
      const cx = left ? W + 40 * s : -40 * s
      for (let i = 1; i <= 4; i++) {
        ctx.beginPath()
        ctx.arc(cx, -40 * s, 260 * s * i, 0, Math.PI * 2)
        ctx.stroke()
      }
      return { ...neutral, bg, ink, muted: alpha(ink, 0.78), accent: ink }
    }
    case 'panel': {
      room(ctx, o, W, H)
      const pw = W * 0.36
      const px = left ? 0 : W - pw
      paintColor(ctx, o, px, 0, pw, H)
      ctx.fillStyle = o.accent
      ctx.fillRect(left ? pw - 6 * s : px, 0, 6 * s, H)
      const bg = colorMid(o)
      const ink = onColor(bg)
      const pad = 88 * s
      return { x0: px + pad - (left ? 0 : -6 * s), x1: px + pw - pad - (left ? 6 * s : 0), y1: H - M, bg, ink, muted: alpha(ink, 0.78), accent: ink }
    }
    case 'nameplate': {
      room(ctx, o, W, H)
      const tint = ctx.createRadialGradient(left ? W * 0.9 : W * 0.1, H * 0.2, 0, left ? W * 0.9 : W * 0.1, H * 0.2, W * 0.5)
      tint.addColorStop(0, alpha(o.color1, o.tone === 'dark' ? 0.22 : 0.12))
      tint.addColorStop(1, alpha(o.color1, 0))
      ctx.fillStyle = tint
      ctx.fillRect(0, 0, W, H)
      return { ...neutral, bg: t.surface, plate: { r: 20 * s, bg: t.surface } }
    }
    case 'horizon': {
      room(ctx, o, W, H)
      return { ...neutral, bg: colorMid(o), ink: onColor(colorMid(o)), muted: alpha(onColor(colorMid(o)), 0.8), accent: onColor(colorMid(o)) }
    }
    case 'frame': {
      room(ctx, o, W, H)
      const step = 64 * s
      ctx.strokeStyle = alpha(t.line, o.tone === 'dark' ? 0.05 : 0.045)
      ctx.lineWidth = Math.max(1, s)
      ctx.beginPath()
      for (let x = step; x < W; x += step) {
        ctx.moveTo(x, 0)
        ctx.lineTo(x, H)
      }
      for (let y = step; y < H; y += step) {
        ctx.moveTo(0, y)
        ctx.lineTo(W, y)
      }
      ctx.stroke()
      const fade = ctx.createRadialGradient(W / 2, H / 2, H * 0.1, W / 2, H / 2, W * 0.42)
      fade.addColorStop(0, t.top)
      fade.addColorStop(1, alpha(t.top, 0))
      ctx.fillStyle = fade
      ctx.fillRect(0, 0, W, H)
      const inset = 48 * s
      const len = 56 * s
      ctx.strokeStyle = roomAccent
      ctx.lineWidth = 3 * s
      ctx.beginPath()
      for (const [cx, cy, dx, dy] of [
        [inset, inset, 1, 1],
        [W - inset, inset, -1, 1],
        [inset, H - inset, 1, -1],
        [W - inset, H - inset, -1, -1],
      ]) {
        ctx.moveTo(cx, cy + dy * len)
        ctx.lineTo(cx, cy)
        ctx.lineTo(cx + dx * len, cy)
      }
      ctx.stroke()
      return neutral
    }
  }
  return neutral
}

/** Corners actually used by the logo and the QR code, after resolving collisions. */
export function placements(o: VbgOptions): { logo: LogoPos; qrCorner: LogoPos | null } {
  const textSide = o.side === 'left' ? 'l' : 'r'
  const qrCorner: LogoPos | null = o.qr && o.qrPos === 'corner' ? (('t' + textSide) as LogoPos) : null
  let logo = o.logoPos
  if (logo !== 'none') {
    // The bottom corner on the text side belongs to the text block.
    if (logo === 'b' + textSide) logo = ('t' + textSide) as LogoPos
    if (logo === qrCorner) logo = ('t' + (textSide === 'l' ? 'r' : 'l')) as LogoPos
    if (o.template === 'horizon' && logo.startsWith('b')) logo = ('t' + logo[1]) as LogoPos
  }
  return { logo, qrCorner }
}

/** Colour behind the logo, used to choose the light or dark logo variant. */
export function logoBackground(o: VbgOptions, pos: LogoPos = placements(o).logo): string {
  const t = o.tone === 'dark' ? DARK : LIGHT
  const onTextSide = pos.endsWith(o.side === 'left' ? 'l' : 'r')
  switch (o.template) {
    case 'brand':
      return colorMid(o)
    case 'panel':
      return onTextSide ? colorMid(o) : pos.startsWith('t') ? t.top : t.bottom
  }
  return pos.startsWith('t') ? t.top : t.bottom
}

function chooseLogo(images: VbgImages, bg: string): HTMLImageElement | null | undefined {
  if (images.logoDark && images.logoDark.naturalWidth && isDarkBackground(bg)) return images.logoDark
  return images.logo && images.logo.naturalWidth ? images.logo : images.logoDark
}

function fitFont(ctx: CanvasRenderingContext2D, text: string, weight: number, size: number, family: string, maxW: number): number {
  let px = size
  ctx.font = `${weight} ${px}px ${family}`
  while (px > 12 && ctx.measureText(text).width > maxW) {
    px -= 1
    ctx.font = `${weight} ${px}px ${family}`
  }
  return px
}

const ICONS = {
  phone: 'M5 3h3.5l1.8 4.5-2.3 1.4a11 11 0 0 0 7.1 7.1l1.4-2.3L21 15.5V19a2 2 0 0 1-2 2A16 16 0 0 1 3 5a2 2 0 0 1 2-2Z',
  email: 'M5 5h14a2 2 0 0 1 2 2v10a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V7a2 2 0 0 1 2-2ZM3.5 6l8.5 7 8.5-7',
  website: 'M3 12a9 9 0 1 0 18 0a9 9 0 1 0-18 0M3 12h18M12 3c2.5 2.6 3.8 5.6 3.8 9s-1.3 6.4-3.8 9c-2.5-2.6-3.8-5.6-3.8-9S9.5 5.6 12 3Z',
}

function drawIcon(ctx: CanvasRenderingContext2D, name: keyof typeof ICONS, x: number, y: number, size: number, color: string) {
  if (typeof Path2D === 'undefined') return
  ctx.save()
  ctx.translate(x, y)
  ctx.scale(size / 24, size / 24)
  ctx.strokeStyle = color
  ctx.lineWidth = 1.8
  ctx.lineJoin = 'round'
  ctx.lineCap = 'round'
  ctx.stroke(new Path2D(ICONS[name]))
  ctx.restore()
}

type Line = { kind: 'eyebrow' | 'name' | 'job' | 'company' | 'contact'; text: string; icon?: keyof typeof ICONS }

function contentLines(o: VbgOptions, c: VbgContent): Line[] {
  const lines: Line[] = []
  if (o.tagline.trim()) lines.push({ kind: 'eyebrow', text: o.tagline.trim().toUpperCase() })
  if (o.showName && c.name) lines.push({ kind: 'name', text: c.name })
  if (o.showJob && c.job) lines.push({ kind: 'job', text: c.job })
  if (o.showCompany && c.company) lines.push({ kind: 'company', text: c.company })
  if (o.showPhone && c.phone) lines.push({ kind: 'contact', text: c.phone, icon: 'phone' })
  if (o.showEmail && c.email) lines.push({ kind: 'contact', text: c.email, icon: 'email' })
  if (o.showWebsite && c.website) lines.push({ kind: 'contact', text: c.website, icon: 'website' })
  return lines
}

const STYLE = {
  eyebrow: { size: 18, weight: 600, gap: 0, after: 18 },
  name: { size: 58, weight: 700, gap: 0, after: 6 },
  job: { size: 28, weight: 500, gap: 8, after: 0 },
  company: { size: 24, weight: 600, gap: 10, after: 0 },
  contact: { size: 22, weight: 400, gap: 12, after: 0 },
}

function lineHeight(l: Line, s: number, prev?: Line): number {
  const st = STYLE[l.kind]
  const extra = l.kind === 'contact' && prev && prev.kind !== 'contact' ? 18 : 0
  return (st.gap + extra + st.size * 1.2 + st.after) * s
}

export function renderVbg(canvas: HTMLCanvasElement, W: number, H: number, o: VbgOptions, c: VbgContent, images: VbgImages) {
  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const s = H / 1080
  const M = 96 * s
  const left = o.side === 'left'
  const family = VBG_FONTS[o.font] ?? VBG_FONTS.inter
  const zone = paint(ctx, o, W, H, s)
  const { logo: logoPos, qrCorner } = placements(o)
  const qrImg = o.qr && images.qr && images.qr.naturalWidth ? images.qr : null
  const qrInline = qrImg && o.qrPos === 'text'
  const qrSize = (qrCorner ? 200 : 152) * s

  const hasPhoto = !!images.photo?.naturalWidth
  const logoForPlate = chooseLogo(images, zone.plate?.bg ?? zone.bg)
  const hasLogo = !!logoForPlate?.naturalWidth
  let plate: Plate = o.plate
  let cornerPhoto = false
  if (o.swap_photo_logo && hasPhoto && hasLogo && o.logoPos !== 'none') {
    if (plate === 'photo') {
      plate = 'logo'
      cornerPhoto = true
    } else if (plate === 'logo') {
      plate = 'photo'
    }
  }
  const plateImg = plate === 'photo' ? images.photo : plate === 'logo' ? logoForPlate : null
  const plateSize = (plate === 'photo' ? 120 : 64) * s
  const lines = contentLines(o, c)

  let textH = 0
  lines.forEach((l, i) => (textH += lineHeight(l, s, lines[i - 1])))
  const plateH = plateImg && plateImg.naturalWidth ? plateSize + 28 * s : 0
  const ruleH = o.template === 'studio' || o.template === 'frame' ? 28 * s : 0
  const blockH = plateH + ruleH + textH
  const qrBlock = qrInline ? qrSize + (o.qrLabel ? 40 * s : 0) : 0

  let x0 = zone.x0
  let x1 = zone.x1
  let bottom = zone.y1
  // Horizon: a full-width band sized to the content, anchored to the bottom edge.
  if (o.template === 'horizon') {
    const bandH = Math.max(blockH, qrBlock) + 2 * 64 * s
    const y = H - bandH
    paintColor(ctx, o, 0, y, W, bandH)
    ctx.fillStyle = o.accent
    ctx.fillRect(0, y - 4 * s, W, 4 * s)
    bottom = H - 64 * s
  }
  if (zone.plate) {
    const pad = 44 * s
    const width = Math.min(W * 0.34, zone.x1 - zone.x0 + pad)
    const ph = blockH + 2 * pad
    const w = width + (qrInline ? qrSize + 40 * s : 0)
    const px = left ? M : W - M - w
    const py = H - M - Math.max(ph, qrBlock + 2 * pad)
    ctx.save()
    ctx.shadowColor = 'rgba(15,17,21,0.18)'
    ctx.shadowBlur = 48 * s
    ctx.shadowOffsetY = 16 * s
    ctx.fillStyle = zone.plate.bg
    roundRect(ctx, px, py, w, H - M - py, zone.plate.r)
    ctx.fill()
    ctx.restore()
    ctx.save()
    roundRect(ctx, px, py, w, H - M - py, zone.plate.r)
    ctx.clip()
    ctx.fillStyle = o.accent
    ctx.fillRect(left ? px : px + w - 6 * s, py, 6 * s, H - M - py)
    ctx.restore()
    x0 = px + pad
    x1 = px + w - pad
    bottom = H - M - pad
  }

  // The QR code sits on the outer edge of the block; the text moves inwards.
  if (qrInline) {
    const gap = 40 * s
    const qx = left ? x0 : x1 - qrSize
    const qy = bottom - qrBlock
    drawQr(ctx, qrImg, qx, qy, qrSize, s, zone)
    if (o.qrLabel && c.qrCaption) caption(ctx, c.qrCaption, qx + qrSize / 2, qy + qrSize + 32 * s, s, family, zone.ink)
    if (left) x0 += qrSize + gap
    else x1 -= qrSize + gap
  }
  const maxW = Math.max(120 * s, x1 - x0)
  const tx = left ? x0 : x1
  ctx.textAlign = left ? 'left' : 'right'
  ctx.textBaseline = 'alphabetic'

  let y = bottom - blockH
  if (plateH) {
    drawPlate(ctx, plateImg!, { ...o, plate }, left ? x0 : x1, y, plateSize, s, zone)
    y += plateH
  }
  if (ruleH) {
    ctx.fillStyle = zone.accent
    ctx.fillRect(left ? x0 : x1 - 48 * s, y, 48 * s, 4 * s)
    y += ruleH
  }
  // Contact lines share one size, set by the longest one.
  let contactPx = STYLE.contact.size * s
  for (const l of lines) if (l.kind === 'contact') contactPx = Math.min(contactPx, fitFont(ctx, l.text, STYLE.contact.weight, contactPx, family, maxW - 34 * s))
  lines.forEach((l, i) => {
    const st = STYLE[l.kind]
    const h = lineHeight(l, s, lines[i - 1])
    const iconW = l.icon ? 34 * s : 0
    const px = l.kind === 'contact' ? contactPx : fitFont(ctx, l.text, st.weight, st.size * s, family, maxW - iconW)
    ctx.font = `${st.weight} ${px}px ${family}`
    if (l.kind === 'eyebrow') ctx.letterSpacing = `${2 * s}px`
    const color = l.kind === 'name' ? zone.ink : l.kind === 'eyebrow' || l.kind === 'company' ? zone.accent : zone.muted
    ctx.fillStyle = color
    const base = y + h - st.after * s - px * 0.22
    if (l.icon) {
      const iconSize = 22 * s
      const ix = left ? tx : tx - iconSize
      drawIcon(ctx, l.icon, ix, base - px * 0.78, iconSize, zone.accent)
      ctx.fillText(l.text, left ? tx + iconW : tx - iconW, base)
    } else {
      ctx.fillText(l.text, tx, base)
    }
    ctx.letterSpacing = '0px'
    y += h
  })

  if (qrImg && qrCorner) {
    const qx = qrCorner.endsWith('l') ? M : W - M - qrSize
    drawQr(ctx, qrImg, qx, M, qrSize, s, zone)
    if (o.qrLabel && c.qrCaption) caption(ctx, c.qrCaption, qx + qrSize / 2, M + qrSize + 40 * s, s, family, o.template === 'brand' ? zone.ink : o.tone === 'dark' ? '#ffffff' : INK)
  }

  const logo = chooseLogo(images, logoBackground(o, logoPos))
  // A logo already placed next to the name is not repeated in a corner.
  if (cornerPhoto && images.photo?.naturalWidth) {
    const size = o.logoSize * s * 0.55
    const lx = logoPos.endsWith('l') ? M : W - M - size
    const ly = logoPos.startsWith('t') ? M : H - M - size
    ctx.save()
    ctx.beginPath()
    ctx.arc(lx + size / 2, ly + size / 2, size / 2, 0, Math.PI * 2)
    ctx.clip()
    const r = Math.max(size / images.photo.naturalWidth, size / images.photo.naturalHeight)
    const w = images.photo.naturalWidth * r
    const h = images.photo.naturalHeight * r
    ctx.drawImage(images.photo, lx + (size - w) / 2, ly + (size - h) / 2, w, h)
    ctx.restore()
  } else if (logoPos !== 'none' && plate !== 'logo' && logo && logo.naturalWidth) {
    const maxH = o.logoSize * s * 0.6
    const r = Math.min(maxH / logo.naturalHeight, (W * 0.2) / logo.naturalWidth)
    const w = logo.naturalWidth * r
    const h = logo.naturalHeight * r
    const lx = logoPos.endsWith('l') ? M : W - M - w
    const ly = logoPos.startsWith('t') ? M : H - M - h
    ctx.drawImage(logo, lx, ly, w, h)
  }
}

function drawQr(ctx: CanvasRenderingContext2D, img: HTMLImageElement, x: number, y: number, size: number, s: number, zone: Zone) {
  const pad = 14 * s
  ctx.save()
  if (!zone.plate) {
    ctx.shadowColor = 'rgba(15,17,21,0.12)'
    ctx.shadowBlur = 24 * s
  }
  ctx.fillStyle = '#ffffff'
  roundRect(ctx, x - pad, y - pad, size + pad * 2, size + pad * 2, 14 * s)
  ctx.fill()
  ctx.restore()
  if (zone.plate) {
    ctx.strokeStyle = 'rgba(15,17,21,0.08)'
    ctx.lineWidth = Math.max(1, s)
    roundRect(ctx, x - pad, y - pad, size + pad * 2, size + pad * 2, 14 * s)
    ctx.stroke()
  }
  ctx.drawImage(img, x, y, size, size)
}

function caption(ctx: CanvasRenderingContext2D, text: string, cx: number, y: number, s: number, family: string, color: string) {
  ctx.save()
  ctx.textAlign = 'center'
  ctx.fillStyle = color
  ctx.font = `600 ${18 * s}px ${family}`
  ctx.fillText(text, cx, y)
  ctx.restore()
}

function drawPlate(ctx: CanvasRenderingContext2D, img: HTMLImageElement, o: VbgOptions, edge: number, y: number, size: number, s: number, zone: Zone) {
  if (!img.naturalWidth) return
  if (o.plate === 'photo') {
    const x = o.side === 'left' ? edge : edge - size
    const ring = 4 * s
    ctx.save()
    ctx.fillStyle = zone.plate ? zone.plate.bg : zone.bg
    ctx.beginPath()
    ctx.arc(x + size / 2, y + size / 2, size / 2 + ring, 0, Math.PI * 2)
    ctx.fill()
    ctx.beginPath()
    ctx.arc(x + size / 2, y + size / 2, size / 2, 0, Math.PI * 2)
    ctx.clip()
    const r = Math.max(size / img.naturalWidth, size / img.naturalHeight)
    const w = img.naturalWidth * r
    const h = img.naturalHeight * r
    ctx.drawImage(img, x + (size - w) / 2, y + (size - h) / 2, w, h)
    ctx.restore()
    return
  }
  const r = Math.min(size / img.naturalHeight, (size * 4) / img.naturalWidth)
  const w = img.naturalWidth * r
  const h = img.naturalHeight * r
  ctx.drawImage(img, o.side === 'left' ? edge : edge - w, y + (size - h) / 2, w, h)
}

export function loadImage(src?: string): Promise<HTMLImageElement | null> {
  if (!src) return Promise.resolve(null)
  return new Promise((resolve) => {
    const img = new Image()
    img.decoding = 'async'
    img.onload = () => resolve(img)
    img.onerror = () => resolve(null)
    img.src = src
  })
}
