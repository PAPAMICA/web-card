import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useBlocker, useNavigate, useParams } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  IconArrowLeft,
  IconChart,
  IconCode,
  IconEdit,
  IconExternal,
  IconImage,
  IconNfc,
  IconQr,
  IconSettings,
  IconSignature,
  IconWallet,
} from '../components/icons'
import { Button, ErrorBox, Loading, Tabs, useConfirm, useErrorMessage, useToast } from '../components/ui'
import { api } from '../lib/api'
import { displayName } from '../lib/card'
import { useAsync } from '../lib/hooks'
import type { Card } from '../lib/types'
import { normalizeClassicExtras } from '../lib/cardExtraColor'
import { normalizeWalletStyle, walletFieldError, type WalletColorField } from '../lib/walletColor'
import { CardBadges } from './CardTile'
import { EditorTab } from './editor/EditorTab'
import { ShareTab } from './tools/ShareTab'
import { SignatureTab } from './tools/SignatureTab'
import { WalletTab } from './tools/WalletTab'
import { BackgroundTab } from './tools/BackgroundTab'
import { NfcTab } from './tools/NfcTab'
import { EmbedTab } from './tools/EmbedTab'
import { CardAnalyticsTab } from './tools/CardAnalyticsTab'
import { SettingsTab } from './tools/SettingsTab'

export type Draft = Pick<Card, 'label' | 'theme' | 'color_mode' | 'color1' | 'color2' | 'accent_color' | 'font_family' | 'profile' | 'data' | 'wallet'> & { slug: string; video_url: string }

export function draftOf(c: Card): Draft {
  return {
    label: c.label,
    theme: c.theme,
    color_mode: c.color_mode || 'light',
    color1: c.color1,
    color2: c.color2,
    accent_color: c.accent_color ?? '',
    font_family: c.font_family,
    profile: c.profile,
    data: normalizeClassicExtras(c.data),
    wallet: normalizeWalletStyle(c.wallet, c.color1, c.color2),
    slug: c.slug ?? '',
    video_url: c.video_url ?? '',
  }
}

const TABS = ['edit', 'share', 'signature', 'wallet', 'backgrounds', 'nfc', 'embed', 'analytics', 'settings'] as const
export type WorkspaceTab = (typeof TABS)[number]

export default function CardWorkspace({ admin }: { admin?: boolean }) {
  const { cardId = '', tab = 'edit' } = useParams()
  const { t } = useTranslation()
  const nav = useNavigate()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const base = admin ? `/admin/cards/${cardId}` : `/app/cards/${cardId}`
  const { data: card, error, loading, reload, setData: setCard } = useAsync(() => api.get<Card>(`/cards/${cardId}`), [cardId])
  const [draft, setDraft] = useState<Draft | null>(null)
  const [saving, setSaving] = useState(false)
  const [walletErrors, setWalletErrors] = useState<Partial<Record<WalletColorField, string>>>({})
  const current: WorkspaceTab = (TABS as readonly string[]).includes(tab) ? (tab as WorkspaceTab) : 'edit'

  const [draftFor, setDraftFor] = useState('')
  if (card && draftFor !== card.id) {
    setDraftFor(card.id)
    setDraft(draftOf(card))
  }

  const dirty = useMemo(() => card !== undefined && draft !== null && JSON.stringify(draftOf(card)) !== JSON.stringify(draft), [card, draft])

  const blocker = useBlocker(({ currentLocation, nextLocation }) => dirty && !nextLocation.pathname.startsWith(base) && currentLocation.pathname !== nextLocation.pathname)
  useEffect(() => {
    if (blocker.state !== 'blocked') return
    void confirm({ title: t('editor.unsavedTitle'), message: t('editor.unsavedText'), confirm: t('editor.leave'), danger: true }).then((ok) => (ok ? blocker.proceed() : blocker.reset()))
  }, [blocker, confirm, t])
  useEffect(() => {
    if (!dirty) return
    const h = (e: BeforeUnloadEvent) => e.preventDefault()
    window.addEventListener('beforeunload', h)
    return () => window.removeEventListener('beforeunload', h)
  }, [dirty])

  const applyCardFromServer = useCallback(
    (c: Card) => {
      setCard(c)
      setDraft((d) => (d ? { ...d, data: c.data } : d))
    },
    [setCard],
  )

  const save = useCallback(async () => {
    if (!draft || !card) return
    setSaving(true)
    setWalletErrors({})
    const { slug: _omitSlug, ...rest } = draft
    const body = {
      ...rest,
      data: normalizeClassicExtras(draft.data),
      wallet: normalizeWalletStyle(draft.wallet, draft.color1, draft.color2),
    }
    try {
      const updated = await api.put<Card>(`/cards/${cardId}`, body)
      setCard(updated)
      setDraft(draftOf(updated))
      toast(t('editor.saved'))
    } catch (e) {
      const message = errMsg(e)
      const wErr = walletFieldError(message)
      if (Object.keys(wErr).length > 0) setWalletErrors(wErr)
      toast(message, 'danger')
    } finally {
      setSaving(false)
    }
  }, [draft, card, cardId, setCard, toast, t, errMsg])

  useEffect(() => {
    const h = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key === 's') {
        e.preventDefault()
        if (dirty) void save()
      }
    }
    window.addEventListener('keydown', h)
    return () => window.removeEventListener('keydown', h)
  }, [dirty, save])

  if (loading && !card) return <Loading />
  if (error || !card || !draft) return <ErrorBox error={error ?? new Error('not found')} onRetry={reload} />

  const items = [
    { id: 'edit' as const, label: t('workspace.tabs.edit'), icon: <IconEdit size={16} /> },
    { id: 'share' as const, label: t('workspace.tabs.share'), icon: <IconQr size={16} /> },
    { id: 'signature' as const, label: t('workspace.tabs.signature'), icon: <IconSignature size={16} /> },
    { id: 'wallet' as const, label: t('workspace.tabs.wallet'), icon: <IconWallet size={16} /> },
    { id: 'backgrounds' as const, label: t('workspace.tabs.backgrounds'), icon: <IconImage size={16} /> },
    { id: 'nfc' as const, label: t('workspace.tabs.nfc'), icon: <IconNfc size={16} /> },
    { id: 'embed' as const, label: t('workspace.tabs.embed'), icon: <IconCode size={16} /> },
    { id: 'analytics' as const, label: t('workspace.tabs.analytics'), icon: <IconChart size={16} /> },
    { id: 'settings' as const, label: t('workspace.tabs.settings'), icon: <IconSettings size={16} /> },
  ]
  const live = !card.disabled_at && !card.deleted_at

  return (
    <>
      <div className="mb-4 flex flex-wrap items-start justify-between gap-4">
        <div className="min-w-0">
          <Link to={admin ? '/admin/cards' : '/app/cards'} className="mb-2 inline-flex items-center gap-1 text-sm text-muted hover:text-ink">
            <IconArrowLeft size={16} />
            {admin ? t('admin.nav.cards') : t('app.nav.cards')}
          </Link>
          <h1 className="page-title truncate">{draft.label || displayName(draft.data) || t('card.unnamed')}</h1>
          <div className="mt-2 flex flex-wrap items-center gap-2">
            <CardBadges card={card} />
            {card.organization_name && <span className="text-xs text-muted">{card.organization_name}</span>}
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {live && (
            <a className="btn btn-secondary btn-md" href={card.url} target="_blank" rel="noopener noreferrer">
              <IconExternal size={16} />
              {t('workspace.viewPublic')}
            </a>
          )}
          {dirty && (
            <Button variant="ghost" onClick={() => setDraft(draftOf(card))}>
              {t('editor.discard')}
            </Button>
          )}
          <Button onClick={save} loading={saving} disabled={!dirty}>
            {dirty ? t('editor.save') : t('editor.upToDate')}
          </Button>
        </div>
      </div>
      <Tabs value={current} onChange={(v) => nav(v === 'edit' ? base : `${base}/${v}`)} items={items} />
      {dirty && current !== 'edit' && <p className="mb-4 text-sm text-amber-700">{t('workspace.unsavedHint')}</p>}
      {current === 'edit' && <EditorTab card={card} draft={draft} setDraft={setDraft} onCardChange={applyCardFromServer} />}
      {current === 'share' && <ShareTab card={card} onCardChange={setCard} />}
      {current === 'signature' && <SignatureTab card={card} onCard={applyCardFromServer} />}
      {current === 'wallet' && <WalletTab card={card} draft={draft} setDraft={setDraft} fieldErrors={walletErrors} onClearFieldErrors={() => setWalletErrors({})} />}
      {current === 'backgrounds' && <BackgroundTab card={card} onCardChange={setCard} />}
      {current === 'nfc' && <NfcTab card={card} />}
      {current === 'embed' && <EmbedTab card={card} />}
      {current === 'analytics' && <CardAnalyticsTab card={card} />}
      {current === 'settings' && <SettingsTab card={card} setDraft={setDraft} onChanged={reload} admin={admin} onDeleted={() => nav(admin ? '/admin/cards' : '/app/cards')} />}
    </>
  )
}
