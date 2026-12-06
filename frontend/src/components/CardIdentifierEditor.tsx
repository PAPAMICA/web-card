import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Field } from './ui'
import { api } from '../lib/api'
import { slugValid } from './SlugLinkEditor'

const SEG_RE = /^[a-z0-9](?:[a-z0-9-]{1,46})[a-z0-9]$/

export function pathIdValid(v: string) {
  return SEG_RE.test(v)
}

export function CardIdentifierEditor({
  cardId,
  publicPathId,
  slug,
  onPublicPathIdChange,
  onSlugChange,
}: {
  cardId: string
  publicPathId: string
  slug: string
  onPublicPathIdChange: (v: string) => void
  onSlugChange: (v: string) => void
}) {
  const { t } = useTranslation()
  const [pathAvail, setPathAvail] = useState<'idle' | 'checking' | 'ok' | 'taken' | 'invalid'>('idle')
  const [slugAvail, setSlugAvail] = useState<'idle' | 'checking' | 'ok' | 'taken' | 'invalid'>('idle')

  const pathNorm = publicPathId.trim().toLowerCase()

  useEffect(() => {
    if (pathNorm === '') {
      setPathAvail('invalid')
      return
    }
    if (!pathIdValid(pathNorm)) {
      setPathAvail('invalid')
      return
    }
    let cancelled = false
    setPathAvail('checking')
    const timer = window.setTimeout(() => {
      void api
        .get<{ available: boolean; reason?: string }>(
          `/cards/identifiers/check?kind=public_id&value=${encodeURIComponent(pathNorm)}&exclude_card_id=${encodeURIComponent(cardId)}`,
        )
        .then((r) => {
          if (cancelled) return
          if (r.available) setPathAvail('ok')
          else setPathAvail(r.reason === 'taken' ? 'taken' : 'invalid')
        })
        .catch(() => {
          if (!cancelled) setPathAvail('idle')
        })
    }, 350)
    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [pathNorm, cardId])

  useEffect(() => {
    if (slug === '') {
      setSlugAvail('idle')
      return
    }
    if (!slugValid(slug)) {
      setSlugAvail('invalid')
      return
    }
    let cancelled = false
    setSlugAvail('checking')
    const timer = window.setTimeout(() => {
      void api
        .get<{ available: boolean; reason?: string }>(
          `/cards/identifiers/check?kind=slug&value=${encodeURIComponent(slug)}&exclude_card_id=${encodeURIComponent(cardId)}`,
        )
        .then((r) => {
          if (cancelled) return
          if (r.available) setSlugAvail('ok')
          else setSlugAvail(r.reason === 'taken' ? 'taken' : 'invalid')
        })
        .catch(() => {
          if (!cancelled) setSlugAvail('idle')
        })
    }, 350)
    return () => {
      cancelled = true
      window.clearTimeout(timer)
    }
  }, [slug, cardId])

  function availHint(state: typeof pathAvail, kind: 'path' | 'slug') {
    if (state === 'checking') return t('settings.identifierChecking')
    if (state === 'ok') return t('settings.identifierAvailable')
    if (state === 'taken') return t('settings.identifierTaken')
    if (state === 'invalid' && kind === 'path') return t('settings.publicPathInvalid')
    if (state === 'invalid' && slug !== '') return t('settings.slugInvalid')
    return undefined
  }

  return (
    <div className="grid gap-4">
      <Field
        label={t('settings.publicPath')}
        hint={t('settings.publicPathHint')}
        error={availHint(pathAvail, 'path')}
      >
        <input
          className="input"
          value={publicPathId}
          maxLength={48}
          onChange={(e) => onPublicPathIdChange(e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '-'))}
        />
      </Field>
      <Field label={t('settings.slug')} error={slug === '' ? undefined : availHint(slugAvail, 'slug')} hint={t('settings.slugHint')}>
        <input
          className="input"
          value={slug}
          maxLength={48}
          placeholder="prenom-nom"
          onChange={(e) => onSlugChange(e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '-'))}
        />
      </Field>
    </div>
  )
}