import { useTranslation } from 'react-i18next'
import { CopyField, ErrorBox, Loading, Panel } from '../../components/ui'
import { api } from '../../lib/api'
import { useAsync } from '../../lib/hooks'
import type { Card, ShareInfo } from '../../lib/types'

export function EmbedTab({ card }: { card: Card }) {
  const { t } = useTranslation()
  const share = useAsync(() => api.get<ShareInfo>(`/cards/${card.id}/share`), [card.id, card.slug])
  if (share.loading && !share.data) return <Loading />
  if (!share.data) return <ErrorBox error={share.error} onRetry={share.reload} />
  const s = share.data
  const live = !card.disabled_at && !card.deleted_at
  return (
    <div className="grid gap-6 lg:grid-cols-[minmax(0,1fr)_420px]">
      <div className="grid content-start gap-4">
        <Panel title={t('embed.iframe')} description={t('embed.iframeHint')}>
          <CopyField value={s.embed_iframe} multiline />
        </Panel>
        <Panel title={t('embed.link')} description={t('embed.linkHint')}>
          <CopyField value={s.embed_link} multiline />
        </Panel>
        <Panel title={t('embed.url')}>
          <CopyField value={s.embed_url} />
        </Panel>
      </div>
      <Panel title={t('editor.preview')}>
        {live ? (
          <div className="embed-preview">
            <iframe src={`/${card.public_id}/embed`} title="WebCard" loading="lazy" />
          </div>
        ) : (
          <p className="text-sm text-muted">{t('share.notLive')}</p>
        )}
      </Panel>
    </div>
  )
}
