import { useEffect, useState } from 'react'
import { client } from '../api/client'

export function WalletButtons({ publicId }: { publicId: string }) {
  const [caps, setCaps] = useState<{ apple: boolean; google: boolean } | null>(null)
  const [googleUrl, setGoogleUrl] = useState<string | null>(null)

  useEffect(() => {
    void client.walletCapabilities().then(setCaps)
  }, [])

  useEffect(() => {
    if (!caps?.google) return
    void fetch(`/${publicId}/wallet/google`)
      .then((r) => r.json())
      .then((d: { url?: string }) => setGoogleUrl(d.url ?? null))
      .catch(() => setGoogleUrl(null))
  }, [caps?.google, publicId])

  if (!caps || (!caps.apple && !caps.google)) return null

  return (
    <div className="flex flex-wrap gap-3">
      {caps.apple && (
        <a
          className="rounded-full bg-black px-4 py-2 text-sm text-white"
          href={`/${publicId}/wallet.pkpass`}
        >
          Ajouter à Apple Wallet
        </a>
      )}
      {caps.google && googleUrl && (
        <a
          className="rounded-full bg-white px-4 py-2 text-sm text-zinc-900 shadow border"
          href={googleUrl}
          target="_blank"
          rel="noreferrer"
        >
          Ajouter à Google Wallet
        </a>
      )}
    </div>
  )
}