import { useMemo, useState, type ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCard, IconPlus, IconSearch, IconUpload } from '../components/icons'
import { Button, ErrorBox, Input, Modal, Segmented, Select, Spinner, useErrorMessage, useToast } from '../components/ui'
import { api } from '../lib/api'
import { canManageCards, useAuth } from '../lib/auth'
import { displayName } from '../lib/card'
import { useAsync, useDocumentTitle } from '../lib/hooks'
import type { Card, Member } from '../lib/types'
import { CardPreview, NewCardTile } from './CardPreview'
import { ImportCsvModal } from './ImportCsv'
import './dashboard/dashboard.css'

export function NewCardModal({ open, onClose }: { open: boolean; onClose: () => void }) {
  const { t } = useTranslation()
  const { org, me } = useAuth()
  const nav = useNavigate()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const manager = canManageCards(org, me?.user)
  const [label, setLabel] = useState('')
  const [profile, setProfile] = useState<'professional' | 'personal'>('professional')
  const [owner, setOwner] = useState('')
  const [first, setFirst] = useState('')
  const [last, setLast] = useState('')
  const [busy, setBusy] = useState(false)
  const members = useAsync(() => (open && manager && org ? api.get<{ members: Member[] }>(`/orgs/${org.id}/members`) : Promise.resolve({ members: [] as Member[] })), [open, manager, org?.id])

  async function create() {
    if (!org) return
    setBusy(true)
    try {
      const c = await api.post<Card>(`/orgs/${org.id}/cards`, {
        label,
        owner_user_id: owner || undefined,
        data: { firstname: first, lastname: last },
      })
      if (profile === 'personal') await api.put(`/cards/${c.id}`, { profile, data: c.data })
      toast(t('cards.created'))
      onClose()
      nav(`/app/cards/${c.id}`)
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={t('cards.new')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={create} loading={busy} disabled={!org}>
            {t('cards.create')}
          </Button>
        </>
      }
    >
      <div className="grid gap-4 sm:grid-cols-2">
        <Input label={t('editor.fields.firstname')} value={first} onChange={(e) => setFirst(e.target.value)} />
        <Input label={t('editor.fields.lastname')} value={last} onChange={(e) => setLast(e.target.value)} />
      </div>
      <Input label={t('cards.label')} hint={t('cards.labelHint')} value={label} onChange={(e) => setLabel(e.target.value)} maxLength={80} />
      <div className="field">
        <span className="field-label">{t('editor.profile')}</span>
        <Segmented
          value={profile}
          onChange={setProfile}
          items={[
            { id: 'professional', label: t('editor.profiles.professional') },
            { id: 'personal', label: t('editor.profiles.personal') },
          ]}
        />
      </div>
      {manager && (members.data?.members.length ?? 0) > 1 && (
        <Select
          label={t('cards.owner')}
          value={owner}
          onChange={(e) => setOwner(e.target.value)}
          options={[{ value: '', label: t('cards.ownerMe') }, ...(members.data?.members ?? []).filter((m) => m.user_id !== me?.user.id).map((m) => ({ value: m.user_id, label: m.display_name || m.email }))]}
        />
      )}
    </Modal>
  )
}

function ListEmpty({ icon, title, text, action }: { icon: ReactNode; title: ReactNode; text: ReactNode; action?: ReactNode }) {
  return (
    <div className="dash-empty">
      <span className="dash-empty-icon">{icon}</span>
      <div className="min-w-0">
        <p className="dash-empty-title">{title}</p>
        <p className="dash-empty-text">{text}</p>
        {action && <div className="mt-3">{action}</div>}
      </div>
    </div>
  )
}

export default function CardsList() {
  const { t } = useTranslation()
  const { org, me } = useAuth()
  const manager = canManageCards(org, me?.user)
  const [scope, setScope] = useState<'mine' | 'org'>('mine')
  const [q, setQ] = useState('')
  const [newOpen, setNewOpen] = useState(false)
  const [importOpen, setImportOpen] = useState(false)
  const cards = useAsync(() => (scope === 'org' && org ? api.get<Card[]>(`/orgs/${org.id}/cards`) : api.get<Card[]>('/cards')), [scope, org?.id])
  useDocumentTitle(t('cards.title') + ' · WebCard')

  const list = useMemo(() => {
    const all = (cards.data ?? []).filter((c) => !c.deleted_at && (scope === 'org' || !org || c.organization_id === org.id))
    const needle = q.trim().toLowerCase()
    if (!needle) return all
    return all.filter((c) => [c.label, displayName(c.data), c.data.job, c.data.company, c.public_id, c.slug].some((x) => String(x ?? '').toLowerCase().includes(needle)))
  }, [cards.data, q, scope, org])

  return (
    <div className="dash">
      <header className="dash-hero">
        <div className="min-w-0">
          <h1 className="page-title">{t('cards.title')}</h1>
          <p className="page-desc">{t('cards.subtitle')}</p>
        </div>
        <div className="dash-hero-actions">
          {manager && (
            <Button variant="secondary" onClick={() => setImportOpen(true)}>
              <IconUpload size={16} />
              {t('cards.import')}
            </Button>
          )}
          <Button onClick={() => setNewOpen(true)} disabled={!org}>
            <IconPlus size={16} />
            {t('cards.new')}
          </Button>
        </div>
      </header>

      <div className="dash-toolbar">
        {manager && (
          <Segmented
            value={scope}
            onChange={setScope}
            items={[
              { id: 'mine', label: t('cards.scopeMine') },
              { id: 'org', label: t('cards.scopeOrg') },
            ]}
          />
        )}
        <div className="dash-search">
          <IconSearch size={16} className="dash-search-icon" aria-hidden />
          <Input placeholder={t('common.search')} value={q} onChange={(e) => setQ(e.target.value)} aria-label={t('common.search')} />
        </div>
      </div>

      <ErrorBox error={cards.error} onRetry={cards.reload} />
      {cards.loading ? (
        <div className="dash-loading">
          <Spinner />
        </div>
      ) : list.length === 0 ? (
        <ListEmpty
          icon={<IconCard size={20} />}
          title={org ? t('cards.empty') : t('cards.noOrg')}
          text={org ? t('cards.emptyText') : t('cards.noOrgText')}
          action={
            org && (
              <Button onClick={() => setNewOpen(true)}>
                <IconPlus size={16} />
                {t('cards.new')}
              </Button>
            )
          }
        />
      ) : (
        <div className="dash-cards">
          {list.map((c) => (
            <CardPreview key={c.id} card={c} showSourceTags />
          ))}
          {org && <NewCardTile onClick={() => setNewOpen(true)} />}
        </div>
      )}

      <NewCardModal open={newOpen} onClose={() => setNewOpen(false)} />
      {org && <ImportCsvModal open={importOpen} orgId={org.id} onClose={() => setImportOpen(false)} onDone={cards.reload} />}
    </div>
  )
}