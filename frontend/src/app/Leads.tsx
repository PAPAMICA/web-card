import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconDownload, IconInbox, IconSearch, IconTrash } from '../components/icons'
import { AButton, Badge, Button, EmptyState, ErrorBox, Input, Loading, Modal, PageHeader, Select, Table, Textarea, useConfirm, useErrorMessage, useToast } from '../components/ui'
import { api, qs } from '../lib/api'
import { useAuth } from '../lib/auth'
import { displayName } from '../lib/card'
import { useAsync, useDebounced, useDocumentTitle } from '../lib/hooks'
import { formatDate } from '../lib/site'
import type { Card, Contact } from '../lib/types'

const FIELDS = ['name', 'email', 'phone', 'company', 'message'] as const

export default function Leads() {
  const { t, i18n } = useTranslation()
  const { org } = useAuth()
  useDocumentTitle(t('app.nav.leads') + ' · WebCard')
  const [q, setQ] = useState('')
  const [cardId, setCardId] = useState('')
  const [open, setOpen] = useState<Contact | null>(null)
  const dq = useDebounced(q, 250)
  const cards = useAsync(() => (org ? api.get<Card[]>('/cards') : Promise.resolve([] as Card[])), [org?.id])
  const list = useAsync(() => (org ? api.get<Contact[]>(`/orgs/${org.id}/contacts${qs({ q: dq, card: cardId })}`) : Promise.resolve([] as Contact[])), [org?.id, dq, cardId])

  if (!org) {
    return (
      <>
        <PageHeader title={t('leads.title')} />
        <div className="panel">
          <EmptyState icon={<IconInbox />} title={t('cards.noOrg')} description={t('cards.noOrgText')} />
        </div>
      </>
    )
  }
  const orgCards = (cards.data ?? []).filter((c) => c.organization_id === org.id)
  const rows = list.data ?? []

  return (
    <>
      <PageHeader
        title={t('leads.title')}
        description={t('leads.subtitle')}
        actions={
          <>
            <AButton variant="secondary" href={`/api/orgs/${org.id}/contacts/export.csv${qs({ card: cardId })}`} download>
              <IconDownload size={16} />
              CSV
            </AButton>
            <AButton variant="secondary" href={`/api/orgs/${org.id}/contacts/export.vcf${qs({ card: cardId })}`} download>
              <IconDownload size={16} />
              vCard
            </AButton>
          </>
        }
      />
      <div className="mb-5 flex flex-wrap gap-3">
        <div className="relative w-full max-w-xs">
          <IconSearch size={16} className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted" />
          <Input className="pl-9" placeholder={t('common.search')} aria-label={t('common.search')} value={q} onChange={(e) => setQ(e.target.value)} />
        </div>
        <Select
          className="w-auto"
          aria-label={t('leads.filterCard')}
          value={cardId}
          onChange={(e) => setCardId(e.target.value)}
          options={[{ value: '', label: t('leads.allCards') }, ...orgCards.map((c) => ({ value: c.id, label: c.label || displayName(c.data) || c.public_id }))]}
        />
      </div>
      <ErrorBox error={list.error} onRetry={list.reload} />
      {list.loading && !list.data ? (
        <Loading />
      ) : rows.length === 0 ? (
        <div className="panel">
          <EmptyState icon={<IconInbox />} title={t('leads.empty')} description={t('leads.emptyText')} />
        </div>
      ) : (
        <Table>
          <thead>
            <tr>
              <th>{t('site.forms.name')}</th>
              <th>{t('site.forms.email')}</th>
              <th className="hidden md:table-cell">{t('site.forms.company')}</th>
              <th className="hidden lg:table-cell">{t('leads.card')}</th>
              <th>{t('leads.date')}</th>
              <th className="hidden sm:table-cell">{t('leads.consent')}</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((c) => (
              <tr key={c.id} className="cursor-pointer" onClick={() => setOpen(c)}>
                <td className="font-medium">
                  <button type="button" className="text-left hover:underline" onClick={() => setOpen(c)}>
                    {c.data.name || '—'}
                  </button>
                </td>
                <td>{c.data.email || c.data.phone || '—'}</td>
                <td className="hidden md:table-cell">{c.data.company || '—'}</td>
                <td className="hidden lg:table-cell">{c.card_name || '—'}</td>
                <td className="whitespace-nowrap">{formatDate(c.created_at, i18n.language)}</td>
                <td className="hidden sm:table-cell">{c.consented_at ? <Badge tone="success">{t('leads.consentGiven')}</Badge> : <Badge>{t('leads.consentNone')}</Badge>}</td>
              </tr>
            ))}
          </tbody>
        </Table>
      )}
      {open && <LeadModal orgId={org.id} contact={open} onClose={() => setOpen(null)} onChanged={list.reload} />}
    </>
  )
}

function LeadModal({ orgId, contact, onClose, onChanged }: { orgId: string; contact: Contact; onClose: () => void; onChanged: () => void }) {
  const { t, i18n } = useTranslation()
  const toast = useToast()
  const confirm = useConfirm()
  const errMsg = useErrorMessage()
  const [notes, setNotes] = useState(contact.notes)
  const [tags, setTags] = useState((contact.tags ?? []).join(', '))
  const [busy, setBusy] = useState(false)

  async function save() {
    setBusy(true)
    try {
      await api.put(`/orgs/${orgId}/contacts/${contact.id}`, {
        notes,
        tags: tags
          .split(',')
          .map((x) => x.trim())
          .filter(Boolean),
      })
      toast(t('common.saved'))
      onChanged()
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    } finally {
      setBusy(false)
    }
  }
  async function remove() {
    if (!(await confirm({ title: t('leads.deleteTitle'), message: t('leads.deleteText'), danger: true, confirm: t('common.delete') }))) return
    try {
      await api.del(`/orgs/${orgId}/contacts/${contact.id}`)
      toast(t('leads.deleted'))
      onChanged()
      onClose()
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  const extra = Object.entries(contact.data).filter(([k, v]) => v && !(FIELDS as readonly string[]).includes(k))
  return (
    <Modal
      open
      onClose={onClose}
      title={contact.data.name || contact.data.email || t('leads.lead')}
      wide
      footer={
        <>
          <Button variant="ghost" className="mr-auto text-red-600" onClick={remove}>
            <IconTrash size={16} />
            {t('common.delete')}
          </Button>
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button onClick={save} loading={busy}>
            {t('common.save')}
          </Button>
        </>
      }
    >
      <dl className="grid grid-cols-[8rem_1fr] gap-x-4 gap-y-2 text-sm">
        {FIELDS.filter((f) => contact.data[f]).map((f) => (
          <div key={f} className="contents">
            <dt className="text-muted">{t('site.forms.' + f)}</dt>
            <dd className="whitespace-pre-wrap break-words">
              {f === 'email' ? <a className="text-brand-700 underline" href={`mailto:${contact.data[f]}`}>{contact.data[f]}</a> : f === 'phone' ? <a className="text-brand-700 underline" href={`tel:${contact.data[f].replace(/[^\d+]/g, '')}`}>{contact.data[f]}</a> : contact.data[f]}
            </dd>
          </div>
        ))}
        {extra.map(([k, v]) => (
          <div key={k} className="contents">
            <dt className="text-muted">{k}</dt>
            <dd className="break-words">{v}</dd>
          </div>
        ))}
        <dt className="text-muted">{t('leads.card')}</dt>
        <dd>{contact.card_name || '—'}</dd>
        <dt className="text-muted">{t('leads.date')}</dt>
        <dd>{formatDate(contact.created_at, i18n.language, true)}</dd>
        <dt className="text-muted">{t('leads.consent')}</dt>
        <dd>
          {contact.consented_at ? (
            <>
              <span>{formatDate(contact.consented_at, i18n.language, true)}</span>
              {contact.consent_version && <span className="ml-2 text-xs text-muted">v{contact.consent_version}</span>}
              {contact.consent_text && <p className="mt-1 text-xs text-muted">« {contact.consent_text} »</p>}
            </>
          ) : (
            t('leads.consentNone')
          )}
        </dd>
      </dl>
      <Textarea label={t('leads.notes')} rows={3} maxLength={4000} value={notes} onChange={(e) => setNotes(e.target.value)} />
      <Input label={t('leads.tags')} hint={t('leads.tagsHint')} value={tags} onChange={(e) => setTags(e.target.value)} />
    </Modal>
  )
}
