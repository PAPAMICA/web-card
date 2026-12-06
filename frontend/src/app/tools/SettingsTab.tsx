import { useState, type Dispatch, type SetStateAction } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCopy, IconDownload, IconRefresh, IconTrash } from '../../components/icons'
import { AButton, Alert, Badge, Button, Field, Modal, Panel, Select, Toggle, useConfirm, useErrorMessage, useToast } from '../../components/ui'
import { api } from '../../lib/api'
import { useAsync } from '../../lib/hooks'
import { formatDate, useSite } from '../../lib/site'
import type { Card, Member, Organization } from '../../lib/types'
import type { Draft } from '../CardWorkspace'

export function SettingsTab({
  card,
  draft,
  setDraft,
  onChanged,
  onDeleted,
  admin,
}: {
  card: Card
  draft: Draft
  setDraft: Dispatch<SetStateAction<Draft | null>>
  onChanged: () => void
  onDeleted: () => void
  admin?: boolean
}) {
  const { t, i18n } = useTranslation()
  const site = useSite()
  const nav = useNavigate()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const [busy, setBusy] = useState('')
  const [transferOpen, setTransferOpen] = useState(false)
  const base = (site?.base_url ?? window.location.origin).replace(/\/$/, '')
  const slugValid = draft.slug === '' || /^[a-z0-9](?:[a-z0-9-]{1,46})[a-z0-9]$/.test(draft.slug)

  async function run(key: string, fn: () => Promise<unknown>, ok?: string) {
    setBusy(key)
    try {
      await fn()
      if (ok) toast(ok)
      onChanged()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy('')
    }
  }

  async function duplicate() {
    setBusy('dup')
    try {
      const c = await api.post<Card>(`/cards/${card.id}/duplicate`)
      toast(t('settings.duplicated'))
      nav(admin ? `/admin/cards/${c.id}` : `/app/cards/${c.id}`)
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy('')
    }
  }

  async function remove() {
    if (!(await confirm({ title: t('settings.deleteTitle'), message: t('settings.deleteText'), confirm: t('common.delete'), danger: true }))) return
    try {
      await api.del(`/cards/${card.id}`)
      toast(t('settings.deleted'))
      onDeleted()
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  return (
    <div className="grid gap-4 lg:grid-cols-2">
      <Panel title={t('settings.link')} description={t('settings.linkHint')}>
        <Field label={t('settings.slug')} error={slugValid ? undefined : t('settings.slugInvalid')} hint={t('settings.slugHint')}>
          <div className="flex items-stretch">
            <span className="input-addon">{base.replace(/^https?:\/\//, '')}/card/</span>
            <input
              className="input rounded-l-none"
              value={draft.slug}
              maxLength={48}
              placeholder="prenom-nom"
              aria-label={t('settings.slug')}
              onChange={(e) => setDraft((d) => (d ? { ...d, slug: e.target.value.toLowerCase().replace(/[^a-z0-9-]/g, '-') } : d))}
            />
          </div>
        </Field>
        <p className="mt-3 text-sm text-muted">
          {t('settings.permanent')} <code className="break-all font-mono text-xs">{`${base}/${card.public_id}`}</code>
        </p>
      </Panel>

      <Panel title={t('settings.visibility')}>
        <Toggle
          label={t('settings.published')}
          hint={t('settings.publishedHint')}
          checked={!card.disabled_at}
          disabled={Boolean(card.deleted_at) || busy === 'pub'}
          onChange={(v) => void run('pub', () => api.post(`/cards/${card.id}/publish`, { published: v }), v ? t('settings.nowPublished') : t('settings.nowHidden'))}
        />
        <dl className="mt-4 grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm">
          <dt className="text-muted">{t('settings.organization')}</dt>
          <dd>{card.organization_name ?? '—'}</dd>
          <dt className="text-muted">{t('settings.owner')}</dt>
          <dd>{card.owner_email ?? t('settings.noOwner')}</dd>
          <dt className="text-muted">{t('settings.created')}</dt>
          <dd>{formatDate(card.created_at, i18n.language)}</dd>
          <dt className="text-muted">{t('settings.updated')}</dt>
          <dd>{formatDate(card.updated_at, i18n.language, true)}</dd>
          <dt className="text-muted">ID</dt>
          <dd className="break-all font-mono text-xs">{card.public_id}</dd>
        </dl>
      </Panel>

      <Panel title={t('settings.vcard')} description={t('settings.vcardHint')}>
        <div className="flex flex-wrap items-center gap-2">
          <AButton variant="secondary" size="sm" href={`/api/cards/${card.id}/vcard.vcf`} download>
            <IconDownload size={16} />
            {t('share.downloadVcard')}
          </AButton>
          {card.has_original_vcard && <Badge tone={card.vcard_pristine ? 'success' : 'warning'}>{card.vcard_pristine ? t('settings.pristine') : t('settings.regenerated')}</Badge>}
        </div>
        {card.has_original_vcard && <p className="mt-3 text-sm text-muted">{card.vcard_pristine ? t('settings.pristineText') : t('settings.regeneratedText')}</p>}
        {admin && card.has_original_vcard && !card.vcard_pristine && (
          <Button
            className="mt-3"
            variant="secondary"
            size="sm"
            loading={busy === 'vcf'}
            onClick={async () => {
              if (await confirm({ title: t('settings.restoreVcard'), message: t('settings.restoreVcardText') })) void run('vcf', () => api.post(`/admin/cards/${card.id}/restore-vcard`), t('settings.restoredVcard'))
            }}
          >
            <IconRefresh size={16} />
            {t('settings.restoreVcard')}
          </Button>
        )}
      </Panel>

      <Panel title={t('settings.actions')}>
        <div className="flex flex-wrap gap-2">
          <Button variant="secondary" onClick={duplicate} loading={busy === 'dup'}>
            <IconCopy size={16} />
            {t('settings.duplicate')}
          </Button>
          {admin && (
            <Button variant="secondary" onClick={() => setTransferOpen(true)}>
              {t('settings.transfer')}
            </Button>
          )}
          {admin && card.deleted_at && (
            <Button variant="secondary" loading={busy === 'restore'} onClick={() => void run('restore', () => api.post(`/admin/cards/${card.id}/restore`), t('settings.restored'))}>
              <IconRefresh size={16} />
              {t('settings.restore')}
            </Button>
          )}
        </div>
        <div className="mt-6 border-t border-line pt-4">
          <h3 className="text-sm font-semibold text-red-700">{t('settings.danger')}</h3>
          {card.can_delete && !card.deleted_at ? (
            <>
              <p className="mt-1 text-sm text-muted">{t('settings.deleteHint')}</p>
              <Button className="mt-3" variant="danger" onClick={remove}>
                <IconTrash size={16} />
                {t('settings.delete')}
              </Button>
            </>
          ) : (
            <p className="mt-1 text-sm text-muted">{card.deleted_at ? t('settings.alreadyDeleted') : card.source === 'legacy_import' ? t('settings.legacyProtected') : t('settings.noDelete')}</p>
          )}
        </div>
      </Panel>
      {admin && <TransferModal open={transferOpen} card={card} onClose={() => setTransferOpen(false)} onDone={onChanged} />}
    </div>
  )
}

function TransferModal({ open, card, onClose, onDone }: { open: boolean; card: Card; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [org, setOrg] = useState(card.organization_id)
  const [owner, setOwner] = useState(card.owner_user_id ?? '')
  const [busy, setBusy] = useState(false)
  const orgs = useAsync(() => (open ? api.get<Organization[]>('/admin/orgs') : Promise.resolve([] as Organization[])), [open])
  const members = useAsync(() => (open && org ? api.get<{ members: Member[] }>(`/admin/orgs/${org}`) : Promise.resolve({ members: [] as Member[] })), [open, org])

  async function submit() {
    setBusy(true)
    try {
      await api.post(`/admin/cards/${card.id}/transfer`, { organization_id: org, owner_user_id: owner || null })
      toast(t('settings.transferred'))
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
      open={open}
      onClose={onClose}
      title={t('settings.transfer')}
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={submit} loading={busy}>
            {t('settings.transfer')}
          </Button>
        </>
      }
    >
      <Alert tone="info">{t('settings.transferHint')}</Alert>
      <Select
        label={t('settings.organization')}
        value={org}
        onChange={(e) => {
          setOrg(e.target.value)
          setOwner('')
        }}
        options={(orgs.data ?? []).map((o) => ({ value: o.id, label: o.name }))}
      />
      <Select
        label={t('settings.owner')}
        value={owner}
        onChange={(e) => setOwner(e.target.value)}
        options={[{ value: '', label: t('settings.noOwner') }, ...(members.data?.members ?? []).map((m) => ({ value: m.user_id, label: m.display_name ? `${m.display_name} (${m.email})` : m.email }))]}
      />
    </Modal>
  )
}
