import { Link, useSearchParams } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { ApiError, post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'

const INVALID_LINK = 'Este enlace de verificación ya no sirve. Entra a tu cuenta y pide uno nuevo.'

/**
 * Destino del enlace del correo. Solo el botón verifica: los programas de correo que abren los
 * enlaces en automático no lo hacen (spec 003, FR-008).
 */
export function VerifyEmailPage() {
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const qc = useQueryClient()
  const confirm = useMutation({
    mutationFn: () => post<{ alreadyVerified: boolean }>('/auth/verification/confirm', { token }),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['me'] }),
  })
  const invalid =
    !token ||
    (confirm.error instanceof ApiError && confirm.error.code === 'VERIFICATION_LINK_INVALID')

  if (confirm.isSuccess) {
    return (
      <div className="mx-auto max-w-md space-y-3">
        <p role="status" className="rounded-lg bg-green-50 p-4 text-sm text-green-800">
          {confirm.data.alreadyVerified
            ? 'Tu correo ya estaba verificado. Puedes usar la app completa.'
            : 'Listo. Tu correo quedó verificado y ya puedes usar la app completa.'}
        </p>
        <Link to="/" className="font-semibold text-brand-700">
          Ir a explorar
        </Link>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-md space-y-3">
      <h1 className="text-2xl font-bold">Verifica tu correo</h1>
      {invalid ? (
        <>
          <p role="alert" className="rounded-lg bg-red-50 p-3 text-sm text-red-700">
            {INVALID_LINK}
          </p>
          <Link to="/verifica-tu-correo" className="font-semibold text-brand-700">
            Pedir un enlace nuevo
          </Link>
        </>
      ) : (
        <>
          <p className="text-sm text-slate-600">
            Pulsa el botón para confirmar que este correo es tuyo.
          </p>
          <FormError error={confirm.error} />
          <Button block disabled={confirm.isPending} onClick={() => confirm.mutate()}>
            {confirm.isPending ? 'Verificando…' : 'Verificar mi correo'}
          </Button>
        </>
      )}
    </div>
  )
}
