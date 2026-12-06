import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { client } from '../api/client'

export function Login() {
  const { t } = useTranslation()
  const [email, setEmail] = useState('')
  const [sent, setSent] = useState(false)
  const [error, setError] = useState('')

  async function onSubmit(e: FormEvent) {
    e.preventDefault()
    setError('')
    try {
      await client.requestMagicLink(email)
      setSent(true)
    } catch (err) {
      setError((err as Error).message)
    }
  }

  return (
    <div className="mx-auto flex min-h-screen max-w-md flex-col justify-center px-4">
      <Link to="/" className="mb-8 text-sm text-sky-700">← WebCard</Link>
      <h1 className="text-2xl font-bold">{t('login.title')}</h1>
      <p className="mt-2 text-sm text-zinc-600">{t('login.hint')}</p>
      {sent ? (
        <p className="mt-6 rounded-lg bg-green-50 p-4 text-sm text-green-800">
          Si un compte existe pour cette adresse, un e-mail vient d&apos;être envoyé.
        </p>
      ) : (
        <form className="mt-6 space-y-4" onSubmit={onSubmit}>
          <label className="block text-sm font-medium">
            {t('login.email')}
            <input
              className="mt-1 w-full rounded-lg border px-3 py-2"
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
            />
          </label>
          {error && <p className="text-sm text-red-600">{error}</p>}
          <button type="submit" className="w-full rounded-lg bg-sky-600 py-2 text-white">
            {t('login.submit')}
          </button>
        </form>
      )}
    </div>
  )
}