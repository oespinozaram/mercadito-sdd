import { useState } from 'react'
import { Link } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { post } from '../../api/client'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { TextField } from '../../components/ui/TextField'

export function ForgotPasswordPage() {
  const [email, setEmail] = useState('')
  const send = useMutation({ mutationFn: () => post('/auth/password/forgot', { email }) })

  return (
    <div className="mx-auto max-w-md">
      <h1 className="mb-2 text-2xl font-bold">Recupera tu contraseña</h1>
      {send.isSuccess ? (
        <p role="status" className="rounded-lg bg-green-50 p-4 text-sm text-green-800">
          Si ese correo está registrado, te enviamos un enlace para elegir una nueva contraseña. Vale por 60 minutos.
        </p>
      ) : (
        <form
          className="space-y-3"
          onSubmit={(e) => {
            e.preventDefault()
            send.mutate()
          }}
        >
          <p className="text-sm text-slate-600">Escribe tu correo y te enviaremos un enlace.</p>
          <TextField label="Correo electrónico" type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" />
          <FormError error={send.error} />
          <Button type="submit" block disabled={send.isPending}>
            Enviar enlace
          </Button>
        </form>
      )}
      <p className="mt-4 text-center text-sm">
        <Link to="/entrar" className="font-semibold text-brand-700">
          Volver a entrar
        </Link>
      </p>
    </div>
  )
}
