import { useCallback, useEffect, useMemo, useState, type Dispatch, type ReactNode, type SetStateAction } from 'react'
import { useTranslation } from 'react-i18next'
import { IconBriefcase, IconImage, IconLink, IconLock, IconPalette, IconPhone, IconSettings, IconTrash, IconUpload, IconUser } from '../../components/icons'
import { Alert, Button, ColorField, Field, FileButton, Input, Panel, Segmented, Select, Textarea, Toggle, cx, useConfirm, useErrorMessage, useToast } from '../../components/ui'
import { CardView, previewOf } from '../../card/CardView'
import { api } from '../../lib/api'
import { FONTS, PRESET_COLORS, THEMES } from '../../lib/card'
import { useSite } from '../../lib/site'
import { useCssVars } from '../../lib/hooks'
import type { Card, CardData, PaletteSuggestion } from '../../lib/types'
import type { Draft } from '../CardWorkspace'
import { AvatarCropModal } from '../../components/AvatarCropModal'
import { isSquareImage, loadImageFromFile } from '../../lib/avatarCrop'
import { AddressesEditor, EmailsEditor, LinksEditor, PhonesEditor, SocialsEditor } from './ListEditors'
import { ContrastBadge, PalettePanel } from './PalettePanel'
import { DesignLinkPanel } from '../designs/DesignLinkPanel'

type Section = 'identity' | 'contact' | 'links' | 'media' | 'design' | 'options'

export function EditorTab({ card, draft, setDraft, onCardChange }: { card: Card; draft: Draft; setDraft: Dispatch<SetStateAction<Draft | null>>; onCardChange: (c: Card) => void }) {
  const { t } = useTranslation()
  const site = useSite()
  const [section, setSection] = useState<Section>('identity')
  const [device, setDevice] = useState<'mobile' | 'desktop'>('mobile')

  const toast = useToast()
  const set = <K extends keyof Draft>(k: K, v: Draft[K]) => setDraft((d) => (d ? { ...d, [k]: v } : d))
  const setData = (patch: Partial<CardData>) => setDraft((d) => (d ? { ...d, data: { ...d.data, ...patch } } : d))

  const [palette, setPalette] = useState<PaletteSuggestion>()
  const [paletteLoading, setPaletteLoading] = useState(false)
  const colorsLocked = Boolean(card.brand?.lock_colors)
  const applyPalette = useCallback(
    (p: PaletteSuggestion) => setDraft((d) => (d ? { ...d, color1: p.primary, color2: p.secondary, accent_color: p.accent } : d)),
    [setDraft],
  )
  const detect = useCallback(async () => {
    setPaletteLoading(true)
    try {
      const p = await api.get<PaletteSuggestion>(`/cards/${card.id}/palette`)
      setPalette(p)
      return p
    } catch {
      return undefined
    } finally {
      setPaletteLoading(false)
    }
  }, [card.id])
  const logo = card.assets.logo
  useEffect(() => {
    if (logo) void detect()
  }, [logo, detect])
  // A newly uploaded logo proposes its palette by default; the user can still change every colour.
  const onLogoUploaded = async () => {
    const p = await detect()
    if (p?.primary && !colorsLocked) {
      applyPalette(p)
      toast(t('palette.autoApplied'))
    }
  }

  const preview = useMemo(
    () => previewOf({ ...card, ...draft, slug: draft.slug || undefined, video_url: draft.video_url || undefined }, t('editor.consentPreview'), site?.wallet ?? { apple: false, google: false }),
    [card, draft, site, t],
  )

  const sections: { id: Section; label: string; icon: ReactNode }[] = [
    { id: 'identity', label: t('editor.sections.identity'), icon: <IconUser size={16} /> },
    { id: 'contact', label: t('editor.sections.contact'), icon: <IconPhone size={16} /> },
    { id: 'links', label: t('editor.sections.links'), icon: <IconLink size={16} /> },
    { id: 'media', label: t('editor.sections.media'), icon: <IconImage size={16} /> },
    { id: 'design', label: t('editor.sections.design'), icon: <IconPalette size={16} /> },
    { id: 'options', label: t('editor.sections.options'), icon: <IconSettings size={16} /> },
  ]

  return (
    <div className="grid gap-6 xl:grid-cols-[minmax(0,1fr)_400px]">
      <div className="min-w-0">
        <div className="mb-4 flex flex-wrap gap-1.5">
          {sections.map((s) => (
            <button key={s.id} type="button" className={cx('chip', section === s.id && 'chip-active')} onClick={() => setSection(s.id)}>
              {s.icon}
              {s.label}
            </button>
          ))}
        </div>
        {card.source === 'legacy_import' && section === 'contact' && card.vcard_pristine && <Alert tone="info">{t('editor.pristineHint')}</Alert>}
        {section === 'identity' && <IdentitySection draft={draft} setData={setData} set={set} card={card} />}
        {section === 'contact' && (
          <div className="grid gap-4">
            <Panel title={t('editor.phones')}>
              <PhonesEditor value={draft.data.phones ?? []} onChange={(v) => setData({ phones: v })} />
            </Panel>
            <Panel title={t('editor.emails')}>
              <EmailsEditor value={draft.data.emails ?? []} onChange={(v) => setData({ emails: v })} />
            </Panel>
            <Panel title={t('editor.addresses')}>
              <AddressesEditor value={draft.data.addresses ?? []} onChange={(v) => setData({ addresses: v })} />
            </Panel>
            <Panel title={t('editor.website')}>
              <Input aria-label={t('editor.website')} placeholder="https://…" value={(draft.data.website as string) ?? ''} maxLength={200} onChange={(e) => setData({ website: e.target.value })} />
            </Panel>
          </div>
        )}
        {section === 'links' && (
          <div className="grid gap-4">
            <Panel title={t('editor.socials')} description={t('editor.socialsHint')}>
              <SocialsEditor value={draft.data.code?.channels ?? []} onChange={(v) => setData({ code: { ...(draft.data.code ?? {}), channels: v } })} />
            </Panel>
            <Panel title={t('editor.links')} description={t('editor.linksHint')}>
              <LinksEditor value={draft.data.links ?? []} onChange={(v) => setData({ links: v })} />
            </Panel>
            <Panel title={t('editor.video')}>
              <Input label={t('editor.videoUrl')} hint={t('editor.videoHint')} placeholder="https://www.youtube.com/watch?v=…" value={draft.video_url} onChange={(e) => set('video_url', e.target.value)} />
            </Panel>
          </div>
        )}
        {section === 'media' && <MediaSection card={card} draft={draft} setData={setData} onCardChange={onCardChange} onLogoUploaded={onLogoUploaded} />}
        {section === 'design' && (
          <div className="grid gap-4">
            <DesignLinkPanel card={card} draft={draft} onCardChange={onCardChange} />
            <PalettePanel
              palette={palette}
              loading={paletteLoading}
              disabled={colorsLocked}
              current={{ color1: draft.color1, color2: draft.color2, accent: draft.accent_color }}
              onApply={applyPalette}
              onDetect={() => void detect()}
            />
            <DesignSection card={card} draft={draft} set={set} />
          </div>
        )}
        {section === 'options' && <OptionsSection draft={draft} setData={setData} />}
      </div>
      <div className="xl:sticky xl:top-6 xl:self-start">
        <div className="mb-3 flex items-center justify-between">
          <h2 className="text-sm font-semibold text-muted">{t('editor.preview')}</h2>
          <Segmented
            value={device}
            onChange={setDevice}
            items={[
              { id: 'mobile', label: t('editor.mobile') },
              { id: 'desktop', label: t('editor.desktop') },
            ]}
          />
        </div>
        <div className={cx('preview-frame', device === 'desktop' && 'preview-desktop')}>
          <CardView card={preview} mode="preview" />
        </div>
      </div>
    </div>
  )
}

function Locked({ on }: { on?: boolean }) {
  const { t } = useTranslation()
  if (!on) return null
  return (
    <span className="inline-flex items-center gap-1 text-xs font-normal text-muted" title={t('editor.lockedByBrand')}>
      <IconLock size={12} />
      {t('editor.locked')}
    </span>
  )
}

function IdentitySection({ draft, setData, set, card }: { draft: Draft; setData: (p: Partial<CardData>) => void; set: <K extends keyof Draft>(k: K, v: Draft[K]) => void; card: Card }) {
  const { t } = useTranslation()
  const d = draft.data
  const v = (k: string) => (typeof d[k] === 'string' ? (d[k] as string) : '')
  const text = (k: string, max = 200) => ({ value: v(k), maxLength: max, onChange: (e: { target: { value: string } }) => setData({ [k]: e.target.value }) })
  const lockCompany = Boolean(card.brand?.lock_company) && card.source !== 'legacy_import'
  return (
    <div className="grid gap-4">
      <Panel title={t('editor.sections.identity')}>
        <div className="grid gap-4 sm:grid-cols-6">
          <Input className="sm:col-span-1" label={t('editor.fields.prefix')} placeholder="Dr" {...text('prefix')} />
          <Input className="sm:col-span-2" label={t('editor.fields.firstname')} {...text('firstname')} />
          <Input className="sm:col-span-2" label={t('editor.fields.lastname')} {...text('lastname')} />
          <Input className="sm:col-span-1" label={t('editor.fields.suffix')} {...text('suffix')} />
          <Input className="sm:col-span-2" label={t('editor.fields.pronouns')} placeholder={t('editor.pronounsPlaceholder')} {...text('pronouns')} />
          <Input className="sm:col-span-4" label={t('editor.fields.headline')} hint={t('editor.headlineHint')} {...text('headline')} />
        </div>
      </Panel>
      <Panel title={t('editor.work')} actions={<IconBriefcase size={18} className="text-muted" />}>
        <div className="grid gap-4 sm:grid-cols-2">
          <Input label={t('editor.fields.job')} {...text('job')} />
          <Input
            label={
              <span className="flex items-center gap-2">
                {t('editor.fields.company')}
                <Locked on={lockCompany} />
              </span>
            }
            disabled={lockCompany}
            {...text('company')}
          />
          <Input label={t('editor.fields.department')} {...text('department')} />
          <Input label={t('cards.label')} hint={t('cards.labelHint')} value={draft.label} maxLength={80} onChange={(e) => set('label', e.target.value)} />
        </div>
      </Panel>
      <Panel title={t('editor.about')}>
        <div className="grid gap-4">
          <Textarea label={t('editor.fields.bio')} hint={t('editor.bioHint')} rows={4} maxLength={4000} value={v('bio')} onChange={(e) => setData({ bio: e.target.value })} />
          <Textarea label={t('editor.fields.note')} hint={t('editor.noteHint')} rows={3} maxLength={4000} value={v('note')} onChange={(e) => setData({ note: e.target.value })} />
        </div>
      </Panel>
      <Panel title={t('editor.profile')} description={t('editor.profileHint')}>
        <Segmented
          value={draft.profile}
          onChange={(p) => set('profile', p)}
          items={[
            { id: 'professional', label: t('editor.profiles.professional') },
            { id: 'personal', label: t('editor.profiles.personal') },
          ]}
        />
      </Panel>
    </div>
  )
}

const IMAGE_KINDS = ['avatar', 'logo', 'logo_dark', 'banner', 'welcome'] as const

function ImageSlot({ card, kind, onCardChange, onUploaded }: { card: Card; kind: (typeof IMAGE_KINDS)[number]; onCardChange: (c: Card) => void; onUploaded?: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const site = useSite()
  const [busy, setBusy] = useState(false)
  const [cropSource, setCropSource] = useState<Awaited<ReturnType<typeof loadImageFromFile>> | null>(null)
  const url = card.assets[kind]
  const logoLocked = (kind === 'logo' || kind === 'logo_dark') && Boolean(card.brand?.lock_logo && card.brand.logo_url)
  const hasOwnLogo = Boolean(card.has_own_logo)
  const showingOrgBrand =
    kind === 'logo' && !hasOwnLogo && !logoLocked && card.logo_mode !== 'none' && Boolean(card.brand?.logo_url && url)
  const showingNoLogo = kind === 'logo' && !hasOwnLogo && !logoLocked && card.logo_mode === 'none'
  const orgLogoChoice = kind === 'logo' && !logoLocked && !hasOwnLogo

  async function setLogoMode(mode: 'org' | 'none') {
    setBusy(true)
    try {
      onCardChange(await api.put<Card>(`/cards/${card.id}`, { logo_mode: mode }))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  async function sendFile(f: File) {
    if (site && f.size > site.max_upload_bytes) {
      toast(t('errors.too_large'), 'danger')
      return
    }
    setBusy(true)
    try {
      onCardChange(await api.upload<Card>(`/cards/${card.id}/images/${kind}`, f))
      toast(t('editor.imageSaved'))
      onUploaded?.()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  async function upload(f: File) {
    if (kind === 'avatar') {
      let loaded: Awaited<ReturnType<typeof loadImageFromFile>>
      try {
        loaded = await loadImageFromFile(f)
      } catch {
        toast(t('editor.avatarCrop.decodeError'), 'danger')
        return
      }
      if (isSquareImage(loaded.width, loaded.height)) {
        await sendFile(f)
        URL.revokeObjectURL(loaded.url)
        return
      }
      setCropSource(loaded)
      return
    }
    await sendFile(f)
  }

  function closeCrop() {
    if (cropSource) URL.revokeObjectURL(cropSource.url)
    setCropSource(null)
  }

  async function confirmCrop(file: File) {
    closeCrop()
    await sendFile(file)
  }
  async function remove() {
    const label = t('editor.images.' + kind)
    if (
      !(await confirm({
        title: t('editor.removeImage'),
        message: t('editor.removeImageText', { label }),
        danger: true,
        confirm: t('common.remove'),
      }))
    )
      return
    setBusy(true)
    try {
      onCardChange(await api.del<Card>(`/cards/${card.id}/images/${kind}`))
      toast(t('editor.imageRemoved'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  return (
    <>
    {kind === 'avatar' && (
      <AvatarCropModal open={cropSource !== null} source={cropSource} onClose={closeCrop} onConfirm={confirmCrop} busy={busy} />
    )}
    <div className="flex items-center gap-4 rounded-xl border border-line p-3">
      <div className={cx('img-thumb', kind === 'banner' || kind === 'welcome' ? 'img-thumb-wide' : kind === 'avatar' ? 'img-thumb-round' : kind === 'logo_dark' ? 'img-thumb-logo img-thumb-dark' : 'img-thumb-logo')}>{url ? <img src={url} alt="" /> : <IconImage size={20} className="text-muted" />}</div>
      <div className="min-w-0 flex-1">
        <p className="flex items-center gap-2 text-sm font-medium">
          {showingOrgBrand
            ? t('editor.images.orgLogoLabel')
            : showingNoLogo
              ? t('editor.images.noLogoLabel')
              : t('editor.images.' + kind)}
          <Locked on={logoLocked} />
        </p>
        <p className="text-xs text-muted">
          {showingOrgBrand
            ? t('editor.images.orgLogoHint')
            : showingNoLogo
              ? t('editor.images.noLogoHint')
              : t('editor.images.' + kind + 'Hint')}
        </p>
      </div>
      {!logoLocked && (
        <div className="flex shrink-0 flex-wrap justify-end gap-1">
          {orgLogoChoice && showingOrgBrand && (
            <Button variant="ghost" size="sm" onClick={() => void setLogoMode('none')} disabled={busy}>
              {t('editor.images.useNoLogo')}
            </Button>
          )}
          {orgLogoChoice && showingNoLogo && card.brand?.logo_url && (
            <Button variant="ghost" size="sm" onClick={() => void setLogoMode('org')} disabled={busy}>
              {t('editor.images.useOrgLogo')}
            </Button>
          )}
          <FileButton accept="image/png,image/jpeg,image/webp,image/gif" onFile={upload} loading={busy}>
            <IconUpload size={16} />
            <span className="hidden sm:inline">
              {showingOrgBrand ? t('editor.images.uploadOwnLogo') : url ? t('editor.replace') : t('editor.upload')}
            </span>
          </FileButton>
          {url && (kind !== 'logo' || hasOwnLogo) && (
            <Button variant="ghost" size="sm" onClick={remove} disabled={busy} aria-label={t('common.remove')}>
              <IconTrash size={16} />
            </Button>
          )}
        </div>
      )}
    </div>
    </>
  )
}

function MediaSection({
  card,
  draft,
  setData,
  onCardChange,
  onLogoUploaded,
}: {
  card: Card
  draft: Draft
  setData: (p: Partial<CardData>) => void
  onCardChange: (c: Card) => void
  onLogoUploaded: () => void
}) {
  const { t } = useTranslation()
  const legacy = draft.theme === 'legacy'
  const av = draft.data.avatar_extra ?? {}
  const wl = draft.data.welcome_extra ?? {}
  const sp = draft.data.showPreview
  return (
    <div className="grid gap-4">
      <Panel title={t('editor.images.title')} description={t('editor.images.hint')}>
        <div className="grid gap-3">
          {IMAGE_KINDS.filter((k) => {
            if (k === 'welcome' && !(legacy || card.assets.welcome)) return false
            if (k === 'logo_dark' && !card.has_own_logo) return false
            return true
          }).map((k) => (
            <ImageSlot key={k} card={card} kind={k} onCardChange={onCardChange} onUploaded={k === 'logo' ? onLogoUploaded : undefined} />
          ))}
        </div>
      </Panel>
      {legacy && (
        <Panel title={t('editor.classic.title')} description={t('editor.classic.hint')}>
          <div className="grid gap-4 sm:grid-cols-2">
            <ColorField label={t('editor.classic.avatarBg')} value={av.background ?? '#ffffff'} onChange={(v) => setData({ avatar_extra: { ...av, background: v } })} />
            <Field label={t('editor.classic.avatarZoom', { value: av.zoom ?? 100 })}>
              <input type="range" min={10} max={200} value={av.zoom ?? 100} onChange={(e) => setData({ avatar_extra: { ...av, zoom: Number(e.target.value) } })} className="w-full accent-brand-600" />
            </Field>
            <ColorField label={t('editor.classic.welcomeBg')} value={wl.background ?? '#ffffff'} onChange={(v) => setData({ welcome_extra: { ...wl, background: v } })} />
            <Field label={t('editor.classic.welcomeZoom', { value: wl.zoom ?? 100 })}>
              <input type="range" min={10} max={200} value={wl.zoom ?? 100} onChange={(e) => setData({ welcome_extra: { ...wl, zoom: Number(e.target.value) } })} className="w-full accent-brand-600" />
            </Field>
            <Select
              label={t('editor.classic.welcome')}
              value={sp === undefined ? '2' : String(sp)}
              onChange={(e) => setData({ showPreview: e.target.value === 'infinite' ? 'infinite' : Number(e.target.value) })}
              options={[
                { value: '0', label: t('editor.classic.welcomeOff') },
                ...[1, 2, 3, 5].map((n) => ({ value: String(n), label: t('editor.classic.seconds', { count: n }) })),
                { value: 'infinite', label: t('editor.classic.welcomeTap') },
              ]}
            />
          </div>
        </Panel>
      )}
    </div>
  )
}

function ThemeChoice({ id, active, onClick, c1, c2, disabled }: { id: string; active: boolean; onClick: () => void; c1: string; c2: string; disabled?: boolean }) {
  const { t } = useTranslation()
  const ref = useCssVars<HTMLButtonElement>({ '--c1': c1, '--c2': c2 })
  return (
    <button ref={ref} type="button" disabled={disabled} className={cx('theme-choice', active && 'theme-choice-active')} onClick={onClick} aria-pressed={active}>
      <span className={cx('theme-chip', 'theme-chip-' + id)}>
        <span />
        <span />
        <span />
      </span>
      <span className="text-sm font-medium">{t('themes.' + id + '.name')}</span>
    </button>
  )
}

function Swatch({ c1, c2, active, onClick }: { c1: string; c2: string; active: boolean; onClick: () => void }) {
  const ref = useCssVars<HTMLButtonElement>({ '--c1': c1, '--c2': c2 })
  return <button ref={ref} type="button" className={cx('swatch', active && 'swatch-active')} onClick={onClick} aria-label={`${c1} / ${c2}`} aria-pressed={active} />
}

function DesignSection({ card, draft, set }: { card: Card; draft: Draft; set: <K extends keyof Draft>(k: K, v: Draft[K]) => void }) {
  const { t } = useTranslation()
  const b = card.brand
  return (
    <div className="grid gap-4">
      {b && (b.lock_theme || b.lock_colors || b.lock_font) && <Alert tone="info">{t('editor.brandLocked')}</Alert>}
      <Panel title={<span className="flex items-center gap-2">{t('editor.theme')}<Locked on={b?.lock_theme} /></span>}>
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
          {THEMES.map((id) => (
            <ThemeChoice key={id} id={id} c1={draft.color1} c2={draft.color2} active={draft.theme === id} disabled={b?.lock_theme} onClick={() => set('theme', id)} />
          ))}
        </div>
        <p className="mt-3 text-sm text-muted">{t('themes.' + draft.theme + '.description', { defaultValue: '' })}</p>
      </Panel>
      <Panel title={<span className="flex items-center gap-2">{t('editor.colors')}<Locked on={b?.lock_colors} /></span>}>
        {!b?.lock_colors && (
          <div className="mb-4 flex flex-wrap gap-2">
            {PRESET_COLORS.map(([c1, c2]) => (
              <Swatch
                key={c1 + c2}
                c1={c1}
                c2={c2}
                active={draft.color1 === c1 && draft.color2 === c2}
                onClick={() => {
                  set('color1', c1)
                  set('color2', c2)
                }}
              />
            ))}
          </div>
        )}
        <div className="grid gap-4 sm:grid-cols-3">
          <ColorField label={t('editor.color1')} value={draft.color1} onChange={(v) => set('color1', v)} disabled={b?.lock_colors} />
          <ColorField label={t('editor.color2')} value={draft.color2} onChange={(v) => set('color2', v)} disabled={b?.lock_colors} />
          <ColorField label={t('editor.accent')} value={draft.accent_color || draft.color1} onChange={(v) => set('accent_color', v)} disabled={b?.lock_colors} />
        </div>
        <div className="mt-3 grid gap-2 text-xs text-muted">
          <span className="flex flex-wrap items-center gap-2">
            {t('palette.whiteOnPrimary')} <ContrastBadge fg="#ffffff" bg={draft.color1} />
          </span>
          <span className="flex flex-wrap items-center gap-2">
            {t('palette.primaryOnWhite')} <ContrastBadge fg={draft.color1} bg="#ffffff" />
          </span>
          <span className="flex flex-wrap items-center gap-2">
            {t('palette.accentOnWhite')} <ContrastBadge fg={draft.accent_color || draft.color1} bg="#ffffff" min={3} />
          </span>
        </div>
      </Panel>
      <Panel title={t('editor.appearance')}>
        <div className="grid gap-4 sm:grid-cols-2">
          <Field label={t('editor.colorMode')}>
            <Segmented
              value={draft.color_mode}
              onChange={(v) => set('color_mode', v)}
              items={[
                { id: 'light', label: t('editor.modes.light') },
                { id: 'dark', label: t('editor.modes.dark') },
                { id: 'auto', label: t('editor.modes.auto') },
              ]}
            />
          </Field>
          <Select
            label={
              <span className="flex items-center gap-2">
                {t('editor.font')}
                <Locked on={b?.lock_font} />
              </span>
            }
            disabled={b?.lock_font}
            value={draft.font_family}
            onChange={(e) => set('font_family', e.target.value)}
            options={FONTS.map((f) => ({ value: f.id, label: f.id === 'system' ? t('editor.systemFont') : f.label }))}
          />
        </div>
      </Panel>
    </div>
  )
}

function OptionsSection({ draft, setData }: { draft: Draft; setData: (p: Partial<CardData>) => void }) {
  const { t } = useTranslation()
  const d = draft.data
  const opt = (k: 'sharing' | 'show_directions' | 'leads_enabled' | 'seo_index' | 'show_qr' | 'show_wallet', def: boolean) => (
    <Toggle label={t(`editor.options.${k}`)} hint={t(`editor.options.${k}Hint`)} checked={d[k] ?? def} onChange={(v) => setData({ [k]: v })} />
  )
  return (
    <Panel title={t('editor.sections.options')}>
      <div className="divide-y divide-line">
        {opt('sharing', true)}
        {opt('show_directions', true)}
        {opt('show_qr', true)}
        {opt('show_wallet', true)}
        {opt('leads_enabled', false)}
        {opt('seo_index', false)}
      </div>
    </Panel>
  )
}
