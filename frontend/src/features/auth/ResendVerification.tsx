import { useMutation } from '@tanstack/react-query'
import { post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'

/** Pide otro enlace de verificación; el anterior deja de servir (spec 003, FR-010). */
export function ResendVerification() {
  const resend = useMutation({ mutationFn: () => post('/auth/verification/resend') })
  return (
    <>
      <Button variant="secondary" disabled={resend.isPending} onClick={() => resend.mutate()}>
        {resend.isPending ? 'Enviando…' : 'Reenviar correo'}
      </Button>
      {resend.isSuccess && (
        <p role="status">Listo, te enviamos un enlace nuevo. El anterior ya no sirve.</p>
      )}
      <FormError error={resend.error} />
    </>
  )
}
