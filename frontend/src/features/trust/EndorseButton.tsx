import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, get, post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'

interface State {
  endorsedByMe: boolean
  canEndorse: boolean
  reason?: 'NOT_UNLOCKED' | 'CANNOT_ENDORSE_SELF' | 'TARGET_NOT_RIDER'
}

const WHY: Record<string, string> = {
  NOT_UNLOCKED: 'Para avalar a alguien primero necesitas poder publicar (tener avales o la autorización del administrador).',
}

/** «Avalar» = «yo lo conozco». Se puede retirar después (FR-010, FR-011). */
export function EndorseButton({ userId }: { userId: string }) {
  const qc = useQueryClient()
  const st = useQuery({ queryKey: ['endorsement', userId], queryFn: () => get<State>(`/users/${userId}/endorsement`) })
  const done = () => {
    qc.invalidateQueries({ queryKey: ['endorsement', userId] })
    qc.invalidateQueries({ queryKey: ['user', userId] })
    qc.invalidateQueries({ queryKey: ['unlock-status'] })
  }
  const endorse = useMutation({ mutationFn: () => post(`/users/${userId}/endorsement`), onSuccess: done })
  const withdraw = useMutation({ mutationFn: () => api('DELETE', `/users/${userId}/endorsement`), onSuccess: done })

  if (!st.data || st.data.reason === 'CANNOT_ENDORSE_SELF' || st.data.reason === 'TARGET_NOT_RIDER') return null
  const s = st.data
  return (
    <div className="space-y-2 rounded-xl border border-slate-200 bg-white p-3">
      {s.endorsedByMe ? (
        <Button variant="secondary" block disabled={withdraw.isPending} onClick={() => withdraw.mutate()}>Retirar mi aval</Button>
      ) : (
        <Button block disabled={!s.canEndorse || endorse.isPending} onClick={() => endorse.mutate()}>🤝 Avalar: «yo lo conozco»</Button>
      )}
      {!s.canEndorse && !s.endorsedByMe && s.reason && <p className="text-xs text-slate-600">{WHY[s.reason]}</p>}
      <FormError error={endorse.error ?? withdraw.error} />
    </div>
  )
}
