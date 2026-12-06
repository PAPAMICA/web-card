/** Avatar crop helpers (canvas); CSP-safe — no inline styles in consumers. */

export const AVATAR_OUTPUT_PX = 1024
export const CROP_VIEW_PX = 280
const SQUARE_TOLERANCE_PX = 2

export type LoadedImage = {
  url: string
  width: number
  height: number
  hasAlpha: boolean
}

export function isSquareImage(width: number, height: number): boolean {
  return Math.abs(width - height) <= SQUARE_TOLERANCE_PX
}

export async function loadImageFromFile(file: File): Promise<LoadedImage> {
  const url = URL.createObjectURL(file)
  try {
    const bitmap = await createImageBitmap(file)
    const width = bitmap.width
    const height = bitmap.height
    bitmap.close()
    const hasAlpha = file.type === 'image/png' || file.type === 'image/webp'
    return { url, width, height, hasAlpha }
  } catch {
    URL.revokeObjectURL(url)
    throw new Error('decode_failed')
  }
}

export type AvatarCropView = {
  naturalWidth: number
  naturalHeight: number
  /** Display pixels per natural image pixel (covers crop square at zoom 1). */
  baseScale: number
  zoom: number
  panX: number
  panY: number
  cropSize: number
}

export function initialCropView(naturalWidth: number, naturalHeight: number, cropSize = CROP_VIEW_PX): AvatarCropView {
  const baseScale = Math.max(cropSize / naturalWidth, cropSize / naturalHeight)
  return {
    naturalWidth,
    naturalHeight,
    baseScale,
    zoom: 1,
    panX: 0,
    panY: 0,
    cropSize,
  }
}

export function effectiveScale(v: AvatarCropView): number {
  return v.baseScale * v.zoom
}

export function clampPan(v: AvatarCropView, panX: number, panY: number): { panX: number; panY: number } {
  const S = effectiveScale(v)
  const sw = v.naturalWidth * S
  const sh = v.naturalHeight * S
  const C = v.cropSize
  const minX = C / 2 - sw / 2
  const maxX = sw / 2 - C / 2
  const minY = C / 2 - sh / 2
  const maxY = sh / 2 - C / 2
  const cx = sw <= C ? 0 : clamp(panX, minX, maxX)
  const cy = sh <= C ? 0 : clamp(panY, minY, maxY)
  return { panX: cx, panY: cy }
}

function clamp(n: number, lo: number, hi: number): number {
  return Math.min(hi, Math.max(lo, n))
}

/** Source square in natural image coordinates. */
export function cropRectInImage(v: AvatarCropView): { x: number; y: number; size: number } {
  const S = effectiveScale(v)
  const C = v.cropSize
  const nw = v.naturalWidth
  const nh = v.naturalHeight
  const imgLeft = C / 2 + v.panX - (nw * S) / 2
  const imgTop = C / 2 + v.panY - (nh * S) / 2
  let x = (-imgLeft) / S
  let y = (-imgTop) / S
  let size = C / S
  if (x < 0) {
    size += x
    x = 0
  }
  if (y < 0) {
    size += y
    y = 0
  }
  if (x + size > nw) size = nw - x
  if (y + size > nh) size = nh - y
  size = Math.max(1, size)
  return { x, y, size }
}

export async function renderAvatarBlob(
  imageUrl: string,
  v: AvatarCropView,
  hasAlpha: boolean,
  outputPx = AVATAR_OUTPUT_PX,
): Promise<Blob> {
  const img = await loadHtmlImage(imageUrl)
  const { x, y, size } = cropRectInImage(v)
  const canvas = document.createElement('canvas')
  canvas.width = outputPx
  canvas.height = outputPx
  const ctx = canvas.getContext('2d')
  if (!ctx) throw new Error('canvas_unsupported')
  if (hasAlpha) {
    ctx.clearRect(0, 0, outputPx, outputPx)
  } else {
    ctx.fillStyle = '#ffffff'
    ctx.fillRect(0, 0, outputPx, outputPx)
  }
  ctx.imageSmoothingEnabled = true
  ctx.imageSmoothingQuality = 'high'
  ctx.drawImage(img, x, y, size, size, 0, 0, outputPx, outputPx)
  const type = hasAlpha ? 'image/png' : 'image/jpeg'
  const quality = hasAlpha ? undefined : 0.92
  return new Promise((resolve, reject) => {
    canvas.toBlob((b) => (b ? resolve(b) : reject(new Error('encode_failed'))), type, quality)
  })
}

export function croppedFileName(hasAlpha: boolean): string {
  return hasAlpha ? 'avatar.png' : 'avatar.jpg'
}

function loadHtmlImage(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image()
    img.onload = () => resolve(img)
    img.onerror = () => reject(new Error('load_failed'))
    img.src = url
  })
}