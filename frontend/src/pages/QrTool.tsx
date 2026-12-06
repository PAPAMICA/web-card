import { useEffect, useRef, useState } from 'react'
import QRCodeStyling from 'qr-code-styling'
import { Link, useSearchParams } from 'react-router-dom'

export function QrTool() {
  const [params] = useSearchParams()
  const ref = useRef<HTMLDivElement>(null)
  const [url, setUrl] = useState(params.get('url') ?? 'https://web-card.fr/')
  const [dots, setDots] = useState<'square' | 'dots' | 'rounded'>('rounded')
  const [color, setColor] = useState('#0288d1')
  const [color2, setColor2] = useState('#64b5f6')
  const [useGradient, setUseGradient] = useState(false)
  const [logoData, setLogoData] = useState<string | undefined>()
  const qrRef = useRef<QRCodeStyling | null>(null)

  useEffect(() => {
    if (!ref.current) return
    const origin = typeof window !== 'undefined' ? window.location.origin : ''
    const target = url.startsWith('/') ? origin + url : url
  const dotsOptions = useGradient
      ? {
          type: dots,
          gradient: {
            type: 'linear' as const,
            rotation: 0,
            colorStops: [
              { offset: 0, color },
              { offset: 1, color: color2 },
            ],
          },
        }
      : { type: dots, color }

    const qr = new QRCodeStyling({
      width: 300,
      height: 300,
      data: target,
      dotsOptions,
      cornersSquareOptions: { type: 'extra-rounded', color: useGradient ? color2 : color },
      cornersDotOptions: { type: 'dot', color },
      backgroundOptions: { color: '#ffffff' },
      qrOptions: { errorCorrectionLevel: logoData ? 'H' : 'M' },
      image: logoData,
      imageOptions: { crossOrigin: 'anonymous', margin: 6, imageSize: 0.35 },
    })
    qrRef.current = qr
    ref.current.innerHTML = ''
    qr.append(ref.current)
  }, [url, dots, color, color2, useGradient, logoData])

  function download(fmt: 'png' | 'svg') {
    void qrRef.current?.download({ extension: fmt, name: 'webcard-qr' })
  }

  function onLogo(file: File | null) {
    if (!file) {
      setLogoData(undefined)
      return
    }
    const reader = new FileReader()
    reader.onload = () => setLogoData(String(reader.result))
    reader.readAsDataURL(file)
  }

  return (
    <div className="mx-auto max-w-3xl px-4 py-8">
      <Link to="/" className="text-sm text-sky-700">← Accueil</Link>
      <h1 className="mt-4 text-2xl font-bold">Générateur QR</h1>
      <label className="mt-6 block text-sm">URL ou fiche
        <input className="mt-1 w-full rounded border px-3 py-2" value={url} onChange={(e) => setUrl(e.target.value)} />
      </label>
      <label className="mt-4 block text-sm">Forme des modules
        <select className="mt-1 rounded border px-2 py-1" value={dots} onChange={(e) => setDots(e.target.value as typeof dots)}>
          <option value="square">Carré</option>
          <option value="dots">Rond</option>
          <option value="rounded">Arrondi</option>
        </select>
      </label>
      <label className="mt-4 flex items-center gap-2 text-sm">
        <input type="checkbox" checked={useGradient} onChange={(e) => setUseGradient(e.target.checked)} />
        Dégradé
      </label>
      <div className="mt-2 flex gap-4">
        <label className="text-sm">Couleur 1<input type="color" value={color} onChange={(e) => setColor(e.target.value)} /></label>
        {useGradient && (
          <label className="text-sm">Couleur 2<input type="color" value={color2} onChange={(e) => setColor2(e.target.value)} /></label>
        )}
      </div>
      <label className="mt-4 block text-sm">Logo central
        <input type="file" accept="image/*" className="mt-1" onChange={(e) => onLogo(e.target.files?.[0] ?? null)} />
      </label>
      <div className="mt-8 flex flex-col items-start gap-4 sm:flex-row">
        <div ref={ref} className="rounded-xl border bg-white p-4" />
        <div className="flex gap-2">
          <button type="button" className="rounded bg-sky-600 px-4 py-2 text-white" onClick={() => download('png')}>PNG</button>
          <button type="button" className="rounded border px-4 py-2" onClick={() => download('svg')}>SVG</button>
        </div>
      </div>
    </div>
  )
}