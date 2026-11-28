import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { get } from '../../api/client'
import { TextField } from '../../components/ui/TextField'

interface M {
  soldCount: number
  soldWithRatingCount: number
  ratedSalesWithConfirmedFraud: number
  ratedSalesFraudPct: number
  confirmedFraudReports: number
}

export function MetricsPage() {
  const [from, setFrom] = useState('')
  const [to, setTo] = useState('')
  const q = useQuery({ queryKey: ['admin', 'metrics', from, to], queryFn: () => get<M>(`/admin/metrics?from=${from}&to=${to}`) })
  const m = q.data
  const cards = m
    ? [
        { label: 'Ventas concretadas', value: m.soldCount },
        { label: 'Ventas calificadas', value: m.soldWithRatingCount, hint: m.soldCount ? `${Math.round((m.soldWithRatingCount / m.soldCount) * 100)}% de las ventas` : undefined },
        { label: 'Ventas calificadas con estafa confirmada', value: m.ratedSalesWithConfirmedFraud },
        { label: '% de ventas calificadas con estafa', value: `${m.ratedSalesFraudPct}%`, hint: 'Meta: menos de 2%' },
        { label: 'Reportes de estafa confirmados', value: m.confirmedFraudReports },
      ]
    : []
  return (
    <section className="space-y-4">
      <div className="grid max-w-md grid-cols-2 gap-3">
        <TextField label="Desde" type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
        <TextField label="Hasta" type="date" value={to} onChange={(e) => setTo(e.target.value)} />
      </div>
      <div className="grid grid-cols-2 gap-3 md:grid-cols-3">
        {cards.map((c) => (
          <div key={c.label} className="rounded-xl border border-slate-200 bg-white p-4">
            <p className="text-2xl font-bold">{c.value}</p>
            <p className="text-sm text-slate-600">{c.label}</p>
            {c.hint && <p className="text-xs text-slate-400">{c.hint}</p>}
          </div>
        ))}
      </div>
    </section>
  )
}
