import type { TextareaHTMLAttributes } from 'react'

interface Props extends TextareaHTMLAttributes<HTMLTextAreaElement> {
  label: string
  error?: string
}

export function TextArea({ label, error, id, className = '', ...rest }: Props) {
  const fieldId = id ?? `t-${label}`
  return (
    <div className={className}>
      <label htmlFor={fieldId} className="mb-1 block text-sm font-medium text-slate-700">
        {label}
      </label>
      <textarea
        id={fieldId}
        rows={4}
        {...rest}
        aria-invalid={!!error}
        className={`w-full rounded-lg border bg-white px-3 py-2 text-base ${error ? 'border-red-500' : 'border-slate-300'} focus:border-brand-600 focus:outline-none focus:ring-2 focus:ring-brand-100`}
      />
      {error && <p className="mt-1 text-xs text-red-600">{error}</p>}
    </div>
  )
}
