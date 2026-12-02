import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import type { Me, Zone } from '../../api/types'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { Select } from '../../components/ui/Select'
import { TextField } from '../../components/ui/TextField'
import { PASSWORD_MISMATCH } from '../../lib/format'

export function RegisterPage() {
  const nav = useNavigate()
  const qc = useQueryClient()
  const zones = useQuery({ queryKey: ['zones', 'registration'], queryFn: () => get<Zone[]>('/zones?forRegistration=true') })
  const [f, setF] = useState({ email: '', password: '', passwordConfirm: '', displayName: '', label: 'ciclista', phone: '', zoneId: '' })
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })

  const register = useMutation({
    mutationFn: () => post<Me>('/auth/register/rider', { ...f, zoneId: Number(f.zoneId) }),
    onSuccess: (me) => {
      qc.setQueryData(['me'], me)
      nav('/verifica-tu-correo')
    },
  })
  const err = register.error
  // Se compara antes de enviar para no gastar el límite de registros con un error de dedo.
  const [mismatch, setMismatch] = useState(false)

  return (
    <div className="mx-auto max-w-md">
      <h1 className="mb-1 text-2xl font-bold">Crea tu cuenta</h1>
      <p className="mb-4 text-sm text-slate-600">Gratis para ciclistas y mecánicos. Compra y vende en tu zona.</p>

      {zones.data && zones.data.length === 0 && (
        <p role="alert" className="mb-4 rounded-lg bg-amber-50 p-3 text-sm text-amber-900">
          Tu zona aún no está disponible. Todavía no hay zonas abiertas para registrarse.
        </p>
      )}

      <form
        className="space-y-3"
        onSubmit={(e) => {
          e.preventDefault()
          const differ = f.password !== f.passwordConfirm
          setMismatch(differ)
          if (!differ) register.mutate()
        }}
      >
        <TextField label="Nombre" value={f.displayName} onChange={set('displayName')} error={fieldError(err, 'displayName')} autoComplete="name" />
        <Select
          label="Soy"
          value={f.label}
          onChange={set('label')}
          options={[
            { value: 'ciclista', label: 'Ciclista' },
            { value: 'mecanico', label: 'Mecánico' },
          ]}
          error={fieldError(err, 'label')}
        />
        <Select
          label="Mi zona"
          value={f.zoneId}
          onChange={set('zoneId')}
          placeholder="Elige tu municipio"
          options={(zones.data ?? []).map((z) => ({ value: z.id, label: z.name }))}
          error={fieldError(err, 'zoneId')}
        />
        <TextField label="Correo electrónico" type="email" value={f.email} onChange={set('email')} error={fieldError(err, 'email')} autoComplete="email" />
        <TextField label="Teléfono de contacto" inputMode="tel" value={f.phone} onChange={set('phone')} error={fieldError(err, 'phone')} hint="10 dígitos. Solo lo ve el administrador; no se publica." autoComplete="tel" />
        <TextField label="Contraseña" type="password" value={f.password} onChange={set('password')} error={fieldError(err, 'password')} hint="Mínimo 8 caracteres." autoComplete="new-password" />
        <TextField label="Confirmar contraseña" type="password" value={f.passwordConfirm} onChange={set('passwordConfirm')} error={mismatch ? PASSWORD_MISMATCH : fieldError(err, 'passwordConfirm')} autoComplete="new-password" />
        <FormError error={err} />
        <Button type="submit" block disabled={register.isPending}>
          {register.isPending ? 'Creando…' : 'Crear cuenta'}
        </Button>
      </form>

      <p className="mt-4 text-center text-sm text-slate-600">
        ¿Ya tienes cuenta?{' '}
        <Link to="/entrar" className="font-semibold text-brand-700">
          Entrar
        </Link>
        <br />
        ¿Eres una tienda?{' '}
        <Link to="/registro/tienda" className="font-semibold text-brand-700">
          Registra tu tienda
        </Link>
      </p>
    </div>
  )
}
