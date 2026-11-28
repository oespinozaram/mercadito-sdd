import { useState } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { useMutation, useQueryClient } from '@tanstack/react-query'
import { post } from '../../api/client'
import type { Me } from '../../api/types'
import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { TextField } from '../../components/ui/TextField'

export function LoginPage() {
  const nav = useNavigate()
  const qc = useQueryClient()
  const [params] = useSearchParams()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')

  const login = useMutation({
    mutationFn: () => post<Me>('/auth/login', { email, password }),
    onSuccess: (me) => {
      qc.setQueryData(['me'], me)
      const back = params.get('volver')
      nav(back && back.startsWith('/') ? back : '/')
    },
  })

  return (
    <div className="mx-auto max-w-md">
      <h1 className="mb-4 text-2xl font-bold">Entrar</h1>
      <form
        className="space-y-3"
        onSubmit={(e) => {
          e.preventDefault()
          login.mutate()
        }}
      >
        <TextField label="Correo electrónico" type="email" value={email} onChange={(e) => setEmail(e.target.value)} autoComplete="email" />
        <TextField label="Contraseña" type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" />
        <FormError error={login.error} />
        <Button type="submit" block disabled={login.isPending}>
          {login.isPending ? 'Entrando…' : 'Entrar'}
        </Button>
      </form>
      <p className="mt-4 text-center text-sm text-slate-600">
        <Link to="/olvide" className="font-semibold text-brand-700">
          ¿Olvidaste tu contraseña?
        </Link>
        <br />
        ¿No tienes cuenta?{' '}
        <Link to="/registro" className="font-semibold text-brand-700">
          Regístrate gratis
        </Link>
      </p>
    </div>
  )
}
