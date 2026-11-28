import { useEffect, useMemo, useRef } from 'react'
import { Button } from './Button'

interface Props {
  label: string
  files: File[]
  onChange: (files: File[]) => void
  max?: number
  error?: string
}

const MAX_BYTES = 5 * 1024 * 1024

/** Selector de fotos con vista previa. Valida el tipo y el peso (5 MB) antes de subir. */
export function ImagePicker({ label, files, onChange, max = 1, error }: Props) {
  const input = useRef<HTMLInputElement>(null)
  const previews = useMemo(() => files.map((f) => URL.createObjectURL(f)), [files])
  useEffect(() => () => previews.forEach(URL.revokeObjectURL), [previews])

  function add(list: FileList | null) {
    if (!list) return
    const valid = Array.from(list).filter(
      (f) => /^image\/(jpeg|png|webp)$/.test(f.type) && f.size <= MAX_BYTES,
    )
    onChange([...files, ...valid].slice(0, max))
    if (input.current) input.current.value = ''
  }

  return (
    <div>
      <span className="mb-1 block text-sm font-medium text-slate-700">{label}</span>
      <div className="flex flex-wrap gap-2">
        {previews.map((src, i) => (
          <div key={src} className="relative h-24 w-24 overflow-hidden rounded-lg border border-slate-200">
            <img src={src} alt={`Foto ${i + 1}`} className="h-full w-full object-cover" />
            <button
              type="button"
              aria-label={`Quitar foto ${i + 1}`}
              onClick={() => onChange(files.filter((_, j) => j !== i))}
              className="absolute right-1 top-1 h-6 w-6 rounded-full bg-black/60 text-xs text-white"
            >
              ✕
            </button>
          </div>
        ))}
        {files.length < max && (
          <Button type="button" variant="secondary" className="h-24 w-24" onClick={() => input.current?.click()}>
            + Foto
          </Button>
        )}
      </div>
      <input
        ref={input}
        type="file"
        accept="image/jpeg,image/png,image/webp"
        multiple={max > 1}
        className="hidden"
        onChange={(e) => add(e.target.files)}
      />
      <p className="mt-1 text-xs text-slate-500">
        JPG, PNG o WebP, hasta 5 MB cada una{max > 1 ? ` (máximo ${max} fotos)` : ''}.
      </p>
      {error && <p className="mt-1 text-xs text-red-600">{error}</p>}
    </div>
  )
}
