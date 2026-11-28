import type { SelectHTMLAttributes } from 'react'

interface Props extends SelectHTMLAttributes<HTMLSelectElement> {
  label: string
  error?: string
  options: { value: string | number; label: string }[]
  placeholder?: string
}

export function Select({ label, error, options, placeholder, id, className = '', ...rest }: Props) {
  const fieldId = id ?? `s-${label}`
  return (
    <div className={className}>
      <label htmlFor={fieldId} className="mb-1 block text-sm font-medium text-slate-700">
        {label}
      </label>
      <select
        id={fieldId}
        {...rest}
        aria-invalid={!!error}
        className={`min-h-11 w-full rounded-lg border bg-white px-3 py-2 text-base ${error ? 'border-red-500' : 'border-slate-300'} focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-100`}
      >
        {placeholder && <option value="">{placeholder}</option>}
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {error && <p className="mt-1 text-xs text-red-600">{error}</p>}
    </div>
  )
}
