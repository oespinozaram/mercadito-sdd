import { Button } from '../../components/ui/Button'
import { FormError } from '../../components/ui/FormError'
import { TextArea } from '../../components/ui/TextArea'

interface Props {
  stars: number
  comment: string
  onStars: (n: number) => void
  onComment: (s: string) => void
  onSubmit: () => void
  pending: boolean
  error: unknown
  name: string
}

/** Selector de 1 a 5 estrellas accesible, con comentario opcional (FR-037). */
export function RatingForm({ stars, comment, onStars, onComment, onSubmit, pending, error, name }: Props) {
  return (
    <form
      className="space-y-2"
      onSubmit={(e) => {
        e.preventDefault()
        if (stars) onSubmit()
      }}
    >
      <fieldset>
        <legend className="mb-1 text-sm font-medium">¿Cómo te fue con {name}?</legend>
        <div className="flex gap-1" role="radiogroup" aria-label="Estrellas">
          {[1, 2, 3, 4, 5].map((n) => (
            <button
              key={n}
              type="button"
              role="radio"
              aria-checked={stars === n}
              aria-label={`${n} ${n === 1 ? 'estrella' : 'estrellas'}`}
              onClick={() => onStars(n)}
              className={`h-11 w-11 rounded-lg text-2xl ${n <= stars ? 'text-amber-500' : 'text-slate-300'}`}
            >
              ★
            </button>
          ))}
        </div>
      </fieldset>
      <TextArea label="Comentario (opcional)" value={comment} onChange={(e) => onComment(e.target.value)} maxLength={500} rows={2} />
      <FormError error={error} />
      <Button type="submit" disabled={!stars || pending}>Enviar calificación</Button>
    </form>
  )
}
