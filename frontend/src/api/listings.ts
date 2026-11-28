import type { PublicUser, ZoneRef } from './types'

export interface ListingCardData {
  id: string
  title: string
  priceCents: number
  zone: ZoneRef
  publishedAt: string
  thumbUrl: string
  isPromoted: boolean
  status?: 'active' | 'reserved' | 'sold' | 'closed'
  moderationHidden?: boolean
}

export interface ListingDetailData extends ListingCardData {
  description: string
  category: 'bicicleta' | 'componente' | 'accesorio' | 'ropa_equipo'
  condition: 'nuevo' | 'usado'
  status: 'active' | 'reserved' | 'sold' | 'closed'
  photos: { id: string; url: string; thumbUrl: string; position: number }[]
  seller: PublicUser | null
  viewer: { isSeller: boolean; canStartChat: boolean; conversationId?: string }
}

export interface ShopPromoCardData {
  id: string
  shop: { id: string; businessName: string; logoUrl?: string; zone: ZoneRef }
  title: string
  description: string
  imageUrl: string
}

export interface SearchResultData {
  items: ListingCardData[]
  page: number
  pageSize: number
  total: number
  shopPromotions: ShopPromoCardData[]
}

export const CATEGORIES = [
  { value: 'bicicleta', label: 'Bicicleta' },
  { value: 'componente', label: 'Componente' },
  { value: 'accesorio', label: 'Accesorio' },
  { value: 'ropa_equipo', label: 'Ropa y equipo' },
]

export const CONDITIONS = [
  { value: 'nuevo', label: 'Nuevo' },
  { value: 'usado', label: 'Usado' },
]

export const STATUS_LABEL: Record<string, string> = {
  active: 'Activa',
  reserved: 'Apartada',
  sold: 'Vendida',
  closed: 'Cerrada',
}
