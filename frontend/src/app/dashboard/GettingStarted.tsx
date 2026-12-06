import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { IconCheck, IconImage, IconLink, IconQr, IconSignature, IconUser } from '../../components/icons'
import { displayName } from '../../lib/card'
import type { Card } from '../../lib/types'
import { STEP_IDS, stepsDone, type StepId } from './logic'

const ICONS = { photo: IconUser, logo: IconImage, link: IconLink, signature: IconSignature, qr: IconQr } as const
const TARGET: Record<StepId, string> = { photo: '', logo: '', link: '/settings', signature: '/signature', qr: '/share' }
const VISIT_STEPS: StepId[] = ['signature', 'qr']

const storageKey = (cardId: string) => `webcard.dash.steps.${cardId}`

function readVisited(cardId: string): StepId[] {
  try {
    const v = JSON.parse(localStorage.getItem(storageKey(cardId)) ?? '[]') as unknown
    return Array.isArray(v) ? (v.filter((x) => typeof x === 'string') as StepId[]) : []
  } catch {
    return []
  }
}

const R = 15
const C = 2 * Math.PI * R

export function GettingStarted({ card }: { card: Card }) {
  const { t } = useTranslation()
  const [visited, setVisited] = useState<StepId[]>(() => readVisited(card.id))
  const [prevId, setPrevId] = useState(card.id)
  if (prevId !== card.id) {
    setPrevId(card.id)
    setVisited(readVisited(card.id))
  }
  const done = stepsDone(card, visited)
  const count = STEP_IDS.filter((id) => done[id]).length
  if (count === STEP_IDS.length) return null

  function markVisited(id: StepId) {
    if (!VISIT_STEPS.includes(id) || visited.includes(id)) return
    const next = [...visited, id]
    setVisited(next)
    try {
      localStorage.setItem(storageKey(card.id), JSON.stringify(next))
    } catch {
      /* storage unavailable: progress simply isn't remembered */
    }
  }

  return (
    <section className="dash-panel dash-gs">
      <header className="dash-gs-head">
        <div className="min-w-0">
          <h2 className="dash-panel-title">{t('dashboard.checklist.title')}</h2>
          <p className="dash-panel-desc">{t('dashboard.checklist.desc', { card: displayName(card.data) || card.label || card.public_id })}</p>
        </div>
        <div className="dash-gs-ring" role="img" aria-label={t('dashboard.checklist.progressAria', { done: count, total: STEP_IDS.length })}>
          <svg viewBox="0 0 36 36" aria-hidden="true">
            <circle cx="18" cy="18" r={R} className="dash-gs-ring-track" />
            <circle cx="18" cy="18" r={R} className="dash-gs-ring-value" strokeDasharray={`${((count / STEP_IDS.length) * C).toFixed(2)} ${C.toFixed(2)}`} />
          </svg>
          <span aria-hidden="true">{t('dashboard.checklist.progress', { done: count, total: STEP_IDS.length })}</span>
        </div>
      </header>
      <ol className="dash-gs-list">
        {STEP_IDS.map((id) => {
          const Icon = ICONS[id]
          return (
            <li key={id}>
              <Link to={`/app/cards/${card.id}${TARGET[id]}`} className={done[id] ? 'dash-gs-item dash-gs-item-done' : 'dash-gs-item'} onClick={() => markVisited(id)}>
                <span className="dash-gs-check" aria-hidden="true">
                  {done[id] ? <IconCheck size={14} /> : <Icon size={14} />}
                </span>
                <span className="min-w-0 flex-1">
                  <span className="dash-gs-title">{t('dashboard.checklist.items.' + id + '.title')}</span>
                  <span className="dash-gs-desc">{t('dashboard.checklist.items.' + id + '.desc')}</span>
                </span>
                {done[id] && <span className="sr-only">{t('dashboard.checklist.done')}</span>}
              </Link>
            </li>
          )
        })}
      </ol>
    </section>
  )
}
