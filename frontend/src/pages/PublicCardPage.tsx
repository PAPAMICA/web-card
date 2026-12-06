import { useEffect } from 'react'
import { useParams, useSearchParams } from 'react-router-dom'
import { CardView } from '../card/CardView'
import { Loading } from '../components/ui'
import { api, qs } from '../lib/api'
import { displayName } from '../lib/card'
import { useAsync } from '../lib/hooks'
import type { PublicCard } from '../lib/types'
import { NotFound } from '../site/NotFound'

export function PublicCardPage({ embed = false }: { embed?: boolean }) {
  const { publicId, slug } = useParams()
  const [params] = useSearchParams()
  const ref = slug ?? publicId ?? ''
  const src = params.get('src') ?? (embed ? 'embed' : '')
  const { data, error, loading } = useAsync(() => api.get<PublicCard>(`/public/cards/${encodeURIComponent(ref)}${qs({ src })}`), [ref])

  useEffect(() => {
    if (data) document.title = (displayName(data.data) || 'WebCard') + ' · WebCard'
  }, [data])

  useEffect(() => {
    document.body.classList.add('wc-public-body')
    return () => document.body.classList.remove('wc-public-body')
  }, [])

  if (loading) return <Loading />
  if (error || !data) return <NotFound />
  if (data.theme === 'legacy') return <CardView card={data} />
  return (
    <div className="wc-page min-h-screen px-3 py-6 sm:py-10">
      <CardView card={data} />
    </div>
  )
}
