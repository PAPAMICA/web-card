import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { IconChevronDown, IconChevronUp, IconPlus, IconTrash } from '../../components/icons'
import { Button, Input, Select } from '../../components/ui'
import { ADDRESS_TYPES, EMAIL_TYPES, NETWORKS, PHONE_TYPES, networkIcon } from '../../lib/card'
import type { Address, Channel, Email, Link, Phone } from '../../lib/types'
import { SocialIcon } from '../../card/parts'

const MAX = 20

function move<T>(list: T[], i: number, d: -1 | 1): T[] {
  const j = i + d
  if (j < 0 || j >= list.length) return list
  const next = [...list]
  ;[next[i], next[j]] = [next[j], next[i]]
  return next
}

function Row({ children, onUp, onDown, onRemove, first, last }: { children: ReactNode; onUp: () => void; onDown: () => void; onRemove: () => void; first: boolean; last: boolean }) {
  const { t } = useTranslation()
  return (
    <div className="list-row">
      <div className="min-w-0 flex-1">{children}</div>
      <div className="flex shrink-0 flex-col gap-0.5">
        <button type="button" className="icon-btn icon-btn-sm" onClick={onUp} disabled={first} aria-label={t('editor.moveUp')}>
          <IconChevronUp size={14} />
        </button>
        <button type="button" className="icon-btn icon-btn-sm" onClick={onDown} disabled={last} aria-label={t('editor.moveDown')}>
          <IconChevronDown size={14} />
        </button>
      </div>
      <button type="button" className="icon-btn icon-btn-sm text-red-600" onClick={onRemove} aria-label={t('common.remove')}>
        <IconTrash size={16} />
      </button>
    </div>
  )
}

function List<T>({ items, onChange, render, blank, addLabel }: { items: T[]; onChange: (v: T[]) => void; render: (it: T, set: (v: T) => void) => ReactNode; blank: () => T; addLabel: string }) {
  return (
    <div className="grid gap-2">
      {items.map((it, i) => (
        <Row
          key={i}
          first={i === 0}
          last={i === items.length - 1}
          onUp={() => onChange(move(items, i, -1))}
          onDown={() => onChange(move(items, i, 1))}
          onRemove={() => onChange(items.filter((_, k) => k !== i))}
        >
          {render(it, (v) => onChange(items.map((x, k) => (k === i ? v : x))))}
        </Row>
      ))}
      {items.length < MAX && (
        <div>
          <Button variant="subtle" size="sm" onClick={() => onChange([...items, blank()])}>
            <IconPlus size={16} />
            {addLabel}
          </Button>
        </div>
      )}
    </div>
  )
}

export function PhonesEditor({ value, onChange }: { value: Phone[]; onChange: (v: Phone[]) => void }) {
  const { t } = useTranslation()
  return (
    <List
      items={value}
      onChange={onChange}
      blank={(): Phone => ({ type: 'mobile', value: '' })}
      addLabel={t('editor.addPhone')}
      render={(p, set) => (
        <div className="grid gap-2 sm:grid-cols-[9rem_1fr_9rem]">
          <Select aria-label={t('editor.type')} value={p.type} onChange={(e) => set({ ...p, type: e.target.value })} options={PHONE_TYPES.map((x) => ({ value: x, label: t('card.phoneTypes.' + x) }))} />
          <Input aria-label={t('editor.fields.phone')} type="tel" placeholder="+41 79 000 00 00" value={p.value} maxLength={40} onChange={(e) => set({ ...p, value: e.target.value })} />
          <Input aria-label={t('editor.customLabel')} placeholder={t('editor.customLabel')} value={p.label ?? ''} maxLength={60} onChange={(e) => set({ ...p, label: e.target.value })} />
        </div>
      )}
    />
  )
}

export function EmailsEditor({ value, onChange }: { value: Email[]; onChange: (v: Email[]) => void }) {
  const { t } = useTranslation()
  return (
    <List
      items={value}
      onChange={onChange}
      blank={(): Email => ({ type: 'work', value: '' })}
      addLabel={t('editor.addEmail')}
      render={(p, set) => (
        <div className="grid gap-2 sm:grid-cols-[9rem_1fr_9rem]">
          <Select aria-label={t('editor.type')} value={p.type} onChange={(e) => set({ ...p, type: e.target.value })} options={EMAIL_TYPES.map((x) => ({ value: x, label: t('card.emailTypes.' + x) }))} />
          <Input aria-label={t('editor.fields.email')} type="email" placeholder="nom@entreprise.ch" value={p.value} maxLength={254} onChange={(e) => set({ ...p, value: e.target.value })} />
          <Input aria-label={t('editor.customLabel')} placeholder={t('editor.customLabel')} value={p.label ?? ''} maxLength={60} onChange={(e) => set({ ...p, label: e.target.value })} />
        </div>
      )}
    />
  )
}

export function AddressesEditor({ value, onChange }: { value: Address[]; onChange: (v: Address[]) => void }) {
  const { t } = useTranslation()
  const f = (a: Address, set: (v: Address) => void, k: keyof Address, cls = '') => (
    <Input className={cls} aria-label={t('editor.address.' + k)} placeholder={t('editor.address.' + k)} value={(a[k] as string) ?? ''} maxLength={200} onChange={(e) => set({ ...a, [k]: e.target.value })} />
  )
  return (
    <List
      items={value}
      onChange={onChange}
      blank={() => ({ type: 'work', street: '', zip: '', city: '', country: '' })}
      addLabel={t('editor.addAddress')}
      render={(a, set) => (
        <div className="grid gap-2 sm:grid-cols-6">
          <Select className="sm:col-span-2" aria-label={t('editor.type')} value={a.type} onChange={(e) => set({ ...a, type: e.target.value })} options={ADDRESS_TYPES.map((x) => ({ value: x, label: t('card.addressTypes.' + x) }))} />
          {f(a, set, 'label', 'sm:col-span-4')}
          {f(a, set, 'venue', 'sm:col-span-6')}
          {f(a, set, 'street', 'sm:col-span-4')}
          {f(a, set, 'street_number', 'sm:col-span-2')}
          {f(a, set, 'ext', 'sm:col-span-3')}
          {f(a, set, 'pobox', 'sm:col-span-3')}
          {f(a, set, 'zip', 'sm:col-span-2')}
          {f(a, set, 'city', 'sm:col-span-4')}
          {f(a, set, 'state', 'sm:col-span-3')}
          {f(a, set, 'country', 'sm:col-span-3')}
        </div>
      )}
    />
  )
}

export function LinksEditor({ value, onChange }: { value: Link[]; onChange: (v: Link[]) => void }) {
  const { t } = useTranslation()
  return (
    <List
      items={value}
      onChange={onChange}
      blank={() => ({ label: '', url: '' })}
      addLabel={t('editor.addLink')}
      render={(l, set) => (
        <div className="grid gap-2 sm:grid-cols-[1fr_1.5fr]">
          <Input aria-label={t('editor.linkLabel')} placeholder={t('editor.linkLabel')} value={l.label} maxLength={80} onChange={(e) => set({ ...l, label: e.target.value })} />
          <Input aria-label="URL" placeholder="https://…" value={l.url} maxLength={500} onChange={(e) => set({ ...l, url: e.target.value })} />
        </div>
      )}
    />
  )
}

export function SocialsEditor({ value, onChange }: { value: Channel[]; onChange: (v: Channel[]) => void }) {
  const { t } = useTranslation()
  const used = new Set(value.map((c) => c.name))
  return (
    <div className="grid gap-3">
      <List
        items={value}
        onChange={onChange}
        blank={() => ({ name: 'LinkedIn', link: '', label: 'LinkedIn', input_prefix_label: 'URL' })}
        addLabel={t('editor.addSocial')}
        render={(c, set) => {
          const net = NETWORKS.find((n) => n.name === c.name)
          const options = NETWORKS.map((n) => ({ value: n.name, label: n.name }))
          if (!net) options.unshift({ value: c.name, label: c.name })
          return (
            <div className="grid items-center gap-2 sm:grid-cols-[auto_11rem_1fr]">
              <SocialIcon name={networkIcon(c.name)} size="sm" />
              <Select
                aria-label={t('editor.network')}
                value={c.name}
                onChange={(e) => {
                  const n = NETWORKS.find((x) => x.name === e.target.value)
                  set({ ...c, name: e.target.value, label: e.target.value, input_prefix_label: n?.prefix ?? 'URL' })
                }}
                options={options}
              />
              <Input aria-label={t('editor.profileLink')} placeholder={net?.placeholder ?? 'https://…'} value={c.link} maxLength={300} onChange={(e) => set({ ...c, link: e.target.value })} />
            </div>
          )
        }}
      />
      {value.length < MAX && (
        <div className="flex flex-wrap gap-1.5">
          {NETWORKS.filter((n) => !used.has(n.name))
            .slice(0, 10)
            .map((n) => (
              <button key={n.name} type="button" className="chip" onClick={() => onChange([...value, { name: n.name, link: '', label: n.name, input_prefix_label: n.prefix }])}>
                <SocialIcon name={n.icon} size="sm" />
                {n.name}
              </button>
            ))}
        </div>
      )}
    </div>
  )
}
