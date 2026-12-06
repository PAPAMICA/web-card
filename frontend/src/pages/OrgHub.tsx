import { useEffect, useState } from 'react'
import { Link, Navigate } from 'react-router-dom'
import {
  client,
  emptyOrgWebhookForm,
  orgWebhookToForm,
  type Organization,
  type OrgWebhookForm,
  type User,
} from '../api/client'

export function OrgHub() {
  const [user, setUser] = useState<User | null>(null)
  const [orgId, setOrgId] = useState('')
  const [orgs, setOrgs] = useState<Organization[]>([])
  const [analytics, setAnalytics] = useState<{ views: number; vcard_saves: number; wallet_saves: number; leads: number } | null>(null)
  const [contacts, setContacts] = useState<unknown[]>([])
  const [directoryQ, setDirectoryQ] = useState('')
  const [directory, setDirectory] = useState<unknown[]>([])
  const [brand, setBrand] = useState<Record<string, string>>({})
  const [webhook, setWebhook] = useState<OrgWebhookForm>(emptyOrgWebhookForm())

  useEffect(() => {
    void (async () => {
      try {
        const me = await client.me()
        setUser(me)
        const o = await client.orgs()
        setOrgs(o)
        if (o[0]) setOrgId(o[0].id)
      } catch {
        setUser(null)
      }
    })()
  }, [])

  useEffect(() => {
    if (!orgId) return
    void (async () => {
      setAnalytics(await client.orgAnalytics(orgId))
      setContacts(await client.orgContacts(orgId))
      setBrand((await client.orgBrand(orgId)) as Record<string, string>)
      try {
        setWebhook(orgWebhookToForm(await client.orgWebhook(orgId)))
      } catch {
        setWebhook(emptyOrgWebhookForm())
      }
    })()
  }, [orgId])

  async function searchDir() {
    if (!orgId) return
    setDirectory(await client.directory(orgId, directoryQ))
  }

  async function saveBrand(e: React.FormEvent) {
    e.preventDefault()
    if (!orgId) return
    await client.setOrgBrand(orgId, brand)
  }

  async function saveWebhook(e: React.FormEvent) {
    e.preventDefault()
    if (!orgId) return
    await client.setOrgWebhook(orgId, webhook.url, webhook.secret)
    alert('Webhook enregistré')
  }

  async function importCsv(file: File) {
    if (!orgId) return
    const n = await client.importCardsCsv(orgId, file)
    alert(`${n} fiches créées`)
  }

  if (!user) return <Navigate to="/app/login" replace />

  return (
    <div className="mx-auto max-w-5xl space-y-8 px-4 py-8">
      <header className="flex flex-wrap items-center justify-between gap-4">
        <h1 className="text-2xl font-bold">Organisation — Phase 2</h1>
        <Link to="/app" className="text-sm text-sky-700">← Tableau de bord</Link>
      </header>
      <label className="text-sm">
        Organisation
        <select className="ml-2 rounded border px-2 py-1" value={orgId} onChange={(e) => setOrgId(e.target.value)}>
          {orgs.map((o) => (
            <option key={o.id} value={o.id}>{o.name}</option>
          ))}
        </select>
      </label>

      {analytics && (
        <section className="grid grid-cols-2 gap-4 md:grid-cols-4">
          {[
            ['Vues', analytics.views],
            ['vCard', analytics.vcard_saves],
            ['Wallet', analytics.wallet_saves],
            ['Leads', analytics.leads],
          ].map(([k, v]) => (
            <div key={String(k)} className="rounded border p-4 text-center">
              <p className="text-2xl font-bold">{v}</p>
              <p className="text-sm text-zinc-600">{k}</p>
            </div>
          ))}
        </section>
      )}

      <section>
        <h2 className="text-lg font-semibold">Carnet de contacts</h2>
        <a className="text-sm text-sky-700" href={`/api/orgs/${orgId}/contacts/export.csv`}>Exporter CSV</a>
        <ul className="mt-2 space-y-2 text-sm">
          {contacts.map((c) => {
            const row = c as { id: string; data?: Record<string, string>; notes?: string }
            const name = `${row.data?.firstname ?? ''} ${row.data?.lastname ?? ''}`.trim()
            return (
              <li key={row.id} className="rounded border p-2">
                <strong>{name || row.id}</strong> — {row.data?.email}
                {row.notes && <p className="text-zinc-600">{row.notes}</p>}
              </li>
            )
          })}
        </ul>
      </section>

      <section>
        <h2 className="text-lg font-semibold">Annuaire interne</h2>
        <div className="flex gap-2">
          <input className="rounded border px-2 py-1 text-sm" value={directoryQ} onChange={(e) => setDirectoryQ(e.target.value)} placeholder="Rechercher…" />
          <button type="button" className="rounded bg-zinc-800 px-3 py-1 text-sm text-white" onClick={() => void searchDir()}>Chercher</button>
        </div>
        <ul className="mt-2 text-sm">
          {directory.map((c) => {
            const card = c as { public_id: string; data?: Record<string, string> }
            const label = `${card.data?.firstname ?? ''} ${card.data?.lastname ?? ''}`.trim()
            return (
              <li key={card.public_id}>
                <Link to={`/${card.public_id}/`}>{label || card.public_id}</Link>
              </li>
            )
          })}
        </ul>
      </section>

      <form className="space-y-2 rounded border p-4" onSubmit={saveBrand}>
        <h2 className="text-lg font-semibold">Marque d&apos;entreprise</h2>
        {['color1', 'color2', 'font_family', 'legal_footer', 'logo_url'].map((k) => (
          <label key={k} className="block text-sm">
            {k}
            <input className="mt-1 w-full rounded border px-2 py-1" value={brand[k] ?? ''} onChange={(e) => setBrand({ ...brand, [k]: e.target.value })} />
          </label>
        ))}
        <button type="submit" className="rounded bg-sky-600 px-4 py-2 text-sm text-white">Enregistrer la marque</button>
      </form>

      <form className="space-y-2 rounded border p-4" onSubmit={saveWebhook}>
        <h2 className="text-lg font-semibold">Webhook (HMAC)</h2>
        <input className="w-full rounded border px-2 py-1 text-sm" placeholder="URL" value={webhook.url} onChange={(e) => setWebhook({ ...webhook, url: e.target.value })} />
        <input
          className="w-full rounded border px-2 py-1 text-sm"
          placeholder={webhook.secretConfigured ? 'Nouveau secret (obligatoire à chaque enregistrement)' : 'Secret'}
          value={webhook.secret}
          onChange={(e) => setWebhook({ ...webhook, secret: e.target.value })}
        />
        <button type="submit" className="rounded bg-sky-600 px-4 py-2 text-sm text-white">Enregistrer</button>
      </form>

      <section>
        <h2 className="text-lg font-semibold">Import CSV en masse</h2>
        <p className="text-xs text-zinc-600">Colonnes : firstname, lastname, email, job, company, phone</p>
        <input type="file" accept=".csv" onChange={(e) => e.target.files?.[0] && void importCsv(e.target.files[0])} />
      </section>
    </div>
  )
}