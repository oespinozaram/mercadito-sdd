import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiForm, get, patch } from '../../api/client'
import type { Me, Zone } from '../../api/types'
import { Button } from '../../components/ui/Button'
import { FormError, fieldError } from '../../components/ui/FormError'
import { ImagePicker } from '../../components/ui/ImagePicker'
import { Select } from '../../components/ui/Select'
import { TextField } from '../../components/ui/TextField'
import { RequireAuth } from '../auth/guards'
import { useLogout, useSession } from '../auth/useSession'
import { UnlockStatusCard } from '../trust/UnlockStatusCard'

function Form({ me }: { me: Me }) {
  const qc = useQueryClient()
  const nav = useNavigate()
  const logout = useLogout()
  const zones = useQuery({ queryKey: ['zones', 'registration'], queryFn: () => get<Zone[]>('/zones?forRegistration=true') })
  const isShop = me.role === 'shop'
  const p = me.profile ?? {}
  const [f, setF] = useState({
    displayName: p.displayName ?? '',
    label: p.label ?? 'ciclista',
    businessName: p.businessName ?? '',
    address: p.address ?? '',
    phone: p.phone ?? '',
    zoneId: String(me.zone?.id ?? ''),
  })
  const [photo, setPhoto] = useState<File[]>([])
  const set = (k: keyof typeof f) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value })

  const save = useMutation({
    mutationFn: async () => {
      const body = isShop
        ? { businessName: f.businessName, address: f.address, phone: f.phone, zoneId: Number(f.zoneId) }
        : { displayName: f.displayName, label: f.label, phone: f.phone, zoneId: Number(f.zoneId) }
      let updated = await patch<Me>('/me/profile', body)
      if (photo[0]) {
        const form = new FormData()
        form.append('photo', photo[0])
        updated = await apiForm<Me>('PUT', '/me/photo', form)
        setPhoto([])
      }
      return updated
    },
    onSuccess: (m) => qc.setQueryData(['me'], m),
  })
  const err = save.error
  const currentImg = isShop ? p.logoUrl : p.photoUrl

  // La zona actual puede estar desactivada para registro; se conserva visible.
  const zoneOptions = [...(zones.data ?? []).map((z) => ({ value: z.id, label: z.name }))]
  if (me.zone && !zoneOptions.some((o) => o.value === me.zone!.id)) zoneOptions.push({ value: me.zone.id, label: me.zone.name })

  return (
    <div className="mx-auto max-w-md space-y-4">
      <h1 className="text-2xl font-bold">Mi cuenta</h1>
      <p className="text-sm text-slate-600">{me.email}</p>
      {me.role === 'rider' && <UnlockStatusCard />}

      <form
        className="space-y-3"
        onSubmit={(e) => {
          e.preventDefault()
          save.mutate()
        }}
      >
        {currentImg && <img src={currentImg} alt="Tu foto actual" className="h-20 w-20 rounded-full object-cover" />}
        <ImagePicker label={isShop ? 'Logotipo' : 'Foto de perfil'} files={photo} onChange={setPhoto} max={1} error={fieldError(err, 'photo')} />
        {isShop ? (
          <>
            <TextField label="Razón social" value={f.businessName} onChange={set('businessName')} error={fieldError(err, 'businessName')} />
            <TextField label="Dirección" value={f.address} onChange={set('address')} error={fieldError(err, 'address')} />
          </>
        ) : (
          <>
            <TextField label="Nombre" value={f.displayName} onChange={set('displayName')} error={fieldError(err, 'displayName')} />
            <Select label="Soy" value={f.label} onChange={set('label')} options={[{ value: 'ciclista', label: 'Ciclista' }, { value: 'mecanico', label: 'Mecánico' }]} />
          </>
        )}
        <TextField label={isShop ? 'Teléfono del negocio' : 'Teléfono de contacto'} inputMode="tel" value={f.phone} onChange={set('phone')} error={fieldError(err, 'phone')} hint={isShop ? 'Es público en el perfil de tu tienda.' : 'Solo lo ve el administrador.'} />
        <Select label="Mi zona" value={f.zoneId} onChange={set('zoneId')} options={zoneOptions} error={fieldError(err, 'zoneId')} />
        <FormError error={err} />
        {save.isSuccess && <p role="status" className="text-sm text-green-700">Cambios guardados.</p>}
        <Button type="submit" block disabled={save.isPending}>
          Guardar cambios
        </Button>
      </form>

      <div className="flex flex-wrap gap-2 border-t border-slate-200 pt-4 text-sm">
        <Link className="font-semibold text-brand-700" to="/promociones">Mis promociones</Link>
        {me.role === 'rider' && <Link className="font-semibold text-brand-700" to="/mis-publicaciones">Mis publicaciones</Link>}
        <Link className="font-semibold text-brand-700" to={me.role === 'shop' ? `/tienda/${me.id}` : `/perfil/${me.id}`}>
          Ver mi perfil público
        </Link>
      </div>
      <Button
        variant="secondary"
        block
        onClick={async () => {
          await logout()
          nav('/')
        }}
      >
        Cerrar sesión
      </Button>
    </div>
  )
}

export function MyAccountPage() {
  const { me } = useSession()
  return <RequireAuth>{me && <Form me={me} />}</RequireAuth>
}
