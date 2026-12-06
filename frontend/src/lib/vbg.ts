import { contrast } from './color'
import { isDarkBackground } from './logo'

export const VBG_TEMPLATES = ['minimal', 'gradient', 'blur', 'block', 'geometric', 'corporate', 'mono', 'watermark', 'lowerthird', 'qrcorner'] as const
export type VbgTemplate = (typeof VBG_TEMPLATES)[number]

/** Maps pre-v3 API style ids and saved `style` fields to the closest corporate template. */
export const LEGACY_VBG_TEMPLATES: Record<string, VbgTemplate> = {
  dark: 'mono',
  light: 'minimal',
  brand: 'block',
}

export function normalizeVbgTemplate(raw: unknown): VbgTemplate {
  const s = typeof raw === 'string' ? raw : ''
  if ((VBG_TEMPLATES as readonly string[]).includes(s)) return s as VbgTemplate
  return LEGACY_VBG_TEMPLATES[s] ?? 'gradient'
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

export type VbgOptions = {
  template: VbgTemplate
  tone: 'light' | 'dark'
  color1: string
  color2: string
  accent: string
  gradient: boolean
  side: 'left' | 'right'
  font: VbgFont
  showName: boolean
  showJob: boolean
  showCompany: boolean
  showContact: boolean
  qr: boolean
  logoPos: LogoPos
  logoSize: number
}

export type VbgContent = {
  name: string
  job: string
  company: string
  contact: string[]
  qrCaption: string
}

export type VbgImages = { logo?: HTMLImageElement | null; logoDark?: HTMLImageElement | null; qr?: HTMLImageElement | null }

const INK = '#0f172a'
const PAPER = '#f8fafc'
const NIGHT = '#0b1120'

function onColor(bg: string): string {
  return contrast('#ffffff', bg) >= contrast(INK, bg) ? '#ffffff' : INK
}

function alpha(hex: string, a: number): string {
  const h = hex.replace('#', '')
  const n = parseInt(h.length === 3 ? h.replace(/./g, (c) => c + c) : h, 16)
  return `rgba(${(n >> 16) & 255},${(n >> 8) & 255},${n & 255},${a})`
}

function fill(ctx: CanvasRenderingContext2D, o: VbgOptions, x: number, y: number, w: number, h: number) {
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

function roundRect(ctx: CanvasRenderingContext2D, x: number, y: number, w: number, h: number, r: number) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.arcTo(x + w, y, x + w, y + h, r)
  ctx.arcTo(x + w, y + h, x, y + h, r)
  ctx.arcTo(x, y + h, x, y, r)
  ctx.arcTo(x, y, x + w, y, r)
  ctx.closePath()
}

/** Paints the background and returns the colour text should use in the text zone. */
function background(ctx: CanvasRenderingContext2D, o: VbgOptions, W: number, H: number, s: number, images: VbgImages): { ink: string; band?: { y: number; h: number } } {
  const base = o.tone === 'dark' ? NIGHT : PAPER
  const baseInk = o.tone === 'dark' ? '#ffffff' : INK
  const left = o.side === 'left'
  ctx.fillStyle = base
  ctx.fillRect(0, 0, W, H)
  switch (o.template) {
    case 'minimal': {
      const ax = left ? 72 * s : W - 72 * s - 4 * s
      ctx.fillStyle = o.accent
      ctx.fillRect(ax, 72 * s, 4 * s, 96 * s)
      ctx.strokeStyle = alpha(o.color1, 0.12)
      ctx.lineWidth = 1
      ctx.beginPath()
      ctx.moveTo(left ? 72 * s : W - 72 * s, H - 120 * s)
      ctx.lineTo(left ? 320 * s : W - 72 * s, H - 120 * s)
      ctx.stroke()
      return { ink: baseInk }
    }
    case 'gradient': {
      const g = ctx.createLinearGradient(0, 0, W, H)
      g.addColorStop(0, o.color1)
      g.addColorStop(1, o.color2)
      ctx.fillStyle = g
      ctx.fillRect(0, 0, W, H)
      const wash = ctx.createRadialGradient(W / 2, H / 2, H * 0.15, W / 2, H / 2, W * 0.55)
      wash.addColorStop(0, 'rgba(255,255,255,0.12)')
      wash.addColorStop(1, 'rgba(0,0,0,0)')
      ctx.fillStyle = wash
      ctx.fillRect(0, 0, W, H)
      return { ink: onColor(o.color1) }
    }
    case 'blur': {
      const blobs: [number, number, number, string][] = [
        [0.08, 0.12, 0.5, o.color1],
        [0.92, 0.18, 0.45, o.color2],
        [0.1, 0.88, 0.4, o.color2],
        [0.88, 0.85, 0.38, o.accent],
      ]
      for (const [x, y, r, c] of blobs) {
        const g = ctx.createRadialGradient(x * W, y * H, 0, x * W, y * H, r * W)
        g.addColorStop(0, alpha(c, o.tone === 'dark' ? 0.35 : 0.28))
        g.addColorStop(1, alpha(c, 0))
        ctx.fillStyle = g
        ctx.fillRect(0, 0, W, H)
      }
      for (let i = 0; i < 4; i++) {
        const x = W * (0.28 + i * 0.12)
        const g = ctx.createLinearGradient(x, 0, x + W * 0.04, 0)
        g.addColorStop(0, 'rgba(255,255,255,0)')
        g.addColorStop(0.5, `rgba(255,255,255,${o.tone === 'dark' ? 0.03 : 0.12})`)
        g.addColorStop(1, 'rgba(255,255,255,0)')
        ctx.fillStyle = g
        ctx.fillRect(x, 0, W * 0.04, H)
      }
      return { ink: baseInk }
    }
    case 'block': {
      const bw = W * 0.34
      fill(ctx, o, left ? 0 : W - bw, 0, bw, H)
      ctx.fillStyle = o.accent
      const stripe = 4 * s
      ctx.fillRect(left ? bw - stripe : W - bw, 0, stripe, H)
      return { ink: onColor(o.color1) }
    }
    case 'geometric': {
      ctx.fillStyle = alpha(o.color1, o.tone === 'dark' ? 0.06 : 0.05)
      const step = 28 * s
      for (let y = 0; y < H; y += step) {
        for (let x = 0; x < W; x += step) {
          ctx.fillRect(x + step * 0.35, y + step * 0.35, 2 * s, 2 * s)
        }
      }
      ctx.fillStyle = alpha(o.accent, 0.07)
      ctx.fillRect(left ? 0 : W - W * 0.22, 0, W * 0.22, H)
      return { ink: baseInk }
    }
    case 'corporate': {
      const bh = 200 * s
      const y = H - bh
      fill(ctx, { ...o, gradient: false }, 0, y, W, bh)
      ctx.fillStyle = o.accent
      ctx.fillRect(0, y - 3 * s, W, 3 * s)
      return { ink: onColor(o.color1), band: { y, h: bh } }
    }
    case 'mono': {
      if (o.tone === 'dark') {
        ctx.fillStyle = '#0f172a'
        ctx.fillRect(0, 0, W, H)
      }
      ctx.fillStyle = o.accent
      ctx.fillRect(0, 0, W, 4 * s)
      return { ink: baseInk }
    }
    case 'watermark': {
      if (o.gradient) fill(ctx, o, 0, 0, W, H)
      const logo = chooseLogo(images, o.gradient ? o.color1 : base)
      if (logo && logo.naturalWidth) {
        const box = H * 0.75
        const r = Math.min(box / logo.naturalWidth, box / logo.naturalHeight)
        const w = logo.naturalWidth * r
        const h = logo.naturalHeight * r
        ctx.save()
        ctx.globalAlpha = 0.05
        ctx.drawImage(logo, (W - w) / 2, (H - h) / 2, w, h)
        ctx.restore()
      }
      return { ink: o.gradient ? onColor(o.color1) : baseInk }
    }
    case 'lowerthird': {
      if (o.gradient) {
        fill(ctx, o, 0, 0, W, H)
        ctx.fillStyle = o.tone === 'dark' ? 'rgba(15,23,42,0.4)' : 'rgba(248,250,252,0.5)'
        ctx.fillRect(0, 0, W, H)
      }
      const bw = W * 0.38
      const bh = 176 * s
      const y = H - bh - 84 * s
      const x = left ? 72 * s : W - bw - 72 * s
      ctx.fillStyle = o.tone === 'dark' ? 'rgba(15,23,42,0.9)' : 'rgba(255,255,255,0.94)'
      roundRect(ctx, x, y, bw, bh, 12 * s)
      ctx.fill()
      ctx.fillStyle = o.accent
      ctx.fillRect(left ? x + bw - 4 * s : x, y, 4 * s, bh)
      return { ink: baseInk, band: { y, h: bh } }
    }
    case 'qrcorner': {
      ctx.strokeStyle = alpha(o.color1, o.tone === 'dark' ? 0.2 : 0.1)
      ctx.lineWidth = 1
      const pad = 72 * s
      const side = left ? pad : W - pad - W * 0.26
      ctx.strokeRect(side, pad, W * 0.26, H * 0.42)
      return { ink: baseInk }
    }
  }
  return { ink: baseInk }
}

/** Colour behind the logo for a template and corner, used to choose the logo variant. */
export function logoBackground(o: VbgOptions, pos: LogoPos = o.logoPos): string {
  const base = o.tone === 'dark' ? NIGHT : PAPER
  const left = o.side === 'left'
  const onLeft = pos.endsWith('l')
  switch (o.template) {
    case 'gradient':
      return o.color1
    case 'block':
      return onLeft === left ? o.color1 : base
    case 'corporate':
      return pos.startsWith('b') ? o.color1 : base
    case 'watermark':
    case 'lowerthird':
      return o.gradient ? o.color1 : base
    case 'geometric':
      return base
    case 'mono':
      return o.tone === 'dark' ? '#111827' : '#ffffff'
  }
  return base
}

function chooseLogo(images: VbgImages, bg: string): HTMLImageElement | null | undefined {
  if (images.logoDark && images.logoDark.naturalWidth && isDarkBackground(bg)) return images.logoDark
  return images.logo && images.logo.naturalWidth ? images.logo : images.logoDark
}

function fitFont(ctx: CanvasRenderingContext2D, text: string, weight: number, size: number, family: string, maxW: number): number {
  let px = size
  ctx.font = `${weight} ${px}px ${family}`
  while (px > 12 && ctx.measureText(text).width > maxW) {
    px -= 2
    ctx.font = `${weight} ${px}px ${family}`
  }
  return px
}

export function renderVbg(canvas: HTMLCanvasElement, W: number, H: number, o: VbgOptions, c: VbgContent, images: VbgImages) {
  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  const s = H / 1080
  const left = o.side === 'left'
  const family = VBG_FONTS[o.font] ?? VBG_FONTS.inter
  const { ink, band } = background(ctx, o, W, H, s, images)
  const margin = 88 * s
  // Keep the centre ~40% of the frame clear for the speaker.
  const maxW = W * 0.28
  const x = left ? margin : W - margin
  ctx.textAlign = left ? 'left' : 'right'
  ctx.textBaseline = 'alphabetic'

  const lines: { text: string; weight: number; size: number; color: string; gap: number }[] = []
  if (o.showName && c.name) lines.push({ text: c.name, weight: 700, size: 60, color: ink, gap: 0 })
  if (o.showJob && c.job) lines.push({ text: c.job, weight: 500, size: 32, color: ink, gap: 14 })
  if (o.showCompany && c.company) {
    const coloured = contrast(o.accent, ink === '#ffffff' ? '#000000' : '#ffffff') >= 3 && o.template !== 'block' && o.template !== 'gradient' && o.template !== 'corporate'
    lines.push({ text: c.company, weight: 600, size: 28, color: coloured ? o.accent : ink, gap: 10 })
  }
  if (o.showContact) for (const l of c.contact.slice(0, 3)) lines.push({ text: l, weight: 400, size: 24, color: ink, gap: 8 })

  const qrSize = (o.template === 'qrcorner' ? 270 : 170) * s
  const showQr = o.qr && images.qr && images.qr.naturalWidth
  let total = 0
  for (const l of lines) total += (l.size + l.gap) * s + 8 * s
  let y: number
  if (band) {
    y = band.y + (band.h - total) / 2 + 52 * s
  } else {
    y = H - margin - total + 40 * s
  }
  const textX = band && o.template === 'lowerthird' ? (left ? margin * 0.6 : W - margin * 0.6) : x
  // QR beside the text block on the outer edge, so the text column moves inwards.
  const qrInline = showQr && o.template !== 'qrcorner'
  const tx = qrInline ? (left ? textX + qrSize + 36 * s : textX - qrSize - 36 * s) : textX
  for (const l of lines) {
    y += l.gap * s
    const px = fitFont(ctx, l.text, l.weight, l.size * s, family, maxW - (qrInline ? qrSize + 36 * s : 0))
    ctx.fillStyle = l.color
    ctx.fillText(l.text, tx, y + px * 0.8)
    y += px + 8 * s
  }

  if (showQr && images.qr) {
    const pad = 14 * s
    let qx: number
    let qy: number
    if (o.template === 'qrcorner') {
      qx = left ? margin : W - margin - qrSize
      qy = margin
    } else {
      qx = left ? textX : textX - qrSize
      qy = band ? band.y + (band.h - qrSize) / 2 : H - margin - qrSize
    }
    ctx.fillStyle = '#ffffff'
    roundRect(ctx, qx - pad, qy - pad, qrSize + pad * 2, qrSize + pad * 2, 18 * s)
    ctx.fill()
    ctx.drawImage(images.qr, qx, qy, qrSize, qrSize)
    if (o.template === 'qrcorner' && c.qrCaption) {
      ctx.fillStyle = ink
      ctx.font = `600 ${26 * s}px ${family}`
      ctx.textAlign = left ? 'left' : 'right'
      ctx.fillText(c.qrCaption, left ? qx - pad : qx + qrSize + pad, qy + qrSize + pad + 44 * s)
    }
  }

  const logo = chooseLogo(images, logoBackground(o))
  if (o.logoPos !== 'none' && logo && logo.naturalWidth) {
    // The logo is drawn as-is: no plate or fill behind it, transparency kept.
    const maxH = o.logoSize * s
    const r = Math.min(maxH / logo.naturalHeight, (maxH * 3) / logo.naturalWidth)
    const w = logo.naturalWidth * r
    const h = logo.naturalHeight * r
    const lx = o.logoPos.endsWith('l') ? margin : W - margin - w
    let ly = o.logoPos.startsWith('t') ? margin * 0.8 : H - margin * 0.8 - h
    if (o.template === 'qrcorner' && showQr && o.logoPos.startsWith('t') && (o.logoPos.endsWith('l') === left)) ly = margin + qrSize + 110 * s
    ctx.drawImage(logo, lx, ly, w, h)
  }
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
