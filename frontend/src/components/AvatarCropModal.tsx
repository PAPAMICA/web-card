import { useCallback, useEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react'
import { useTranslation } from 'react-i18next'
import { Button, Field, Modal } from './ui'
import { useCssVars } from '../lib/hooks'
import {
  AVATAR_OUTPUT_PX,
  clampPan,
  croppedFileName,
  effectiveScale,
  initialCropView,
  renderAvatarBlob,
  type AvatarCropView,
  type LoadedImage,
} from '../lib/avatarCrop'

type Props = {
  open: boolean
  source: LoadedImage | null
  onClose: () => void
  onConfirm: (file: File) => void
  busy?: boolean
}

export function AvatarCropModal({ open, source, onClose, onConfirm, busy }: Props) {
  const { t } = useTranslation()
  const [view, setView] = useState<AvatarCropView | null>(null)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const drag = useRef<{ x: number; y: number; panX: number; panY: number } | null>(null)
  const previewTimer = useRef<number | undefined>(undefined)

  useEffect(() => {
    if (!open || !source) {
      setView(null)
      setPreviewUrl(null)
      return
    }
    setView(initialCropView(source.width, source.height))
    return () => {
      if (previewTimer.current) window.clearTimeout(previewTimer.current)
    }
  }, [open, source])

  const S = view ? effectiveScale(view) : 1
  const dispW = source && view ? source.width * S : 0
  const dispH = source && view ? source.height * S : 0

  const stageRef = useCssVars<HTMLDivElement>(
    view
      ? {
          '--crop-size': `${view.cropSize}px`,
          '--crop-iw': `${dispW}px`,
          '--crop-ih': `${dispH}px`,
          '--crop-px': `${view.panX}px`,
          '--crop-py': `${view.panY}px`,
        }
      : {},
  )

  const updatePreview = useCallback(
    async (v: AvatarCropView, src: LoadedImage) => {
      if (previewTimer.current) window.clearTimeout(previewTimer.current)
      previewTimer.current = window.setTimeout(async () => {
        try {
          const blob = await renderAvatarBlob(src.url, v, src.hasAlpha, 256)
          const url = URL.createObjectURL(blob)
          setPreviewUrl((prev) => {
            if (prev) URL.revokeObjectURL(prev)
            return url
          })
        } catch {
          /* ignore preview errors */
        }
      }, 120)
    },
    [],
  )

  useEffect(() => {
    if (view && source) updatePreview(view, source)
  }, [view, source, updatePreview])

  useEffect(() => {
    return () => {
      if (previewUrl) URL.revokeObjectURL(previewUrl)
    }
  }, [previewUrl])

  function patch(partial: Partial<AvatarCropView>) {
    setView((cur) => {
      if (!cur) return cur
      const next = { ...cur, ...partial }
      const pan = clampPan(next, next.panX, next.panY)
      return { ...next, ...pan }
    })
  }

  function nudgeZoom(delta: number) {
    setView((cur) => {
      if (!cur) return cur
      const zoom = Math.min(3, Math.max(1, cur.zoom + delta))
      const next = { ...cur, zoom }
      const pan = clampPan(next, next.panX, next.panY)
      return { ...next, ...pan }
    })
  }

  const onKeyDown = useCallback(
    (e: KeyboardEvent) => {
      if (!view) return
      const step = e.shiftKey ? 24 : 8
      if (e.key === 'ArrowLeft') {
        e.preventDefault()
        const pan = clampPan(view, view.panX + step, view.panY)
        patch(pan)
      } else if (e.key === 'ArrowRight') {
        e.preventDefault()
        const pan = clampPan(view, view.panX - step, view.panY)
        patch(pan)
      } else if (e.key === 'ArrowUp') {
        e.preventDefault()
        const pan = clampPan(view, view.panX, view.panY + step)
        patch(pan)
      } else if (e.key === 'ArrowDown') {
        e.preventDefault()
        const pan = clampPan(view, view.panX, view.panY - step)
        patch(pan)
      } else if (e.key === '+' || e.key === '=') {
        e.preventDefault()
        nudgeZoom(0.1)
      } else if (e.key === '-') {
        e.preventDefault()
        nudgeZoom(-0.1)
      }
    },
    [view],
  )

  async function confirm() {
    if (!source || !view) return
    const blob = await renderAvatarBlob(source.url, view, source.hasAlpha, AVATAR_OUTPUT_PX)
    const file = new File([blob], croppedFileName(source.hasAlpha), { type: blob.type })
    onConfirm(file)
  }

  const zoomPct = useMemo(() => (view ? Math.round(view.zoom * 100) : 100), [view])

  return (
    <Modal
      open={open}
      onClose={onClose}
      wide
      title={t('editor.avatarCrop.title')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose} disabled={busy}>
            {t('common.cancel')}
          </Button>
          <Button onClick={confirm} loading={busy} disabled={!source || !view}>
            {t('editor.avatarCrop.confirm')}
          </Button>
        </>
      }
    >
      <p className="text-sm text-muted">{t('editor.avatarCrop.hint')}</p>
      {source && view && (
        <div className="avatar-crop-layout" onKeyDown={onKeyDown}>
          <div className="avatar-crop-main">
            <div
              ref={stageRef}
              className="avatar-crop-stage"
              role="application"
              aria-label={t('editor.avatarCrop.stageLabel')}
              tabIndex={0}
              onPointerDown={(e) => {
                if (e.button !== 0) return
                e.currentTarget.setPointerCapture(e.pointerId)
                drag.current = { x: e.clientX, y: e.clientY, panX: view.panX, panY: view.panY }
              }}
              onPointerMove={(e) => {
                if (!drag.current) return
                const dx = e.clientX - drag.current.x
                const dy = e.clientY - drag.current.y
                const pan = clampPan(view, drag.current.panX + dx, drag.current.panY + dy)
                patch(pan)
              }}
              onPointerUp={() => {
                drag.current = null
              }}
              onPointerCancel={() => {
                drag.current = null
              }}
            >
              <img className="avatar-crop-img" src={source.url} alt="" draggable={false} />
              <div className="avatar-crop-mask" aria-hidden />
            </div>
            <Field label={t('editor.avatarCrop.zoom', { value: zoomPct })}>
              <input
                type="range"
                min={100}
                max={300}
                step={5}
                value={zoomPct}
                onChange={(e) => {
                  const zoom = Number(e.target.value) / 100
                  const next = { ...view, zoom }
                  const pan = clampPan(next, next.panX, next.panY)
                  setView({ ...next, ...pan })
                }}
                className="w-full accent-brand-600"
                aria-valuemin={100}
                aria-valuemax={300}
                aria-valuenow={zoomPct}
              />
            </Field>
            <p className="text-xs text-muted">{t('editor.avatarCrop.keyboard')}</p>
          </div>
          <div className="avatar-crop-side">
            <p className="text-sm font-medium">{t('editor.avatarCrop.preview')}</p>
            <div className="avatar-crop-preview" aria-hidden={!previewUrl}>
              {previewUrl ? <img src={previewUrl} alt="" /> : <span className="avatar-crop-preview-empty" />}
            </div>
          </div>
        </div>
      )}
    </Modal>
  )
}