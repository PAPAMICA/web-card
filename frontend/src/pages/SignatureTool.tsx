import { useEffect, useMemo, useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { buildSignatureHtml, cardToSignatureData, type SignatureTemplate } from '../lib/signature'
import { client } from '../api/client'

export function SignatureTool() {
  const [params] = useSearchParams()
  const [cardData, setCardData] = useState<Record<string, unknown>>({
    firstname: 'Alex',
    lastname: 'Dupont',
    job: 'Directeur',
    company: 'WebCard',
    email: 'alex@example.com',
    numbers_mobile: '+33 6 00 00 00 00',
    website: 'https://web-card.fr',
  })
  const [template, setTemplate] = useState<SignatureTemplate>('compact')
  const [color, setColor] = useState('#0288d1')
  const [cardUrl, setCardUrl] = useState('https://web-card.fr/')
  const [photoUrl, setPhotoUrl] = useState('')
  const [loading, setLoading] = useState(false)

  useEffect(() => {
    const id = params.get('card')
    if (!id) return
    setLoading(true)
    void client.publicCard(id).then((payload) => {
      setCardData(cardToSignatureData(payload))
      const origin = window.location.origin
      setCardUrl(`${origin}/${id}/`)
      const avatar = String(payload.avatar ?? '')
      if (avatar.startsWith('/')) setPhotoUrl(origin + avatar)
    }).finally(() => setLoading(false))
  }, [params])

  const html = useMemo(
    () => buildSignatureHtml(cardData, { template, color, cardUrl, photoUrl: photoUrl || undefined }),
    [cardData, template, color, cardUrl, photoUrl],
  )

  const [previewSrc, setPreviewSrc] = useState('')

  useEffect(() => {
    let cancelled = false
    void fetch('/api/tools/signature-preview', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ html }),
    })
      .then((r) => r.blob())
      .then((blob) => {
        if (cancelled) return
        const url = URL.createObjectURL(blob)
        setPreviewSrc((prev) => {
          if (prev) URL.revokeObjectURL(prev)
          return url
        })
      })
      .catch(() => {
        if (!cancelled) setPreviewSrc('')
      })
    return () => {
      cancelled = true
    }
  }, [html])

  return (
    <div className="mx-auto max-w-3xl px-4 py-8">
      <Link to="/" className="text-sm text-sky-700">← Accueil</Link>
      <h1 className="mt-4 text-2xl font-bold">Signature e-mail</h1>
      {loading && <p className="text-sm text-zinc-500">Chargement de la fiche…</p>}
      <label className="mt-4 block text-sm">Modèle
        <select className="ml-2 rounded border px-2 py-1" value={template} onChange={(e) => setTemplate(e.target.value as SignatureTemplate)}>
          <option value="compact">Compact (barre latérale)</option>
          <option value="wide">Large (photo + texte)</option>
          <option value="stacked">Empilé (bannière optionnelle)</option>
        </select>
      </label>
      <label className="mt-4 block text-sm">Couleur accent
        <input type="color" value={color} onChange={(e) => setColor(e.target.value)} />
      </label>
      <label className="mt-4 block text-sm">Lien carte web
        <input className="mt-1 w-full rounded border px-2 py-1" value={cardUrl} onChange={(e) => setCardUrl(e.target.value)} />
      </label>
      <iframe className="mt-6 h-64 w-full rounded border bg-white" title="Aperçu signature" sandbox="" src={previewSrc || undefined} />
      <SignatureActions html={html} />
    </div>
  )
}

function SignatureActions({ html }: { html: string }) {
  return (
    <div className="mt-4 flex gap-2">
      <button type="button" className="rounded bg-sky-600 px-4 py-2 text-white" onClick={() => void navigator.clipboard.writeText(html)}>
        Copier HTML
      </button>
      <button
        type="button"
        className="rounded border px-4 py-2"
        onClick={() => {
          const blob = new Blob([html], { type: 'text/html' })
          const a = document.createElement('a')
          a.href = URL.createObjectURL(blob)
          a.download = 'signature.html'
          a.click()
        }}
      >
        Télécharger .html
      </button>
    </div>
  )
}