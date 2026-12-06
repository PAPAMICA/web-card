import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { IconUpload } from '../components/icons'
import { Alert, Button, FileButton, Modal, useErrorMessage } from '../components/ui'
import { api } from '../lib/api'
import { useSite } from '../lib/site'

const SAMPLE = 'prénom;nom;email;mobile;téléphone;poste;société;service;site\nCamille;Rochat;camille@example.ch;+41 79 123 45 67;+41 22 345 67 89;Directrice;Alpes Conseil SA;Ventes;https://example.ch\n'

export function ImportCsvModal({ open, orgId, onClose, onDone }: { open: boolean; orgId: string; onClose: () => void; onDone: () => void }) {
  const { t } = useTranslation()
  const site = useSite()
  const errMsg = useErrorMessage()
  const [busy, setBusy] = useState(false)
  const [result, setResult] = useState<{ created: number; errors: string[] } | null>(null)
  const [error, setError] = useState('')

  async function upload(f: File) {
    setBusy(true)
    setError('')
    setResult(null)
    try {
      const r = await api.upload<{ created: number; errors: string[] }>(`/orgs/${orgId}/cards/import`, f)
      setResult(r)
      onDone()
    } catch (e) {
      setError(errMsg(e))
    } finally {
      setBusy(false)
    }
  }

  const sampleHref = 'data:text/csv;charset=utf-8,' + encodeURIComponent('\ufeff' + SAMPLE)
  return (
    <Modal
      open={open}
      onClose={() => {
        setResult(null)
        onClose()
      }}
      title={t('import.title')}
      footer={
        <Button variant="secondary" onClick={onClose}>
          {t('common.close')}
        </Button>
      }
    >
      <p className="text-sm text-muted">{t('import.text', { max: site?.max_csv_rows ?? 500 })}</p>
      <p className="text-sm">
        <a className="font-medium text-brand-700 underline" href={sampleHref} download="webcard-import.csv">
          {t('import.sample')}
        </a>
      </p>
      <div>
        <FileButton accept=".csv,text/csv" onFile={upload} loading={busy} variant="primary" size="md">
          <IconUpload size={16} />
          {t('import.choose')}
        </FileButton>
      </div>
      {error && <Alert tone="danger">{error}</Alert>}
      {result && (
        <Alert tone={result.errors.length ? 'warning' : 'success'}>
          <div>
            <p className="font-medium">{t('import.created', { count: result.created })}</p>
            {result.errors.length > 0 && (
              <ul className="mt-2 list-disc pl-5 text-xs">
                {result.errors.slice(0, 20).map((e, i) => (
                  <li key={i}>{e}</li>
                ))}
              </ul>
            )}
          </div>
        </Alert>
      )}
    </Modal>
  )
}
