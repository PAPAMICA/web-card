import { useState, type FormEvent } from 'react'

type Props = { publicId: string }

const consent =
  "J'accepte que mes coordonnées soient transmises au titulaire de la carte (version 2025-12-06-v1)."

export function LeadCaptureForm({ publicId }: Props) {
  const [sent, setSent] = useState(false)
  const [err, setErr] = useState('')

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    setErr('')
    const fd = new FormData(e.currentTarget)
    const consentAccept = fd.get('consent') === 'on'
    const payload = {
      firstname: String(fd.get('firstname') ?? ''),
      lastname: String(fd.get('lastname') ?? ''),
      email: String(fd.get('email') ?? ''),
      phone: String(fd.get('phone') ?? ''),
    }
    const res = await fetch(`/api/public/cards/${publicId}/leads`, {
      method: 'POST',
      credentials: 'include',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ payload, consent_text: consent, consent_accept: consentAccept }),
    })
    if (!res.ok) {
      setErr('Envoi impossible — vérifiez le consentement.')
      return
    }
    setSent(true)
  }

  if (sent) {
    return <p className="mt-6 rounded border border-green-200 bg-green-50 p-4 text-sm">Merci, vos coordonnées ont été partagées.</p>
  }

  return (
    <form className="mt-8 space-y-3 rounded border bg-white p-4 shadow-sm" onSubmit={submit}>
      <h3 className="text-lg font-semibold">Partager mes coordonnées</h3>
      <div className="grid gap-2 sm:grid-cols-2">
        <input className="rounded border px-2 py-1 text-sm" name="firstname" placeholder="Prénom" required />
        <input className="rounded border px-2 py-1 text-sm" name="lastname" placeholder="Nom" required />
      </div>
      <input className="w-full rounded border px-2 py-1 text-sm" name="email" type="email" placeholder="Email" required />
      <input className="w-full rounded border px-2 py-1 text-sm" name="phone" placeholder="Téléphone" />
      <label className="flex gap-2 text-xs text-zinc-600">
        <input name="consent" type="checkbox" required />
        <span>{consent}</span>
      </label>
      {err && <p className="text-sm text-red-600">{err}</p>}
      <button type="submit" className="rounded bg-sky-600 px-4 py-2 text-sm text-white">
        Envoyer
      </button>
    </form>
  )
}