import { CHANNEL_CATALOG, type SocialChannel } from '../lib/channels'

export function parseChannels(data: Record<string, unknown>): SocialChannel[] {
  const code = data.code as { channels?: SocialChannel[] } | undefined
  return code?.channels ?? []
}

export function ChannelsEditor({
  data,
  onChange,
}: {
  data: Record<string, unknown>
  onChange: (channels: SocialChannel[]) => void
}) {
  const active = parseChannels(data)
  const activeNames = new Set(active.map((c) => c.name))

  function toggle(name: string, on: boolean) {
    if (on) {
      const meta = CHANNEL_CATALOG.find((c) => c.name === name)!
      onChange([...active, { ...meta, link: '', label: '' }])
    } else {
      onChange(active.filter((c) => c.name !== name))
    }
  }

  function updateLink(name: string, link: string) {
    onChange(active.map((c) => (c.name === name ? { ...c, link } : c)))
  }

  return (
    <fieldset className="space-y-3 rounded-lg border p-4">
      <legend className="px-1 text-sm font-semibold">Réseaux sociaux</legend>
      <ul className="space-y-2">
        {CHANNEL_CATALOG.map((meta) => {
          const ch = active.find((c) => c.name === meta.name)
          return (
            <li key={meta.name} className="flex flex-wrap items-center gap-2 text-sm">
              <label className="flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={activeNames.has(meta.name)}
                  onChange={(e) => toggle(meta.name, e.target.checked)}
                />
                {meta.name}
              </label>
              {ch && (
                <input
                  className="min-w-[12rem] flex-1 rounded border px-2 py-1"
                  placeholder={meta.input_prefix_label}
                  value={ch.link}
                  onChange={(e) => updateLink(meta.name, e.target.value)}
                />
              )}
            </li>
          )
        })}
      </ul>
    </fieldset>
  )
}

export function WelcomeEditor({
  data,
  onChange,
}: {
  data: Record<string, unknown>
  onChange: (patch: Record<string, unknown>) => void
}) {
  const welcomeExtra = (data.welcome_extra as Record<string, unknown>) ?? {}
  const showPreview = data.showPreview
  const sharing = data.sharing !== false

  return (
    <fieldset className="space-y-3 rounded-lg border p-4">
      <legend className="px-1 text-sm font-semibold">Écran d&apos;accueil</legend>
      <label className="block text-sm">
        Aperçu (1 = une fois, infinite = boucle)
        <select
          className="mt-1 w-full rounded border px-2 py-1"
          value={String(showPreview ?? 1)}
          onChange={(e) => {
            const v = e.target.value === 'infinite' ? 'infinite' : Number(e.target.value)
            onChange({ showPreview: v })
          }}
        >
          <option value="1">1</option>
          <option value="2">2</option>
          <option value="infinite">infinite</option>
        </select>
      </label>
      <label className="block text-sm">
        Fond écran d&apos;accueil
        <input
          type="color"
          className="ml-2"
          value={String(welcomeExtra.background ?? '#ffffff')}
          onChange={(e) =>
            onChange({ welcome_extra: { ...welcomeExtra, background: e.target.value } })
          }
        />
      </label>
      <label className="block text-sm">
        Zoom image (% legacy)
        <input
          type="number"
          min={10}
          max={200}
          className="mt-1 w-full rounded border px-2 py-1"
          value={Number(welcomeExtra.zoom ?? 50)}
          onChange={(e) =>
            onChange({ welcome_extra: { ...welcomeExtra, zoom: Number(e.target.value) } })
          }
        />
      </label>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={sharing}
          onChange={(e) => onChange({ sharing: e.target.checked })}
        />
        Activer le partage
      </label>
      <label className="flex items-center gap-2 text-sm">
        <input
          type="checkbox"
          checked={Boolean(data.show_directions)}
          onChange={(e) => onChange({ show_directions: e.target.checked })}
        />
        Afficher les directions (carte)
      </label>
    </fieldset>
  )
}