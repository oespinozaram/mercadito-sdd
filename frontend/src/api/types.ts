// Tipos compartidos de contracts/api.md
export type Role = 'rider' | 'shop' | 'admin'

export interface ZoneRef {
  id: number
  name: string
}

export interface Zone {
  id: number
  name: string
  active: boolean
  neighborIds: number[]
  userCount?: number
}

export interface Me {
  id: string
  email: string
  role: Role
  status: 'active' | 'pending_review' | 'rejected' | 'suspended'
  /** Da el uso completo de la app; siempre es verdadero para administradores (spec 003). */
  emailVerified: boolean
  zone?: ZoneRef
  unlockStatus?: 'locked' | 'endorsements' | 'admin' | 'revoked'
  endorsementCount?: number
  minEndorsements?: number
  profile?: {
    displayName?: string
    label?: 'ciclista' | 'mecanico'
    phone?: string
    photoUrl?: string
    businessName?: string
    address?: string
    logoUrl?: string
  }
}

export interface PublicUser {
  id: string
  role: 'rider' | 'shop'
  displayName: string
  label?: 'ciclista' | 'mecanico'
  photoUrl?: string
  zone: ZoneRef
  endorsementCount?: number
  ratingAvg?: number
  ratingCount: number
  salesCount?: number
  businessName?: string
  address?: string
  phone?: string
  logoUrl?: string
}

export interface Page<T> {
  items: T[]
  page: number
  pageSize: number
  total: number
}
