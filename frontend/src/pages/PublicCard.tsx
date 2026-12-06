import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { ClassicCard } from '../components/ClassicCard'
import { CardPreview } from '../components/CardPreview'
import { WalletButtons } from '../components/WalletButtons'
import { client } from '../api/client'

const uuidRe = /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/

export function PublicCard() {
  const { publicId } = useParams()
  const [payload, setPayload] = useState<Record<string, unknown> | null>(null)
  const [error, setError] = useState('')

  useEffect(() => {
    if (!publicId || !uuidRe.test(publicId)) {
      setError('Identifiant invalide')
      return
    }
    void client.publicCard(publicId).then(setPayload).catch(() => setError('Fiche introuvable'))
  }, [publicId])

  if (error) return <p className="p-8">{error}</p>
  if (!payload || !publicId) return <p className="p-8">Chargement…</p>

  const theme = String(payload.theme ?? 'legacy')
  if (theme === 'legacy') {
    return (
      <>
        <ClassicCard data={payload} publicId={publicId} />
        <div className="fixed bottom-4 left-0 right-0 z-50 flex justify-center px-4">
          <WalletButtons publicId={publicId} />
        </div>
      </>
    )
  }

  const color1 = String(payload.color1 ?? '#0288d1')
  const color2 = String(payload.color2 ?? '#64b5f6')
  const colorMode = String(payload.color_mode ?? 'auto')

  return (
    <div className="min-h-screen bg-zinc-100 px-4 py-8">
      <CardPreview
        data={payload}
        color1={color1}
        color2={color2}
        theme={theme}
        colorMode={colorMode}
        publicId={publicId}
      />
      <div className="mx-auto mt-6 flex max-w-lg flex-wrap gap-3">
        <a className="rounded-full bg-sky-600 px-4 py-2 text-sm text-white" href={`/${publicId}/vcard.vcf`}>
          Télécharger vCard
        </a>
        <WalletButtons publicId={publicId} />
      </div>
    </div>
  )
}