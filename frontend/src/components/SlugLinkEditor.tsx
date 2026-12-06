import { useTranslation } from 'react-i18next'
import { CopyField, Field } from './ui'

const SLUG_RE = /^[a-z0-9](?:[a-z0-9-]{1,46})[a-z0-9]$/

export function slugValid(slug: string) {
  return slug === '' || SLUG_RE.test(slug)
}

export function SlugLinkEditor({
  base,
  publicId,
  slug,
  onSlugChange,
}: {
  base: string
  publicId: string
  slug: string
  onSlugChange: (slug: string) => void
}) {
  const { t } = useTranslation()
  const trimmedBase = base.replace(/\/$/, '')
  const host = trimmedBase.replace(/^https?:\/\//, '')
  const prefix = `${host}/card/`
  const valid = slugValid(slug)
  const customUrl = slug ? `${trimmedBase}/card/${slug}` : ''
  const permanentUrl = `${trimmedBase}/${publicId}/`

  return (
    <div className="grid gap-4">
      <Field label={t('settings.slug')} error={valid ? undefined : t('settings.slugInvalid')} hint={t('settings.slugHint')}>
        <div className="slug-field">
          <span className="slug-prefix" aria-hidden="true">
            {prefix}
          </span>
          <input
            className="input slug-input"
            value={slug}
            maxLength={48}
            placeholder="prenom-nom"
            aria-label={t('settings.slug')}
            onChange={(e) => onSlugChange(e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '-'))}
          />
        </div>
        <p className="mt-2 text-xs text-muted sm:hidden">
          {t('settings.slugPathPreview', { path: prefix })}
        </p>
      </Field>
      {customUrl ? <CopyField label={t('settings.customUrl')} value={customUrl} breakAll /> : <p className="text-sm text-muted">{t('settings.customUrlEmpty')}</p>}
      <div className="grid gap-2">
        <p className="text-sm text-muted">{t('settings.permanent')}</p>
        <CopyField value={permanentUrl} breakAll />
      </div>
    </div>
  )
}