export type CeilingType =
  | 'matte'
  | 'glossy'
  | 'satin'
  | 'floating'
  | 'multilevel'
  | 'photoprint'

export type ComplexityLevel = 'simple' | 'medium' | 'complex'

export interface CeilingProduct {
  id: string
  slug: string
  title: string
  type: CeilingType
  description: string
  material: string
  installInfo: string
  colors: string[]
  pricePerM2Min: number
  pricePerM2Max: number
  complexity: ComplexityLevel
  popular: boolean
  isNew: boolean
  imagePath: string
  galleryPaths: string[]
  specs: Record<string, string>
}

export interface MaterialProduct {
  id: string
  slug: string
  title: string
  sku: string
  description: string
  price: number
  oldPrice?: number
  inStock: boolean
  stockCount: number
  category: string
  packOptions?: { label: string; multiplier: number }[]
  imagePath: string
  specs: Record<string, string>
}

export interface BlogPost {
  id: string
  slug: string
  title: string
  excerpt: string
  content: string
  publishedAt: string
  imagePath: string
  metaTitle?: string
  metaDescription?: string
}

export interface GalleryItem {
  id: string
  title: string
  roomType: string
  ceilingType: CeilingType
  imagePath: string
}

export interface Review {
  id: string
  author: string
  city: string
  text: string
  rating: number
  date: string
}

export interface CalcInput {
  areaMode: 'area' | 'dimensions'
  area: number
  length: number
  width: number
  ceilingType: CeilingType
  filmType?: string
  color?: string
  corners: number
  spotlights: number
  hasChandelier: boolean
  pipeBypasses: number
  complexity: ComplexityLevel
  promoCode?: string
}

export interface CalcBreakdownLine {
  label: string
  amount: number
}

export interface CalcResult {
  breakdown: CalcBreakdownLine[]
  subtotal: number
  discount: number
  total: number
  area: number
}

export interface LeadPayload {
  type: 'quick' | 'detailed' | 'callback' | 'calculator'
  name?: string
  phone: string
  email?: string
  city?: string
  address?: string
  comment?: string
  preferredTime?: string
  urgent?: boolean
  consent: boolean
  utm?: Record<string, string>
  calcSnapshot?: CalcResult & { input: CalcInput }
  ceilingSlug?: string
  photoFiles?: string[]
}

export interface OrderItem {
  productId: string
  slug: string
  title: string
  price: number
  quantity: number
  sku: string
}

export interface OrderPayload {
  items: OrderItem[]
  name: string
  phone: string
  email: string
  delivery: 'pickup' | 'courier' | 'delivery'
  address?: string
  payment: 'online' | 'cash'
  comment?: string
  consent: boolean
}

export interface ApiResponse<T> {
  success: boolean
  data?: T
  error?: string
  message?: string
}
