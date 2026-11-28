import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { TextArea } from '../../components/ui/TextArea'

/** Botón «Reportar» para publicaciones o perfiles sospechosos (FR-048). */
export function ReportButton({ targetType, targetId }: { targetType: 'listing' | 'user'; targetId: string }) {
  const [open, setOpen] = useState(false)
  const [reason, setReason] = useState('')
  const send = useMutation({ mutationFn: () => post('/reports', { targetType, targetId, reason }) })

  if (send.isSuccess) return <p role="status" className="text-center text-sm text-green-700">Gracias, el administrador revisará tu reporte.</p>
  if (!open) return <Button variant="ghost" onClick={() => setOpen(true)}>🚩 Reportar</Button>
  return (
    <form
      role="dialog"
      aria-label="Reportar"
      className="space-y-2 rounded-xl border border-slate-200 bg-white p-3"
      onSubmit={(e) => {
        e.preventDefault()
        send.mutate()
      }}
    >
      <TextArea label="¿Qué te parece sospechoso?" value={reason} onChange={(e) => setReason(e.target.value)} error={fieldError(send.error, 'reason')} maxLength={1000} />
      <FormError error={send.error} />
      <div className="flex gap-2">
        <Button type="submit" disabled={send.isPending}>Enviar reporte</Button>
        <Button type="button" variant="secondary" onClick={() => setOpen(false)}>Cancelar</Button>
      </div>
    </form>
  )
}
