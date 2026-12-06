import { Link } from 'react-router-dom'

export function Contact() {
  return (
    <div className="mx-auto max-w-lg px-4 py-16">
      <Link to="/" className="text-sm text-sky-700">← Accueil</Link>
      <h1 className="mt-4 text-2xl font-bold">Contact</h1>
      <p className="mt-4 text-zinc-600">
        WebCard est proposé sur invitation par Genevois Informatique. Écrivez à l&apos;administrateur de votre organisation
        ou utilisez le canal habituel GI pour une démonstration.
      </p>
    </div>
  )
}