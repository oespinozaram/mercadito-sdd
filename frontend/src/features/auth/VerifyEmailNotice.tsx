import { Navigate, useNavigate } from 'react-router-dom'
import { Button } from '../../components/ui/Button'
import { useLogout, useSession } from './useSession'

/** Lo que ve una cuenta sin verificar al registrarse y en las pantallas que no puede usar (spec 003). */
export function VerifyEmailNotice({ email }: { email: string }) {
  const nav = useNavigate()
  const logout = useLogout()
  return (
    <div className="mx-auto max-w-md space-y-3">
      <h1 className="text-2xl font-bold">Revisa tu correo</h1>
      <p className="text-slate-700">
        Para usar la app completa, abre el enlace que enviamos a{' '}
        <strong className="break-all">{email}</strong> y pulsa «Verificar mi correo». El enlace vale
        por 24 horas.
      </p>
      <p className="text-sm text-slate-600">
        ¿No lo ves? Revisa la carpeta de spam o pulsa «Reenviar correo» en el aviso de arriba. Si la
        dirección está mal escrita, cierra sesión y regístrate de nuevo con la correcta.
      </p>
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

/** Ruta /verifica-tu-correo: destino tras registrarse. */
export function VerifyEmailNoticePage() {
  const { me, loading } = useSession()
  if (loading) return <p className="p-6 text-slate-500">Cargando…</p>
  if (!me) return <Navigate to="/entrar?volver=/verifica-tu-correo" replace />
  if (me.emailVerified) return <Navigate to="/" replace />
  return <VerifyEmailNotice email={me.email} />
}
