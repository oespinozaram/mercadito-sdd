import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiForm, get } from '../../api/client'
import type { Me, Zone } from '../../api/types'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { ImagePicker } from '../../components/ui/ImagePicker'
import { Select } from '../../components/ui/Select'
import { TextField } from '../../components/ui/TextField'
import { PASSWORD_MISMATCH } from '../../lib/format'

export function RegisterShopPage() {
  const nav = useNavigate()
  const qc = useQueryClient()
  const zones = useQuery({ queryKey: ['zones', 'registration'], queryFn: () => get<Zone[]>('/zones?forRegistration=true') })
  const [f, setF] = useState({ businessName: '', address: '', phone: '', email: '', password: '', passwordConfirm: '', zoneId: '' })
  const [logo, setLogo] = useState<File[]>([])
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })

  const register = useMutation({
    mutationFn: () => {
      const form = new FormData()
      Object.entries(f).forEach(([k, v]) => form.append(k, v))
      if (logo[0]) form.append('logo', logo[0])
      return apiForm<Me>('POST', '/auth/register/shop', form)
    },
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
      <h1 className="mb-1 text-2xl font-bold">Registra tu tienda</h1>
      <p className="mb-4 text-sm text-slate-600">Las tiendas compran piezas y promocionan sus servicios. El administrador revisa y aprueba cada cuenta.</p>
      <form className="space-y-3" onSubmit={(e) => { e.preventDefault(); const differ = f.password !== f.passwordConfirm; setMismatch(differ); if (!differ) register.mutate() }}>
        <TextField label="Razón social" value={f.businessName} onChange={set('businessName')} error={fieldError(err, 'businessName')} />
        <TextField label="Dirección" value={f.address} onChange={set('address')} error={fieldError(err, 'address')} />
        <TextField label="Teléfono del negocio" inputMode="tel" value={f.phone} onChange={set('phone')} error={fieldError(err, 'phone')} hint="Es público en el perfil de tu tienda." />
        <Select label="Zona" value={f.zoneId} onChange={set('zoneId')} placeholder="Elige tu municipio" options={(zones.data ?? []).map((z) => ({ value: z.id, label: z.name }))} error={fieldError(err, 'zoneId')} />
        <TextField label="Correo electrónico" type="email" value={f.email} onChange={set('email')} error={fieldError(err, 'email')} />
        <TextField label="Contraseña" type="password" value={f.password} onChange={set('password')} error={fieldError(err, 'password')} hint="Mínimo 8 caracteres." autoComplete="new-password" />
        <TextField label="Confirmar contraseña" type="password" value={f.passwordConfirm} onChange={set('passwordConfirm')} error={mismatch ? PASSWORD_MISMATCH : fieldError(err, 'passwordConfirm')} autoComplete="new-password" />
        <ImagePicker label="Logotipo" files={logo} onChange={setLogo} max={1} error={fieldError(err, 'logo')} />
        <FormError error={err} />
        <Button type="submit" block disabled={register.isPending}>Registrar tienda</Button>
      </form>
      <p className="mt-4 text-center text-sm"><Link to="/entrar" className="font-semibold text-brand-700">Ya tengo cuenta</Link></p>
    </div>
  )
}
