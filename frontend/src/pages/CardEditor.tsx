import { useEffect, useState, type FormEvent } from 'react'
import { Link, useParams } from 'react-router-dom'
import { CardPreview } from '../components/CardPreview'
import { ChannelsEditor, parseChannels } from '../components/CardEditorSections'
import { WelcomeEditor } from '../components/CardEditorSections'
import { WalletEditor } from '../components/WalletEditor'
import { parseWallet, type WalletStyle } from '../lib/wallet'
import { SharePanel } from '../components/SharePanel'
import { CARD_FONTS } from '../lib/fonts'
import { client, type ContactCard } from '../api/client'

const fields = [
  'firstname', 'lastname', 'email', 'job', 'company', 'numbers_mobile', 'numbers_phone', 'numbers_fax',
  'website', 'bio', 'venue', 'street', 'street_number', 'state', 'city', 'zip', 'country',
] as const

export function CardEditor() {
  const { cardId } = useParams()
  const [card, setCard] = useState<ContactCard | null>(null)
  const [data, setData] = useState<Record<string, unknown>>({})
  const [wallet, setWallet] = useState<WalletStyle>(parseWallet(null, '#0288d1', '#64b5f6'))

  useEffect(() => {
    if (!cardId) return
    void (async () => {
      try {
        const c = await client.getCard(cardId)
        setCard(c)
        setData(c.data ?? {})
        setWallet(parseWallet(c.wallet, c.color1, c.color2))
      } catch {
        const orgs = await client.orgs()
        for (const o of orgs) {
          const list = await client.cards(o.id)
          const found = list.find((c) => c.id === cardId)
          if (found) {
            setCard(found)
            setData(found.data ?? {})
            setWallet(parseWallet(found.wallet, found.color1, found.color2))
            break
          }
        }
      }
    })()
  }, [cardId])

  function patchData(patch: Record<string, unknown>) {
    setData((prev) => {
      const next = { ...prev, ...patch }
      if (patch.welcome_extra && typeof prev.welcome_extra === 'object') {
        next.welcome_extra = { ...(prev.welcome_extra as object), ...(patch.welcome_extra as object) }
      }
      return next
    })
  }

  async function save(e: FormEvent) {
    e.preventDefault()
    if (!card) return
    const payload = {
      ...data,
      code: { channels: parseChannels(data) },
    }
    const updated = await client.updateCard(card.id, {
      theme: card.theme,
      color_mode: card.color_mode,
      color1: card.color1,
      color2: card.color2,
      data: payload,
      wallet,
      slug: card.slug ?? null,
      profile: card.profile ?? 'professional',
      font_family: card.font_family ?? 'system',
      video_url: card.video_url ?? null,
    })
    setCard(updated)
    setData(updated.data ?? payload)
  }

  async function upload(kind: 'avatar' | 'welcome', file: File) {
    if (!card) return
    const fd = new FormData()
    fd.append('kind', kind)
    fd.append('file', file)
    const res = await fetch(`/api/cards/${card.id}/upload`, { method: 'POST', body: fd, credentials: 'include' })
    if (!res.ok) return
    const { url } = (await res.json()) as { url: string }
    if (kind === 'avatar') patchData({ avatar: url })
    else patchData({ welcome_screen: url })
  }

  if (!card) return <p className="p-8">Chargement…</p>

  return (
    <div className="mx-auto grid max-w-6xl gap-8 px-4 py-8 lg:grid-cols-2">
      <Link to="/app" className="text-sm text-sky-700 lg:col-span-2">← Tableau de bord</Link>
      <form className="space-y-4" onSubmit={save}>
        <h1 className="text-2xl font-bold">Éditeur de fiche</h1>
        <label className="block text-sm">Thème
          <select
            className="mt-1 w-full rounded border px-2 py-1"
            value={card.theme}
            onChange={(e) => setCard({ ...card, theme: e.target.value })}
          >
            <option value="legacy">Classique</option>
            <option value="modern">Moderne</option>
            <option value="minimal">Minimal</option>
            <option value="bold">Bold</option>
          </select>
        </label>
        <label className="block text-sm">Mode couleur
          <select
            className="mt-1 w-full rounded border px-2 py-1"
            value={card.color_mode}
            onChange={(e) => setCard({ ...card, color_mode: e.target.value })}
          >
            <option value="auto">Auto</option>
            <option value="light">Clair</option>
            <option value="dark">Sombre</option>
          </select>
        </label>
        <label className="block text-sm">Profil
          <select
            className="mt-1 w-full rounded border px-2 py-1"
            value={card.profile ?? 'professional'}
            onChange={(e) => setCard({ ...card, profile: e.target.value })}
          >
            <option value="professional">Professionnel</option>
            <option value="personal">Personnel</option>
          </select>
        </label>
        <label className="block text-sm">Slug public (lien personnalisé)
          <input
            className="mt-1 w-full rounded border px-2 py-1 font-mono text-sm"
            value={card.slug ?? ''}
            onChange={(e) => setCard({ ...card, slug: e.target.value || null })}
            placeholder="prenom-nom"
          />
        </label>
        <label className="block text-sm">Police
          <select
            className="mt-1 w-full rounded border px-2 py-1"
            value={card.font_family ?? 'system'}
            onChange={(e) => setCard({ ...card, font_family: e.target.value })}
          >
            {CARD_FONTS.map((f) => (
              <option key={f.id} value={f.id}>{f.label}</option>
            ))}
          </select>
        </label>
        <label className="block text-sm">Vidéo de profil (URL)
          <input
            className="mt-1 w-full rounded border px-2 py-1"
            value={card.video_url ?? ''}
            onChange={(e) => setCard({ ...card, video_url: e.target.value || null })}
            placeholder="https://…"
          />
        </label>
        <ColorPickers card={card} setCard={setCard} />
        <div className="flex flex-wrap gap-4 text-sm">
          <label>Avatar<input type="file" accept="image/*" onChange={(e) => e.target.files?.[0] && void upload('avatar', e.target.files[0])} /></label>
          <label>Écran accueil<input type="file" accept="image/*" onChange={(e) => e.target.files?.[0] && void upload('welcome', e.target.files[0])} /></label>
        </div>
        <WelcomeEditor data={data} onChange={patchData} />
        <WalletEditor
          wallet={wallet}
          color1={card.color1}
          color2={card.color2}
          displayName={`${String(data.firstname ?? '')} ${String(data.lastname ?? '')}`.trim()}
          company={String(data.company ?? '')}
          onChange={setWallet}
        />
        <ChannelsEditor
          data={data}
          onChange={(channels) => patchData({ code: { channels } })}
        />
        {fields.map((f) => (
          <label key={f} className="block text-sm capitalize">
            {f.replaceAll('_', ' ')}
            <input
              className="mt-1 w-full rounded border px-2 py-1"
              value={String(data[f] ?? '')}
              onChange={(e) => patchData({ [f]: e.target.value })}
            />
          </label>
        ))}
        <div className="flex flex-wrap gap-2">
          <button type="submit" className="rounded bg-sky-600 px-4 py-2 text-white">Enregistrer</button>
          <Link className="rounded border px-4 py-2 text-sm" to={`/signatures?card=${card.public_id}`}>Signature</Link>
          <Link className="rounded border px-4 py-2 text-sm" to={`/qr?url=${encodeURIComponent(`/${card.public_id}/`)}`}>QR</Link>
          <Link className="rounded border px-4 py-2 text-sm" to="/app/nfc">NFC</Link>
          <a className="rounded border px-4 py-2 text-sm" href={client.virtualBackgroundUrl(card.id)} download>
            Fond virtuel
          </a>
        </div>
        <SharePanel cardId={card.id} />
      </form>
      <div>
        <h2 className="mb-4 text-lg font-semibold">Aperçu</h2>
        <CardPreview
          data={data}
          color1={card.color1}
          color2={card.color2}
          theme={card.theme}
          colorMode={card.color_mode}
          publicId={card.public_id}
        />
      </div>
    </div>
  )
}

function ColorPickers({ card, setCard }: { card: ContactCard; setCard: (c: ContactCard) => void }) {
  return (
    <div className="flex gap-4">
      <label className="text-sm">Couleur 1
        <input type="color" value={card.color1} onChange={(e) => setCard({ ...card, color1: e.target.value })} />
      </label>
      <label className="text-sm">Couleur 2
        <input type="color" value={card.color2} onChange={(e) => setCard({ ...card, color2: e.target.value })} />
      </label>
    </div>
  )
}