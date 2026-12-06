import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconNfc } from '../../components/icons'
import { Alert, Button, CopyField, ErrorBox, Loading, Panel } from '../../components/ui'
import { api } from '../../lib/api'
import { useAsync } from '../../lib/hooks'
import type { Card, ShareInfo } from '../../lib/types'

type NDEFWriter = { write: (msg: { records: { recordType: string; data: string }[] }) => Promise<void> }
declare global {
  interface Window {
    NDEFReader?: new () => NDEFWriter
  }
}

export function NfcTab({ card }: { card: Card }) {
  const { t } = useTranslation()
  const share = useAsync(() => api.get<ShareInfo>(`/cards/${card.id}/share`), [card.id, card.slug])
  const [state, setState] = useState<'idle' | 'waiting' | 'done' | 'error'>('idle')
  const [err, setErr] = useState('')
  const supported = typeof window.NDEFReader === 'function'

  if (share.loading && !share.data) return <Loading />
  if (!share.data) return <ErrorBox error={share.error} onRetry={share.reload} />
  const url = share.data.nfc_url

  async function write() {
    if (!window.NDEFReader) return
    setState('waiting')
    setErr('')
    try {
      await new window.NDEFReader().write({ records: [{ recordType: 'url', data: url }] })
      setState('done')
    } catch (e) {
      setState('error')
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  return (
    <div className="grid gap-6 lg:grid-cols-2">
      <Panel title={t('nfc.title')} description={t('nfc.hint')}>
        <div className="grid gap-4">
          <CopyField label={t('nfc.url')} value={url} />
          {supported ? (
            <>
              <div>
                <Button onClick={write} loading={state === 'waiting'}>
                  <IconNfc size={16} />
                  {t('nfc.write')}
                </Button>
              </div>
              {state === 'waiting' && <Alert tone="info">{t('nfc.waiting')}</Alert>}
              {state === 'done' && <Alert tone="success">{t('nfc.done')}</Alert>}
              {state === 'error' && <Alert tone="danger">{t('nfc.error', { error: err })}</Alert>}
            </>
          ) : (
            <Alert tone="info">{t('nfc.unsupported')}</Alert>
          )}
        </div>
      </Panel>
      <Panel title={t('nfc.howto')}>
        <ol className="list-decimal space-y-2 pl-5 text-sm">
          {[1, 2, 3, 4].map((n) => (
            <li key={n}>{t('nfc.steps.' + n)}</li>
          ))}
        </ol>
        <p className="mt-4 text-xs text-muted">{t('nfc.tags')}</p>
      </Panel>
    </div>
  )
}
