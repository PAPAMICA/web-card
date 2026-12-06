import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useId,
  useRef,
  useState,
  type AnchorHTMLAttributes,
  type ButtonHTMLAttributes,
  type InputHTMLAttributes,
  type ReactNode,
  type SelectHTMLAttributes,
  type TextareaHTMLAttributes,
} from 'react'
import { Link, type LinkProps } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import { ApiError } from '../lib/api'
import { copyText } from '../lib/hooks'
import { IconCheck, IconCopy, IconX } from './icons'

export function cx(...c: (string | false | null | undefined)[]): string {
  return c.filter(Boolean).join(' ')
}

type Variant = 'primary' | 'secondary' | 'ghost' | 'danger' | 'subtle'
type Size = 'sm' | 'md' | 'lg'

function btnClass(variant: Variant = 'primary', size: Size = 'md', extra?: string) {
  return cx('btn', `btn-${variant}`, `btn-${size}`, extra)
}

export function Button({
  variant,
  size,
  loading,
  className,
  children,
  type = 'button',
  ...rest
}: ButtonHTMLAttributes<HTMLButtonElement> & { variant?: Variant; size?: Size; loading?: boolean }) {
  return (
    <button type={type} className={btnClass(variant, size, className)} disabled={loading || rest.disabled} {...rest}>
      {loading && <Spinner small />}
      {children}
    </button>
  )
}

export function LinkButton({ variant, size, className, ...rest }: LinkProps & { variant?: Variant; size?: Size }) {
  return <Link className={btnClass(variant, size, className)} {...rest} />
}

export function AButton({
  variant,
  size,
  className,
  ...rest
}: AnchorHTMLAttributes<HTMLAnchorElement> & { variant?: Variant; size?: Size }) {
  return <a className={btnClass(variant, size, className)} {...rest} />
}

export function Spinner({ small }: { small?: boolean }) {
  return <span className={cx('spinner', small && 'spinner-sm')} role="status" aria-label="…" />
}

export function Field({
  label,
  hint,
  error,
  children,
  className,
  htmlFor,
}: {
  label?: ReactNode
  hint?: ReactNode
  error?: ReactNode
  children: ReactNode
  className?: string
  htmlFor?: string
}) {
  return (
    <div className={cx('field', className)}>
      {label && (
        <label className="field-label" htmlFor={htmlFor}>
          {label}
        </label>
      )}
      {children}
      {error ? <p className="field-error">{error}</p> : hint ? <p className="field-hint">{hint}</p> : null}
    </div>
  )
}

export function Input({ label, hint, error, className, id, ...rest }: InputHTMLAttributes<HTMLInputElement> & { label?: ReactNode; hint?: ReactNode; error?: ReactNode }) {
  const auto = useId()
  const iid = id ?? auto
  const input = <input id={iid} className={cx('input', error ? 'input-invalid' : undefined, !label ? className : undefined)} {...rest} />
  if (!label && !hint && !error) return input
  return (
    <Field label={label} hint={hint} error={error} htmlFor={iid} className={className}>
      {input}
    </Field>
  )
}

export function Textarea({ label, hint, className, id, ...rest }: TextareaHTMLAttributes<HTMLTextAreaElement> & { label?: ReactNode; hint?: ReactNode }) {
  const auto = useId()
  const iid = id ?? auto
  const el = <textarea id={iid} className={cx('input textarea', !label ? className : undefined)} {...rest} />
  if (!label && !hint) return el
  return (
    <Field label={label} hint={hint} htmlFor={iid} className={className}>
      {el}
    </Field>
  )
}

export function Select({
  label,
  hint,
  className,
  options,
  id,
  ...rest
}: SelectHTMLAttributes<HTMLSelectElement> & { label?: ReactNode; hint?: ReactNode; options: { value: string; label: string }[] }) {
  const auto = useId()
  const iid = id ?? auto
  const el = (
    <select id={iid} className={cx('input select', !label ? className : undefined)} {...rest}>
      {options.map((o) => (
        <option key={o.value} value={o.value}>
          {o.label}
        </option>
      ))}
    </select>
  )
  if (!label && !hint) return el
  return (
    <Field label={label} hint={hint} htmlFor={iid} className={className}>
      {el}
    </Field>
  )
}

export function Toggle({
  checked,
  onChange,
  label,
  hint,
  disabled,
}: {
  checked: boolean
  onChange: (v: boolean) => void
  label: ReactNode
  hint?: ReactNode
  disabled?: boolean
}) {
  const id = useId()
  return (
    <div className="toggle-row">
      <div className="min-w-0">
        <label htmlFor={id} className="toggle-label">
          {label}
        </label>
        {hint && <p className="field-hint">{hint}</p>}
      </div>
      <button
        id={id}
        type="button"
        role="switch"
        aria-checked={checked}
        disabled={disabled}
        className={cx('switch', checked && 'switch-on')}
        onClick={() => onChange(!checked)}
      >
        <span className="switch-thumb" />
      </button>
    </div>
  )
}

export function ColorField({
  label,
  value,
  onChange,
  disabled,
  error,
}: {
  label: ReactNode
  value: string
  onChange: (v: string) => void
  disabled?: boolean
  error?: ReactNode
}) {
  const id = useId()
  const [text, setText] = useState(value)
  useEffect(() => setText(value), [value])
  return (
    <Field label={label} htmlFor={id} error={error}>
      <div className="color-field">
        <input type="color" aria-label={typeof label === 'string' ? label : undefined} value={/^#[0-9a-f]{6}$/i.test(value) ? value : '#000000'} disabled={disabled} onChange={(e) => onChange(e.target.value)} className="color-swatch" />
        <input
          id={id}
          className={cx('input font-mono', error ? 'input-invalid' : undefined)}
          value={text}
          disabled={disabled}
          maxLength={7}
          onChange={(e) => {
            const v = e.target.value
            setText(v)
            const h = v.trim()
            if (/^#[0-9a-fA-F]{6}$/.test(h)) onChange(h.toLowerCase())
            else if (/^[0-9a-fA-F]{6}$/.test(h)) onChange('#' + h.toLowerCase())
            else if (/^#[0-9a-fA-F]{3}$/.test(h)) {
              const d = h.slice(1)
              onChange(('#' + d[0] + d[0] + d[1] + d[1] + d[2] + d[2]).toLowerCase())
            }
          }}
        />
      </div>
    </Field>
  )
}

export function Panel({ title, description, actions, children, className }: { title?: ReactNode; description?: ReactNode; actions?: ReactNode; children?: ReactNode; className?: string }) {
  return (
    <section className={cx('panel', className)}>
      {(title || actions) && (
        <header className="panel-header">
          <div className="min-w-0">
            {title && <h2 className="panel-title">{title}</h2>}
            {description && <p className="panel-desc">{description}</p>}
          </div>
          {actions && <div className="flex shrink-0 flex-wrap items-center gap-2">{actions}</div>}
        </header>
      )}
      {children}
    </section>
  )
}

export function PageHeader({ title, description, actions, back }: { title: ReactNode; description?: ReactNode; actions?: ReactNode; back?: ReactNode }) {
  return (
    <div className="page-header">
      <div className="min-w-0">
        {back}
        <h1 className="page-title">{title}</h1>
        {description && <p className="page-desc">{description}</p>}
      </div>
      {actions && <div className="flex flex-wrap items-center gap-2">{actions}</div>}
    </div>
  )
}

export function Badge({ tone = 'neutral', children }: { tone?: 'neutral' | 'success' | 'warning' | 'danger' | 'info' | 'brand'; children: ReactNode }) {
  return <span className={cx('badge', `badge-${tone}`)}>{children}</span>
}

export function EmptyState({ icon, title, description, action }: { icon?: ReactNode; title: ReactNode; description?: ReactNode; action?: ReactNode }) {
  return (
    <div className="empty-state">
      {icon && <div className="empty-icon">{icon}</div>}
      <p className="font-semibold text-ink">{title}</p>
      {description && <p className="max-w-md text-sm text-muted">{description}</p>}
      {action && <div className="mt-2">{action}</div>}
    </div>
  )
}

export function Loading() {
  return (
    <div className="flex justify-center py-16">
      <Spinner />
    </div>
  )
}

export function useErrorMessage() {
  const { t, i18n } = useTranslation()
  return useCallback(
    (e: unknown): string => {
      if (e instanceof ApiError) {
        const key = 'errors.' + e.code
        if (i18n.exists(key)) return t(key)
        if (e.code === 'invalid' && e.message) return e.message
        return t('errors.generic')
      }
      return t('errors.generic')
    },
    [t, i18n],
  )
}

export function ErrorBox({ error, onRetry }: { error: unknown; onRetry?: () => void }) {
  const msg = useErrorMessage()
  const { t } = useTranslation()
  if (!error) return null
  return (
    <div className="alert alert-danger" role="alert">
      <span>{msg(error)}</span>
      {onRetry && (
        <Button variant="ghost" size="sm" onClick={onRetry}>
          {t('common.retry')}
        </Button>
      )}
    </div>
  )
}

export function Alert({ tone = 'info', children }: { tone?: 'info' | 'success' | 'warning' | 'danger'; children: ReactNode }) {
  return <div className={cx('alert', `alert-${tone}`)}>{children}</div>
}

export function Tabs<T extends string>({ value, onChange, items }: { value: T; onChange: (v: T) => void; items: { id: T; label: ReactNode; icon?: ReactNode }[] }) {
  return (
    <div className="tabs" role="tablist">
      {items.map((it) => (
        <button key={it.id} type="button" role="tab" aria-selected={value === it.id} className={cx('tab', value === it.id && 'tab-active')} onClick={() => onChange(it.id)}>
          {it.icon}
          {it.label}
        </button>
      ))}
    </div>
  )
}

export function Segmented<T extends string>({ value, onChange, items, label }: { value: T; onChange: (v: T) => void; items: { id: T; label: ReactNode }[]; label?: string }) {
  return (
    <div className="segmented" role="radiogroup" aria-label={label}>
      {items.map((it) => (
        <button key={it.id} type="button" role="radio" aria-checked={value === it.id} className={cx('segment', value === it.id && 'segment-active')} onClick={() => onChange(it.id)}>
          {it.label}
        </button>
      ))}
    </div>
  )
}

export function Modal({ open, onClose, title, children, footer, wide }: { open: boolean; onClose: () => void; title: ReactNode; children: ReactNode; footer?: ReactNode; wide?: boolean }) {
  const ref = useRef<HTMLDialogElement>(null)
  const { t } = useTranslation()
  useEffect(() => {
    const d = ref.current
    if (!d) return
    if (open && !d.open) d.showModal()
    if (!open && d.open) d.close()
  }, [open])
  return (
    <dialog ref={ref} className={cx('modal', wide && 'modal-wide')} onClose={onClose} onCancel={onClose}>
      {open && (
        <div className="modal-inner">
          <header className="modal-header">
            <h2 className="text-lg font-semibold">{title}</h2>
            <button type="button" className="icon-btn" onClick={onClose} aria-label={t('common.close')}>
              <IconX />
            </button>
          </header>
          <div className="modal-body">{children}</div>
          {footer && <footer className="modal-footer">{footer}</footer>}
        </div>
      )}
    </dialog>
  )
}

type ConfirmOpts = { title: string; message?: string; confirm?: string; danger?: boolean }
const ConfirmCtx = createContext<(o: ConfirmOpts) => Promise<boolean>>(async () => false)

export function ConfirmProvider({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const [state, setState] = useState<(ConfirmOpts & { resolve: (v: boolean) => void }) | null>(null)
  const ask = useCallback((o: ConfirmOpts) => new Promise<boolean>((resolve) => setState({ ...o, resolve })), [])
  const close = (v: boolean) => {
    state?.resolve(v)
    setState(null)
  }
  return (
    <ConfirmCtx.Provider value={ask}>
      {children}
      <Modal
        open={state !== null}
        onClose={() => close(false)}
        title={state?.title ?? ''}
        footer={
          <>
            <Button variant="secondary" onClick={() => close(false)}>
              {t('common.cancel')}
            </Button>
            <Button variant={state?.danger ? 'danger' : 'primary'} onClick={() => close(true)}>
              {state?.confirm ?? t('common.confirm')}
            </Button>
          </>
        }
      >
        {state?.message && <p className="text-sm text-muted">{state.message}</p>}
      </Modal>
    </ConfirmCtx.Provider>
  )
}

export const useConfirm = () => useContext(ConfirmCtx)

type Toast = { id: number; tone: 'success' | 'danger' | 'info'; text: string }
const ToastCtx = createContext<(text: string, tone?: Toast['tone']) => void>(() => {})

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])
  const push = useCallback((text: string, tone: Toast['tone'] = 'success') => {
    const id = Date.now() + Math.random()
    setToasts((l) => [...l, { id, tone, text }])
    window.setTimeout(() => setToasts((l) => l.filter((x) => x.id !== id)), 4000)
  }, [])
  return (
    <ToastCtx.Provider value={push}>
      {children}
      <div className="toasts" aria-live="polite">
        {toasts.map((x) => (
          <div key={x.id} className={cx('toast', `toast-${x.tone}`)}>
            {x.tone === 'success' ? <IconCheck size={18} /> : null}
            <span>{x.text}</span>
          </div>
        ))}
      </div>
    </ToastCtx.Provider>
  )
}

export const useToast = () => useContext(ToastCtx)

export function CopyButton({ text, label, variant = 'secondary', size = 'sm' }: { text: string; label?: string; variant?: Variant; size?: Size }) {
  const { t } = useTranslation()
  const [done, setDone] = useState(false)
  return (
    <Button
      variant={variant}
      size={size}
      onClick={async () => {
        if (await copyText(text)) {
          setDone(true)
          window.setTimeout(() => setDone(false), 1800)
        }
      }}
    >
      {done ? <IconCheck size={16} /> : <IconCopy size={16} />}
      {done ? t('common.copied') : (label ?? t('common.copy'))}
    </Button>
  )
}

export function CopyField({ label, value, multiline, breakAll }: { label?: ReactNode; value: string; multiline?: boolean; breakAll?: boolean }) {
  const id = useId()
  const mono = cx('input font-mono text-xs', breakAll && 'url-copy')
  return (
    <Field label={label} htmlFor={id}>
      <div className="flex items-start gap-2">
        {multiline ? (
          <textarea id={id} className={cx(mono, 'textarea')} readOnly value={value} rows={3} onFocus={(e) => e.currentTarget.select()} />
        ) : (
          <input id={id} className={mono} readOnly value={value} onFocus={(e) => e.currentTarget.select()} />
        )}
        <CopyButton text={value} />
      </div>
    </Field>
  )
}

export function Sparkline({ values, width = 72, height = 28 }: { values: number[]; width?: number; height?: number }) {
  if (values.length < 2) return null
  const w = width
  const h = height
  const step = w / (values.length - 1)
  const coords = values.map((v, i) => `${(i * step).toFixed(1)},${(h - 1 - v * (h - 2)).toFixed(1)}`)
  return (
    <svg className="sparkline" width={w} height={h} viewBox={`0 0 ${w} ${h}`} aria-hidden focusable="false">
      <polyline className="sparkline-line" points={coords.join(' ')} />
    </svg>
  )
}

export function StatCard({
  label,
  value,
  hint,
  icon,
  trend,
  sparkline,
}: {
  label: ReactNode
  value: ReactNode
  hint?: ReactNode
  icon?: ReactNode
  trend?: ReactNode
  sparkline?: number[]
}) {
  return (
    <div className="stat">
      <div className="flex items-start justify-between gap-2">
        <span className="text-sm text-muted">{label}</span>
        <div className="flex shrink-0 items-center gap-2">
          {sparkline && sparkline.length > 0 ? <Sparkline values={sparkline} /> : null}
          {icon && <span className="stat-icon">{icon}</span>}
        </div>
      </div>
      <div className="mt-2 text-2xl font-semibold tracking-tight text-ink tabular-nums">{value}</div>
      {(trend || hint) && (
        <div className="mt-1 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs">
          {trend}
          {hint && <span className="text-muted">{hint}</span>}
        </div>
      )}
    </div>
  )
}

export function Table({ children }: { children: ReactNode }) {
  return (
    <div className="table-wrap">
      <table className="table">{children}</table>
    </div>
  )
}

export function FileButton({ accept, onFile, children, variant = 'secondary', size = 'sm', loading }: { accept: string; onFile: (f: File) => void; children: ReactNode; variant?: Variant; size?: Size; loading?: boolean }) {
  const ref = useRef<HTMLInputElement>(null)
  return (
    <>
      <input
        ref={ref}
        type="file"
        accept={accept}
        className="sr-only"
        tabIndex={-1}
        onChange={(e) => {
          const f = e.target.files?.[0]
          if (f) onFile(f)
          e.target.value = ''
        }}
      />
      <Button variant={variant} size={size} loading={loading} onClick={() => ref.current?.click()}>
        {children}
      </Button>
    </>
  )
}
