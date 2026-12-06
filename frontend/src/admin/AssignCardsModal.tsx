import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Alert, Button, Input, Loading, Modal, Segmented, Select, cx, useErrorMessage, useToast } from '../components/ui'
import { api, qs } from '../lib/api'
import { displayName } from '../lib/card'
import { useAsync, useDebounced } from '../lib/hooks'
import type { Card, Organization, Role, User } from '../lib/types'

/** Gives one or several cards to an existing user, or invites a new user who receives them on first login. */
export function AssignCardsModal({ cards, onClose, onDone }: { cards: Card[]; onClose: () => void; onDone: () => void }) {
  const { t, i18n } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [mode, setMode] = useState<'existing' | 'new'>('existing')
  const [q, setQ] = useState('')
  const dq = useDebounced(q, 250)
  const users = useAsync(() => (mode === 'existing' ? api.get<User[]>(`/admin/users${qs({ q: dq })}`) : Promise.resolve([] as User[])), [mode, dq])
  const orgs = useAsync(() => api.get<Organization[]>('/admin/orgs'), [])
  const [userId, setUserId] = useState('')
  const [email, setEmail] = useState('')
  const [org, setOrg] = useState(cards[0]?.organization_id ?? '')
  const [role, setRole] = useState<Role>('member')
  const [lang, setLang] = useState(i18n.language === 'en' ? 'en' : 'fr')
  const [busy, setBusy] = useState(false)
  const orgId = org || orgs.data?.[0]?.id || ''
  const ready = orgId && (mode === 'existing' ? userId : /^\S+@\S+\.\S+$/.test(email.trim()))
  const legacy = cards.filter((c) => c.source === 'legacy_import').length

  async function submit() {
    setBusy(true)
    try {
      const body = { card_ids: cards.map((c) => c.id), organization_id: orgId, role, lang, ...(mode === 'existing' ? { user_id: userId } : { email: email.trim() }) }
      const r = await api.post<{ status: 'assigned' | 'invited' }>('/admin/cards/assign', body)
      toast(r.status === 'invited' ? t('assign.invited', { email: email.trim(), count: cards.length }) : t('assign.done', { count: cards.length }))
      onDone()
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      open
      onClose={onClose}
      title={t('assign.title', { count: cards.length })}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button loading={busy} disabled={!ready} onClick={submit}>
            {mode === 'existing' ? t('assign.confirm') : t('assign.invite')}
          </Button>
        </>
      }
    >
      <div className="grid gap-4">
        <ul className="flex flex-wrap gap-1.5 text-xs">
          {cards.map((c) => (
            <li key={c.id} className="chip">
              {c.label || displayName(c.data) || c.public_id}
            </li>
          ))}
        </ul>
        {legacy > 0 && <Alert tone="info">{t('assign.legacyKept')}</Alert>}
        <Segmented
          value={mode}
          onChange={setMode}
          items={[
            { id: 'existing', label: t('assign.existing') },
            { id: 'new', label: t('assign.newUser') },
          ]}
        />
        {mode === 'existing' ? (
          <div className="grid gap-2">
            <Input label={t('assign.searchUser')} value={q} onChange={(e) => setQ(e.target.value)} placeholder="nom@exemple.fr" />
            {users.loading ? (
              <Loading />
            ) : (
              <ul className="grid max-h-56 gap-1 overflow-y-auto" role="listbox" aria-label={t('assign.searchUser')}>
                {(users.data ?? []).slice(0, 30).map((u) => (
                  <li key={u.id}>
                    <button type="button" role="option" aria-selected={userId === u.id} className={cx('chip w-full justify-start', userId === u.id && 'chip-active')} onClick={() => setUserId(u.id)}>
                      <span className="truncate">{u.display_name ? `${u.display_name} · ${u.email}` : u.email}</span>
                    </button>
                  </li>
                ))}
              </ul>
            )}
          </div>
        ) : (
          <>
            <Input label={t('site.forms.email')} type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
            <p className="text-xs text-muted">{t('assign.newHint')}</p>
          </>
        )}
        <Select label={t('settings.organization')} value={orgId} onChange={(e) => setOrg(e.target.value)} options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))} />
        <div className="grid gap-4 sm:grid-cols-2">
          <Select label={t('invitations.role')} value={role} onChange={(e) => setRole(e.target.value as Role)} options={(['owner', 'editor', 'member'] as Role[]).map((r) => ({ value: r, label: t('roles.' + r) }))} />
          {mode === 'new' && (
            <Select
              label={t('invitations.lang')}
              value={lang}
              onChange={(e) => setLang(e.target.value)}
              options={[
                { value: 'fr', label: 'Français' },
                { value: 'en', label: 'English' },
              ]}
            />
          )}
        </div>
      </div>
    </Modal>
  )
}

/** Searchable multi-select of cards, used to pre-assign cards in an invitation. */
export function CardPicker({ value, onChange }: { value: Card[]; onChange: (v: Card[]) => void }) {
  const { t } = useTranslation()
  const [q, setQ] = useState('')
  const dq = useDebounced(q, 250)
  const res = useAsync(() => (dq.trim() ? api.get<Card[]>(`/admin/cards${qs({ q: dq })}`) : Promise.resolve([] as Card[])), [dq])
  const has = (c: Card) => value.some((v) => v.id === c.id)
  return (
    <div className="grid gap-2">
      <Input label={t('assign.preassign')} hint={t('assign.preassignHint')} value={q} onChange={(e) => setQ(e.target.value)} placeholder={t('admin.cards.search')} />
      {value.length > 0 && (
        <ul className="flex flex-wrap gap-1.5">
          {value.map((c) => (
            <li key={c.id}>
              <button type="button" className="chip chip-active" onClick={() => onChange(value.filter((v) => v.id !== c.id))} aria-label={t('common.remove') + ' ' + (c.label || c.public_id)}>
                {c.label || displayName(c.data) || c.public_id} ×
              </button>
            </li>
          ))}
        </ul>
      )}
      {(res.data ?? []).length > 0 && (
        <ul className="grid max-h-44 gap-1 overflow-y-auto">
          {(res.data ?? []).slice(0, 20).map((c) => (
            <li key={c.id}>
              <label className="flex cursor-pointer items-center gap-2 rounded-lg px-2 py-1 text-sm hover:bg-slate-50">
                <input type="checkbox" className="accent-brand-600" checked={has(c)} onChange={() => onChange(has(c) ? value.filter((v) => v.id !== c.id) : [...value, c])} />
                <span className="truncate">{c.label || displayName(c.data) || c.public_id}</span>
                <span className="ml-auto truncate text-xs text-muted">{c.organization_name}</span>
              </label>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}
