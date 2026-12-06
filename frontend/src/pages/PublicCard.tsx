import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { ClassicCard } from '../components/ClassicCard'
import { CardPreview } from '../components/CardPreview'
import { WalletButtons } from '../components/WalletButtons'
import { LeadCaptureForm } from '../components/LeadCaptureForm'
import { fontClass } from '../lib/fonts'
import { client } from '../api/client'

const uuidRe = /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/

export function PublicCard() {
  const { publicId, slug } = useParams()
  const key = slug ?? publicId
  const [payload, setPayload] = useState<Record<string, unknown> | null>(null)
  const [error, setError] = useState('')
  const resolvedPublicId = String(payload?.public_id ?? publicId ?? '')

  useEffect(() => {
    if (!key) {
      setError('Identifiant invalide')
      return
    }
    const load = slug
      ? client.publicCardBySlug(slug)
      : uuidRe.test(key)
        ? client.publicCard(key)
        : Promise.reject(new Error('id'))
  void load.then(setPayload).catch(() => setError('Fiche introuvable'))
  }, [key, slug])

  if (error) return <p className="p-8">{error}</p>
  if (!payload || !resolvedPublicId) return <p className="p-8">Chargement…</p>

  const theme = String(payload.theme ?? 'legacy')
  const font = fontClass(String(payload.font_family ?? 'system'))
  const videoURL = payload.video_url ? String(payload.video_url) : ''

  const walletBar = (
    <div className="fixed bottom-4 left-0 right-0 z-50 flex justify-center px-4">
      <WalletButtons publicId={resolvedPublicId} />
    </div>
  )

  const video =
    videoURL &&
    (videoURL.includes('youtube.com') || videoURL.includes('youtu.be') ? (
      <div className="mx-auto mt-4 max-w-lg overflow-hidden rounded border">
        <iframe
          className="aspect-video w-full"
          src={videoURL.replace('watch?v=', 'embed/')}
          title="Vidéo de profil"
          loading="lazy"
        />
      </div>
    ) : (
      <video className="mx-auto mt-4 max-w-lg rounded border" controls src={videoURL} />
    ))

  if (theme === 'legacy') {
    return (
      <div className={font}>
        <ClassicCard data={payload} publicId={resolvedPublicId} />
        {video}
        <div className="mx-auto max-w-lg px-4">
          <LeadCaptureForm publicId={resolvedPublicId} />
        </div>
        {walletBar}
      </div>
    )
  }

  const color1 = String(payload.color1 ?? '#0288d1')
  const color2 = String(payload.color2 ?? '#64b5f6')
  const colorMode = String(payload.color_mode ?? 'auto')

  return (
    <div className={`min-h-screen bg-zinc-100 px-4 py-8 ${font}`}>
      <CardPreview
        data={payload}
        color1={color1}
        color2={color2}
        theme={theme}
        colorMode={colorMode}
        publicId={resolvedPublicId}
      />
      {video}
      <div className="mx-auto mt-6 flex max-w-lg flex-wrap gap-3">
        <a className="rounded-full bg-sky-600 px-4 py-2 text-sm text-white" href={`/${resolvedPublicId}/vcard.vcf`}>
          Télécharger vCard
        </a>
        <WalletButtons publicId={resolvedPublicId} />
      </div>
      <ul className="mx-auto max-w-lg">
        <LeadCaptureForm publicId={resolvedPublicId} />
      </ul>
    </div>
  )
}