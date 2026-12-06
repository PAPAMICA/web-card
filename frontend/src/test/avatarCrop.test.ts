import { describe, expect, it } from 'vitest'
import { clampPan, cropRectInImage, initialCropView, isSquareImage } from '../lib/avatarCrop'

describe('avatarCrop', () => {
  it('detects nearly square images', () => {
    expect(isSquareImage(400, 400)).toBe(true)
    expect(isSquareImage(400, 398)).toBe(true)
    expect(isSquareImage(400, 395)).toBe(false)
  })

  it('returns a centered square crop for landscape cover', () => {
    const v = initialCropView(800, 400, 200)
    const r = cropRectInImage({ ...v, zoom: 1, panX: 0, panY: 0 })
    expect(Math.round(r.size)).toBe(400)
    expect(Math.round(r.x)).toBe(200)
    expect(Math.abs(r.y)).toBeLessThan(1)
  })

  it('clamps pan so the image still covers the frame', () => {
    const v = initialCropView(600, 900, 200)
    const wide = { ...v, zoom: 2, panX: 999, panY: 999 }
    const pan = clampPan(wide, wide.panX, wide.panY)
    expect(pan.panX).toBeLessThan(999)
    expect(pan.panY).toBeLessThan(999)
    const r = cropRectInImage({ ...wide, ...pan })
    expect(r.x).toBeGreaterThanOrEqual(0)
    expect(r.y).toBeGreaterThanOrEqual(0)
    expect(r.x + r.size).toBeLessThanOrEqual(v.naturalWidth + 1)
    expect(r.y + r.size).toBeLessThanOrEqual(v.naturalHeight + 1)
  })
})