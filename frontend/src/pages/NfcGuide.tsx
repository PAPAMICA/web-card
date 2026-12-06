import { Link } from 'react-router-dom'

export function NfcGuide() {
  const sample = typeof window !== 'undefined' ? `${window.location.origin}/card/votre-slug` : 'https://votre-domaine/card/votre-slug'

  return (
    <div className="mx-auto max-w-2xl space-y-4 px-4 py-10">
      <Link to="/app" className="text-sm text-sky-700">← Retour</Link>
      <h1 className="text-2xl font-bold">Programmer une puce NFC</h1>
      <p className="text-zinc-700">
        Utilisez une application d&apos;écriture NFC (NFC Tools, TagWriter, etc.) pour enregistrer une étiquette URL (NDEF) pointant vers votre carte WebCard.
      </p>
      <ol className="list-decimal space-y-2 pl-5 text-sm">
        <li>Créez un <strong>slug</strong> personnalisé dans l&apos;éditeur de fiche.</li>
        <li>Copiez l&apos;URL publique : <code className="rounded bg-zinc-100 px-1">{sample}</code></li>
        <li>Dans l&apos;app NFC, choisissez « Ajouter un enregistrement » → « URL / URI ».</li>
        <li>Scannez la puce vierge puis écrivez l&apos;URL. Verrouillez la puce si l&apos;app le propose.</li>
        <li>Testez avec un téléphone : le scan doit ouvrir la carte dans le navigateur.</li>
      </ol>
      <p className="text-sm text-zinc-600">
        Les puces NTAG213/215/216 conviennent pour une simple URL. Pour le QR brandé, utilisez l&apos;outil QR du tableau de bord.
      </p>
    </div>
  )
}