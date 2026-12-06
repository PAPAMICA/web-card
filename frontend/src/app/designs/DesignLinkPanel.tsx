import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router-dom'
import { IconLink, IconPalette } from '../../components/icons'
import { Badge, Button, Panel, useErrorMessage, useToast } from '../../components/ui'
import { api } from '../../lib/api'
import type { Card } from '../../lib/types'
import type { Draft } from '../CardWorkspace'
import { ApplyDesignModal } from './ApplyDesignModal'

const DESIGN_KEYS = ['theme', 'color_mode', 'color1', 'color2', 'accent_color', 'font_family'] as const

/** Shows whether the card follows a shared design or keeps its own, with the related actions. */
export function DesignLinkPanel({ card, draft, onCardChange }: { card: Card; draft: Draft; onCardChange: (c: Card) => void }) {
  const { t } = useTranslation()
  const toast = useToast()
  const errMsg = useErrorMessage()
  const [open, setOpen] = useState(false)
  const changed = DESIGN_KEYS.some((k) => (draft[k] ?? '') !== (card[k] ?? ''))
  const linked = Boolean(card.design_id)

  async function unlink() {
    try {
      onCardChange(await api.post<Card>(`/cards/${card.id}/design/unlink`))
      toast(t('designs.unlinked'))
    } catch (e) {
      toast(errMsg(e), 'danger')
    }
  }

  async function reload() {
    try {
      onCardChange(await api.get<Card>(`/cards/${card.id}`))
    } catch {
      /* the next load refreshes it */
    }
  }

  return (
    <Panel
      title={
        <span className="flex flex-wrap items-center gap-2">
          {t('designs.cardDesign')}
          {linked ? (
            <Badge tone="brand">
              <IconLink size={12} /> {t('designs.linkedTo', { name: card.design_name })}
            </Badge>
          ) : (
            <Badge>{t('designs.independent')}</Badge>
          )}
        </span>
      }
      description={linked ? (changed ? t('designs.willUnlink') : t('designs.linkedHint')) : t('designs.independentHint')}
      actions={
        <Link to="/app/designs" className="text-sm font-medium text-brand-700 hover:underline">
          {t('designs.manage')}
        </Link>
      }
    >
      <div className="flex flex-wrap gap-2">
        {linked && (
          <Button variant="secondary" size="sm" onClick={unlink}>
            {t('designs.unlink')}
          </Button>
        )}
        <Button size="sm" onClick={() => setOpen(true)} disabled={changed} title={changed ? t('designs.saveFirst') : undefined}>
          <IconPalette size={16} />
          {t('designs.shareToCards')}
        </Button>
      </div>
      {changed && <p className="mt-2 text-xs text-muted">{t('designs.saveFirst')}</p>}
      {open && <ApplyDesignModal open={open} onClose={() => setOpen(false)} source={card} onDone={() => void reload()} />}
    </Panel>
  )
}
