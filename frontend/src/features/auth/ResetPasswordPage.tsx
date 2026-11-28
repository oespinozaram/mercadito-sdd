import { useState } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { ApiError, post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { TextField } from '../../components/ui/TextField'

export function ResetPasswordPage() {
  const [params] = useSearchParams()
  const token = params.get('token') ?? ''
  const [newPassword, setNewPassword] = useState('')
  const reset = useMutation({ mutationFn: () => post('/auth/password/reset', { token, newPassword }) })
  const expired = reset.error instanceof ApiError && reset.error.code === 'TOKEN_INVALID_OR_EXPIRED'

  if (reset.isSuccess) {
    return (
      <div className="mx-auto max-w-md space-y-3">
        <p role="status" className="rounded-lg bg-green-50 p-4 text-sm text-green-800">
          Listo, cambiaste tu contraseña. Ya puedes entrar con la nueva.
        </p>
        <Link to="/entrar" className="font-semibold text-brand-700">
          Entrar
        </Link>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-md">
      <h1 className="mb-4 text-2xl font-bold">Elige una nueva contraseña</h1>
      {!token ? (
        <p role="alert" className="rounded-lg bg-red-50 p-3 text-sm text-red-700">
          Este enlace no es válido. Solicita uno nuevo.
        </p>
      ) : (
        <form
          className="space-y-3"
          onSubmit={(e) => {
            e.preventDefault()
            reset.mutate()
          }}
        >
          <TextField label="Nueva contraseña" type="password" value={newPassword} onChange={(e) => setNewPassword(e.target.value)} error={fieldError(reset.error, 'password')} hint="Mínimo 8 caracteres." autoComplete="new-password" />
          <FormError error={reset.error} />
          <Button type="submit" block disabled={reset.isPending}>
            Guardar contraseña
          </Button>
        </form>
      )}
      {(expired || !token) && (
        <p className="mt-4 text-center text-sm">
          <Link to="/olvide" className="font-semibold text-brand-700">
            Solicitar un enlace nuevo
          </Link>
        </p>
      )}
    </div>
  )
}
