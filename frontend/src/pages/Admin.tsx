import { useEffect, useState, type FormEvent } from 'react'
import { Link, Navigate } from 'react-router-dom'
import { client, type ContactCard, type Organization, type User } from '../api/client'

export function Admin() {
  const [user, setUser] = useState<User | null>(null)
  const [orgs, setOrgs] = useState<Organization[]>([])
  const [users, setUsers] = useState<User[]>([])
  const [cards, setCards] = useState<ContactCard[]>([])
  const [orgName, setOrgName] = useState('')
  const [ownerEmail, setOwnerEmail] = useState('')
  const [plans, setPlans] = useState<{ id: string; name: string; max_cards: number }[]>([])
  const [planOrg, setPlanOrg] = useState('')
  const [planId, setPlanId] = useState('free')

  useEffect(() => {
    void (async () => {
      try {
        const me = await client.me()
        if (!me.is_super_admin) {
          setUser(me)
          return
        }
        setUser(me)
        setOrgs(await client.adminOrgs())
        setUsers(await client.adminUsers())
        setCards(await client.adminCards())
        setPlans(await client.adminPlans())
      } catch {
        setUser(null)
      }
    })()
  }, [])

  if (!user) return <Navigate to="/app/login" replace />
  if (!user.is_super_admin) return <p className="p-8">Accès refusé</p>

  async function createOrg(e: FormEvent) {
    e.preventDefault()
    await client.adminCreateOrg(orgName, ownerEmail)
    setOrgs(await client.adminOrgs())
    setOrgName('')
    setOwnerEmail('')
  }

  return (
    <div className="mx-auto max-w-5xl px-4 py-8">
      <Link to="/app" className="text-sm text-sky-700">← Espace client</Link>
      <h1 className="mt-4 text-2xl font-bold">Administration</h1>
      <section className="mt-8">
        <h2 className="font-semibold">Créer une organisation</h2>
        <form className="mt-2 flex flex-wrap gap-2" onSubmit={createOrg}>
          <input className="rounded border px-2 py-1" placeholder="Nom" value={orgName} onChange={(e) => setOrgName(e.target.value)} required />
          <input className="rounded border px-2 py-1" placeholder="E-mail owner" type="email" value={ownerEmail} onChange={(e) => setOwnerEmail(e.target.value)} />
          <button type="submit" className="rounded bg-sky-600 px-3 py-1 text-white">Créer</button>
        </form>
      </section>
      <section className="mt-8">
        <h2 className="font-semibold">Attribuer un plan</h2>
        <div className="mt-2 flex flex-wrap gap-2">
          <select className="rounded border px-2 py-1" value={planOrg} onChange={(e) => setPlanOrg(e.target.value)}>
            <option value="">Organisation</option>
            {orgs.map((o) => <option key={o.id} value={o.id}>{o.name}</option>)}
          </select>
          <select className="rounded border px-2 py-1" value={planId} onChange={(e) => setPlanId(e.target.value)}>
            {plans.map((p) => <option key={p.id} value={p.id}>{p.name} ({p.max_cards})</option>)}
          </select>
          <button
            type="button"
            className="rounded bg-sky-600 px-3 py-1 text-white"
            disabled={!planOrg}
            onClick={() => void client.adminSetPlan(planOrg, planId)}
          >
            Appliquer
          </button>
        </div>
      </section>
      <section className="mt-8 grid gap-6 md:grid-cols-2">
        <div>
          <h2 className="font-semibold">Organisations ({orgs.length})</h2>
          <ul className="mt-2 text-sm">
            {orgs.map((o) => <li key={o.id}>{o.name}</li>)}
          </ul>
        </div>
        <div>
          <h2 className="font-semibold">Utilisateurs ({users.length})</h2>
          <ul className="mt-2 text-sm">
            {users.map((u) => <li key={u.id}>{u.email}{u.is_super_admin ? ' · admin' : ''}</li>)}
          </ul>
        </div>
      </section>
      <section className="mt-8">
        <h2 className="font-semibold">Fiches ({cards.length})</h2>
        <ul className="mt-2 max-h-64 overflow-auto text-xs">
          {cards.map((c) => (
            <li key={c.id}>{c.public_id} — org {c.organization_id}</li>
          ))}
        </ul>
      </section>
    </div>
  )
}