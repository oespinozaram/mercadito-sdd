import { ResendVerification } from '../features/auth/ResendVerification'

/**
 * Aviso fijo mientras la cuenta no verifica su correo, con la opción de reenviarlo (spec 003, FR-015).
 * Acompaña a todas las pantallas, incluida VerifyEmailNotice.
 */
export function VerifyEmailBanner({ email }: { email: string }) {
  return (
    <section
      aria-label="Verificación de correo"
      className="bg-amber-100 px-4 py-2 text-sm text-amber-900"
    >
      <div className="mx-auto flex max-w-5xl flex-wrap items-center justify-center gap-x-4 gap-y-2">
        <p>
          Abre el enlace que enviamos a <strong className="break-all">{email}</strong> para usar la
          app completa.
        </p>
        <ResendVerification />
      </div>
    </section>
  )
}
