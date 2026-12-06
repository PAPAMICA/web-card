import { useEffect, useMemo, useState, type Dispatch, type SetStateAction } from 'react'
import { useNavigate } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCopy, IconDownload, IconRefresh, IconTrash } from '../../components/icons'
import { CardIdentifierEditor, pathIdValid } from '../../components/CardIdentifierEditor'
import { slugValid } from '../../components/SlugLinkEditor'
import { CopyField, AButton, Alert, Badge, Button, Modal, Panel, Select, Toggle, useConfirm, useErrorMessage, useToast } from '../../components/ui'
import { api } from '../../lib/api'
import { useAsync } from '../../lib/hooks'
import { formatDate, useSite } from '../../lib/site'
import type { Card, Member, Organization } from '../../lib/types'
import type { Draft } from '../CardWorkspace'

export function SettingsTab({
  card,
  setDraft,
  onChanged,
  onDeleted,
  admin,
}: {
  card: Card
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
  const savedPath = card.public_path_id ?? card.public_id
  const [pathId, setPathId] = useState(savedPath)
  const [slugEdit, setSlugEdit] = useState(card.slug ?? '')

  useEffect(() => {
    setPathId(card.public_path_id ?? card.public_id)
    setSlugEdit(card.slug ?? '')
    setDraft((d) => (d ? { ...d, slug: card.slug ?? '' } : d))
  }, [card.id, card.public_path_id, card.public_id, card.slug, setDraft])

  const idDirty = useMemo(() => pathId !== savedPath || slugEdit !== (card.slug ?? ''), [pathId, savedPath, slugEdit, card.slug])
  const customUrl = slugEdit ? `${base}/card/${slugEdit}` : ''
  const permanentUrl = `${base}/${pathId}/`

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

  async function applyIdentifiers() {
    if (!pathIdValid(pathId)) {
      toast(t('settings.publicPathInvalid'), 'danger')
      return
    }
    if (slugEdit !== '' && !slugValid(slugEdit)) {
      toast(t('settings.slugInvalid'), 'danger')
      return
    }
    if (!(await confirm({ title: t('settings.identifierConfirmTitle'), message: t('settings.identifierConfirmText') }))) return
    const body: { public_path_id?: string; slug?: string } = {}
    if (pathId !== savedPath) body.public_path_id = pathId
    if (slugEdit !== (card.slug ?? '')) body.slug = slugEdit
    setBusy('ids')
    try {
      const updated = await api.patch<Card>(`/cards/${card.id}/identifiers`, body)
      toast(t('settings.identifiersSaved'))
      setDraft((d) => (d ? { ...d, slug: updated.slug ?? '' } : d))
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
        <CardIdentifierEditor cardId={card.id} publicPathId={pathId} slug={slugEdit} onPublicPathIdChange={setPathId} onSlugChange={setSlugEdit} />
        {customUrl ? <CopyField label={t('settings.customUrl')} value={customUrl} breakAll /> : <p className="text-sm text-muted">{t('settings.customUrlEmpty')}</p>}
        <div className="grid gap-2">
          <p className="text-sm text-muted">{t('settings.permanent')}</p>
          <CopyField value={permanentUrl} breakAll />
        </div>
        {idDirty && (
          <Button className="mt-2" onClick={applyIdentifiers} loading={busy === 'ids'}>
            {t('settings.applyIdentifiers')}
          </Button>
        )}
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
          <dt className="text-muted">{t('settings.storageId')}</dt>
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