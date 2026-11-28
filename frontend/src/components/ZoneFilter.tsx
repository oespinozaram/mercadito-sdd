import type { Zone } from '../api/types'

interface Props {
  zones: Zone[]
  selected: number[]
  onChange: (ids: number[]) => void
}

/** Casillas de zonas. La selección vive en la URL (?zones=), no se guarda entre visitas. */
export function ZoneFilter({ zones, selected, onChange }: Props) {
  return (
    <fieldset className="rounded-xl border border-slate-200 bg-white p-3">
      <legend className="px-1 text-sm font-medium text-slate-700">Zonas</legend>
      <div className="flex flex-wrap gap-x-4 gap-y-2">
        {zones.map((z) => (
          <label key={z.id} className="flex min-h-8 items-center gap-1.5 text-sm">
            <input
              type="checkbox"
              checked={selected.includes(z.id)}
              onChange={(e) => onChange(e.target.checked ? [...selected, z.id] : selected.filter((i) => i !== z.id))}
            />
            {z.name}
          </label>
        ))}
      </div>
      {selected.length === 0 && <p className="mt-2 text-xs text-amber-700">Elige al menos una zona para buscar.</p>}
    </fieldset>
  )
}
