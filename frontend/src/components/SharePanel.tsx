import { useEffect, useState } from 'react'

type SharePayload = {
  links: { web: string; email: string; sms: string; whatsapp: string; embed: string }
  widget_iframe: string
  slug?: string
}

export function SharePanel({ cardId }: { cardId: string }) {
  const [data, setData] = useState<SharePayload | null>(null)

  useEffect(() => {
    void fetch(`/api/cards/${cardId}/share`, { credentials: 'include' })
      .then((r) => r.json())
      .then(setData)
      .catch(() => setData(null))
  }, [cardId])

  if (!data) return <p className="text-sm text-zinc-500">Chargement des liens de partage…</p>

  const { links } = data
  const rows = [
    ['Page', links.web],
    ['Email', links.email],
    ['SMS', links.sms],
    ['WhatsApp', links.whatsapp],
    ['Widget (iframe)', data.widget_iframe],
  ] as const

  return (
    <section className="space-y-3 rounded border p-4">
      <h2 className="text-lg font-semibold">Partage</h2>
      <ul className="space-y-2 text-sm">
        {rows.map(([label, value]) => (
          <li key={label}>
            <span className="font-medium">{label} : </span>
            <a className="break-all text-sky-700" href={label === 'Widget (iframe)' ? links.embed : value}>
              {label === 'Widget (iframe)' ? links.embed : value}
            </a>
          </li>
        ))}
      </ul>
      <label className="block text-sm">
        Coller ce code sur votre site
        <textarea className="mt-1 w-full rounded border font-mono text-xs" readOnly rows={3} value={data.widget_iframe} />
      </label>
    </section>
  )
}