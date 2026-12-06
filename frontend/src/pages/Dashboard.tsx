import { useEffect, useState } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { WalletButtons } from '../components/WalletButtons'
import { client, type ContactCard, type Organization, type User } from '../api/client'

export function Dashboard() {
  const [user, setUser] = useState<User | null>(null)
  const [orgs, setOrgs] = useState<Organization[]>([])
  const [cards, setCards] = useState<ContactCard[]>([])
  const [orgId, setOrgId] = useState('')
  const [quota, setQuota] = useState<{ card_count: number; plan: { name: string; max_cards: number }; can_create: boolean } | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    void (async () => {
      try {
        const me = await client.me()
        setUser(me)
        const o = await client.orgs()
        setOrgs(o)
        if (o[0]) {
          setOrgId(o[0].id)
          setCards(await client.cards(o[0].id))
          setQuota(await client.orgQuota(o[0].id))
        }
      } catch {
        setUser(null)
      } finally {
        setLoading(false)
      }
    })()
  }, [])

  if (loading) return <p className="p-8">Chargement…</p>
  if (!user) return <Navigate to="/app/login" replace />

  return (
    <div className="mx-auto max-w-5xl px-4 py-8">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-bold">Espace client</h1>
        <nav className="flex gap-3 text-sm">
          <Link to="/qr">QR</Link>
          <Link to="/signatures">Signatures</Link>
          <Link to="/app/org">Organisation</Link>
          <Link to="/app/nfc">NFC</Link>
          {user.is_super_admin && <Link to="/app/admin">Admin</Link>}
        </nav>
      </header>
      <p className="mt-2 text-sm text-zinc-600">{user.email}</p>
      {quota && (
        <p className="mt-1 text-sm text-zinc-600">
          Plan {quota.plan.name} : {quota.card_count} / {quota.plan.max_cards} fiches
          {!quota.can_create && <span className="text-amber-700"> (quota atteint)</span>}
        </p>
      )}
      {orgs.length > 0 && (
        <div className="mt-6 flex flex-wrap items-end gap-4">
          <label className="text-sm">
            Organisation
            <select
              className="ml-2 rounded border px-2 py-1"
              value={orgId}
              onChange={async (e) => {
                setOrgId(e.target.value)
                setCards(await client.cards(e.target.value))
                setQuota(await client.orgQuota(e.target.value))
              }}
            >
              {orgs.map((o) => (
                <option key={o.id} value={o.id}>{o.name}</option>
              ))}
            </select>
          </label>
          <button
            type="button"
            className="rounded bg-sky-600 px-4 py-2 text-sm text-white"
            onClick={async () => {
              if (!orgId) return
              const c = await client.createCard(orgId)
              setCards((prev) => [c, ...prev])
            }}
          >
            Nouvelle fiche
          </button>
        </div>
      )}
      <ul className="mt-8 space-y-3">
        {cards.map((c) => (
          <li key={c.id} className="flex flex-wrap items-center justify-between rounded-xl border p-4">
            <div>
              <p className="font-medium">{(c.data?.firstname as string) || 'Fiche'} {(c.data?.lastname as string) || ''}</p>
              <p className="text-xs text-zinc-500">{c.public_id} · vues {c.view_count}</p>
            </div>
            <CardLinks card={c} />
          </li>
        ))}
      </ul>
    </div>
  )
}

function CardLinks({ card }: { card: ContactCard }) {
  return (
    <div className="flex gap-2 text-sm">
      <Link className="text-sky-700" to={`/app/cards/${card.id}`}>Éditer</Link>
      <a className="text-sky-700" href={`/${card.public_id}/`} target="_blank" rel="noreferrer">Voir</a>
      <WalletButtons publicId={card.public_id} />
    </div>
  )
}