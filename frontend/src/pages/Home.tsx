import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'

export function Home() {
  const { t, i18n } = useTranslation()
  return (
    <div className="min-h-screen bg-gradient-to-b from-sky-50 to-white">
      <header className="mx-auto flex max-w-5xl items-center justify-between px-4 py-6">
        <span className="text-xl font-bold text-sky-700">WebCard</span>
        <nav className="flex flex-wrap gap-4 text-sm">
          <Link to="/#themes">{t('nav.themes')}</Link>
          <Link to="/qr">{t('nav.qr')}</Link>
          <Link to="/signatures">{t('nav.signatures')}</Link>
          <Link to="/contact">{t('nav.contact')}</Link>
          <Link to="/app/login" className="font-semibold text-sky-700">{t('nav.login')}</Link>
          <button
            type="button"
            className="rounded border border-sky-200 px-2 py-1"
            onClick={() => i18n.changeLanguage(i18n.language === 'fr' ? 'en' : 'fr')}
          >
            {i18n.language === 'fr' ? 'EN' : 'FR'}
          </button>
        </nav>
      </header>
      <main className="mx-auto max-w-5xl px-4 pb-16">
        <section className="py-16 text-center">
          <h1 className="text-4xl font-bold tracking-tight text-zinc-900 md:text-5xl">{t('hero.title')}</h1>
          <p className="mx-auto mt-4 max-w-2xl text-lg text-zinc-600">{t('hero.subtitle')}</p>
          <HeroActions />
        </section>
        <section id="themes" className="mt-12 grid gap-6 md:grid-cols-2">
          <Feature title="Thèmes de carte" text="Legacy, moderne, minimaliste et bold — couleurs et mode clair/sombre." />
          <Feature title="QR personnalisé" text="Formes, dégradés, logo central, export PNG et SVG embarqué." />
          <Feature title="Signatures email" text="Modèles compatibles Outlook, Gmail et Apple Mail." />
          <Feature title="Espace entreprise" text="Organisations, rôles owner/editor, éditeur avec aperçu direct." />
        </section>
        <section className="mt-12 rounded-2xl border bg-white p-6">
          <h2 className="text-lg font-semibold">Démo legacy</h2>
          <p className="mt-2 text-sm text-zinc-600">
            L&apos;ancien site statique est conservé sous{' '}
            <a className="text-sky-700 underline" href="/legacy/">/legacy/</a>.
          </p>
        </section>
      </main>
    </div>
  )
}

function Feature({ title, text }: { title: string; text: string }) {
  return (
    <article className="rounded-2xl border bg-white p-6 shadow-sm">
      <h3 className="font-semibold text-zinc-900">{title}</h3>
      <p className="mt-2 text-sm text-zinc-600">{text}</p>
    </article>
  )
}

function HeroActions() {
  return (
    <div className="mt-8 flex justify-center gap-4">
      <Link to="/app/login" className="rounded-full bg-sky-600 px-6 py-3 text-white hover:bg-sky-700">
        Espace client
      </Link>
      <Link to="/qr" className="rounded-full border border-sky-600 px-6 py-3 text-sky-700">
        Générateur QR
      </Link>
    </div>
  )
}