import type { InputHTMLAttributes } from 'react'

interface Props extends InputHTMLAttributes<HTMLInputElement> {
  label: string
  error?: string
  hint?: string
}

export function TextField({ label, error, hint, id, className = '', ...rest }: Props) {
  const fieldId = id ?? `f-${label}`
  return (
    <div className={className}>
      <label htmlFor={fieldId} className="mb-1 block text-sm font-medium text-slate-700">
        {label}
      </label>
      <input
        id={fieldId}
        {...rest}
        aria-invalid={!!error}
        className={`min-h-11 w-full rounded-lg border bg-white px-3 py-2 text-base ${error ? 'border-red-500' : 'border-slate-300'} focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-100`}
      />
      {hint && !error && <p className="mt-1 text-xs text-slate-500">{hint}</p>}
      {error && <p className="mt-1 text-xs text-red-600">{error}</p>}
    </div>
  )
}
