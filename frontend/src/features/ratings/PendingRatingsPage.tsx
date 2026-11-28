import { useState } from 'react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { get, post } from '../../api/client'
import type { PublicUser } from '../../api/types'
import { EmptyState } from '../../components/ui/EmptyState'
import { formatMXN } from '../../lib/format'
import { RequireAuth } from '../auth/guards'
import { RatingForm } from './RatingForm'

export interface PendingRating {
  listing: { id: string; title: string; priceCents: number; thumbUrl: string }
  counterpart: PublicUser
}

function Row({ p }: { p: PendingRating }) {
  const qc = useQueryClient()
  const [stars, setStars] = useState(0)
  const [comment, setComment] = useState('')
  const send = useMutation({
    mutationFn: () => post(`/listings/${p.listing.id}/ratings`, { stars, comment }),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['pending-ratings'] })
      qc.invalidateQueries({ queryKey: ['user', p.counterpart.id] })
    },
  })
  return (
    <li className="space-y-3 rounded-xl border border-slate-200 bg-white p-4">
      <div className="flex gap-3">
        {p.listing.thumbUrl && <img src={p.listing.thumbUrl} alt="" className="h-16 w-16 rounded-lg object-cover" />}
        <div>
          <p className="font-semibold">{p.listing.title}</p>
          <p className="text-sm text-slate-600">{formatMXN(p.listing.priceCents)} · con {p.counterpart.displayName}</p>
        </div>
      </div>
      <RatingForm stars={stars} comment={comment} onStars={setStars} onComment={setComment} onSubmit={() => send.mutate()} pending={send.isPending} error={send.error} name={p.counterpart.displayName} />
    </li>
  )
}

function Page() {
  const q = useQuery({ queryKey: ['pending-ratings'], queryFn: () => get<PendingRating[]>('/me/pending-ratings') })
  return (
    <div className="mx-auto max-w-lg space-y-3">
      <h1 className="text-2xl font-bold">Calificaciones pendientes</h1>
      {q.data?.length === 0 && <EmptyState title="No tienes calificaciones pendientes" />}
      <ul className="space-y-3">{q.data?.map((p) => <Row key={p.listing.id} p={p} />)}</ul>
    </div>
  )
}

export function PendingRatingsPage() {
  return <RequireAuth><Page /></RequireAuth>
}
