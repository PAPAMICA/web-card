import type { CSSProperties } from 'react'
import { ClassicCard } from './ClassicCard'

type Props = {
  data: Record<string, unknown>
  color1: string
  color2: string
  theme: string
  colorMode: string
  publicId?: string
}

function str(d: Record<string, unknown>, k: string) {
  return String(d[k] ?? '')
}

export function CardPreview({ data, color1, color2, theme, colorMode, publicId }: Props) {
  const headerStyle: CSSProperties = {
    background: `linear-gradient(135deg, ${color1}, ${color2})`,
  }
  const dark = colorMode === 'dark'
  const wrap = dark ? 'bg-zinc-900 text-zinc-100' : 'bg-white text-zinc-900'

  const avatar = str(data, 'avatar')
  const avatarUrl = avatar.startsWith('/') && publicId ? avatar : avatar

  if (theme === 'minimal') {
    return (
      <div className={`rounded-2xl border p-6 shadow-sm ${wrap}`}>
        <h2 className="text-2xl font-semibold">{str(data, 'firstname')} {str(data, 'lastname')}</h2>
        <p className="text-sm opacity-80">{str(data, 'job')}</p>
        <p className="mt-4 text-sm">{str(data, 'email')}</p>
        <p className="text-sm">{str(data, 'numbers_mobile')}</p>
      </div>
    )
  }

  if (theme === 'bold') {
    return (
      <div className={`overflow-hidden rounded-2xl shadow-lg ${wrap}`}>
        <div className="p-6" style={{ backgroundColor: color1 }}>
          <h2 className="text-3xl font-black text-white">{str(data, 'firstname')} {str(data, 'lastname')}</h2>
          <p className="text-white/90">{str(data, 'company')}</p>
        </div>
        <div className="space-y-2 p-6">
          <p>{str(data, 'job')}</p>
          <p>{str(data, 'email')}</p>
        </div>
      </div>
    )
  }

  if (theme === 'modern') {
    return (
      <div className={`rounded-2xl p-6 shadow-md ${wrap}`}>
        <div className="flex gap-4">
          {avatarUrl && (
            <img src={avatarUrl} alt="" className="h-20 w-20 rounded-full object-cover" />
          )}
          <div>
            <h2 className="text-xl font-bold">{str(data, 'firstname')} {str(data, 'lastname')}</h2>
            <p className="text-sm opacity-75">{str(data, 'job')} · {str(data, 'company')}</p>
          </div>
        </div>
        <div className="mt-6 grid grid-cols-2 gap-2 text-sm">
          <span>{str(data, 'email')}</span>
          <span>{str(data, 'numbers_mobile')}</span>
        </div>
      </div>
    )
  }

  if (theme === 'legacy') {
    const merged = { ...data, color1, color2 }
    return (
      <div className="max-w-md mx-auto">
        <ClassicCard data={merged} publicId={publicId ?? '00000000-0000-0000-0000-000000000000'} preview />
      </div>
    )
  }

  return (
    <div className={`overflow-hidden rounded-2xl shadow-lg ${wrap}`}>
      <div className="p-8 text-center text-white" style={headerStyle}>
        {avatarUrl && <img src={avatarUrl} alt="" className="mx-auto mb-4 h-24 w-24 rounded-full border-4 border-white/40 object-cover" />}
        <h2 className="text-2xl font-semibold">{str(data, 'firstname')} {str(data, 'lastname') || str(data, 'company')}</h2>
        <p className="text-sm opacity-90">{str(data, 'job')}</p>
      </div>
      <div className="space-y-3 p-6 text-sm">
        {(str(data, 'numbers_mobile') || str(data, 'numbers_phone')) && (
          <p>Tél. {str(data, 'numbers_mobile') || str(data, 'numbers_phone')}</p>
        )}
        {str(data, 'email') && <p>{str(data, 'email')}</p>}
        {str(data, 'website') && <p>{str(data, 'website')}</p>}
        {str(data, 'bio') && <p className="opacity-80">{str(data, 'bio')}</p>}
      </div>
    </div>
  )
}