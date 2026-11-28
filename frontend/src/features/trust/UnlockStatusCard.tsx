import { useQuery } from '@tanstack/react-query'
import { get } from '../../api/client'

interface Info {
  unlockStatus: string
  endorsementCount: number
  minEndorsements: number
  missing: number
}

/** Explica cuántos avales tiene el ciclista y cuántos le faltan para publicar (FR-013). */
export function UnlockStatusCard() {
  const q = useQuery({ queryKey: ['unlock-status'], queryFn: () => get<Info>('/me/unlock-status') })
  if (!q.data) return null
  const i = q.data
  const unlocked = i.unlockStatus === 'endorsements' || i.unlockStatus === 'admin'
  if (unlocked) return null
  return (
    <div role="status" className="rounded-xl border border-amber-300 bg-amber-50 p-4 text-sm text-amber-900">
      <p className="font-semibold">Aún no puedes publicar</p>
      <p className="mt-1">
        Tienes {i.endorsementCount} {i.endorsementCount === 1 ? 'aval' : 'avales'} y te {i.missing === 1 ? 'falta' : 'faltan'}{' '}
        {i.missing}. Pídele a ciclistas que ya pueden publicar y te conocen que te avalen desde tu perfil. El
        administrador también puede autorizarte.
      </p>
    </div>
  )
}
