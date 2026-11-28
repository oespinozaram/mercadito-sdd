import { useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { get } from '../../api/client'
import type { ShopPromoCardData } from '../../api/listings'
import { ShopPromoBox } from '../../components/ShopPromoBox'
import { PublicProfilePage } from '../profile/PublicProfilePage'

/** Perfil público de una tienda: datos del negocio, calificaciones y promociones vigentes (FR-007). */
export function ShopProfilePage() {
  const { id } = useParams()
  const promos = useQuery({ queryKey: ['shop', id, 'promotions'], queryFn: () => get<ShopPromoCardData[]>(`/shops/${id}/promotions`) })
  return (
    <div className="mx-auto max-w-2xl space-y-4">
      <PublicProfilePage />
      {promos.data && <ShopPromoBox promos={promos.data} />}
    </div>
  )
}
