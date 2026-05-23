import type {
  BlogPost,
  CeilingProduct,
  CeilingType,
  ComplexityLevel,
  GalleryItem,
  MaterialProduct,
} from '@/types'
import { resolveMediaUrl } from '@/utils/media'

function str(v: unknown, fallback = ''): string {
  if (typeof v === 'string') return v
  if (v == null) return fallback
  return String(v)
}

function num(v: unknown, fallback = 0): number {
  if (typeof v === 'number' && !Number.isNaN(v)) return v
  if (typeof v === 'string' && v !== '') {
    const n = Number(v)
    if (!Number.isNaN(n)) return n
  }
  return fallback
}

function bool(v: unknown, fallback = false): boolean {
  if (typeof v === 'boolean') return v
  if (v === 'true') return true
  if (v === 'false') return false
  return fallback
}

function imagePathFrom(raw: Record<string, unknown>): string {
  const path = str(raw.imagePath) || str(raw.imageUrl)
  return resolveMediaUrl(path)
}

const CEILING_TYPES: CeilingType[] = [
  'matte',
  'glossy',
  'satin',
  'floating',
  'multilevel',
  'photoprint',
]

function ceilingType(v: unknown): CeilingType {
  const s = str(v, 'matte')
  return CEILING_TYPES.includes(s as CeilingType) ? (s as CeilingType) : 'matte'
}

function complexity(v: unknown): ComplexityLevel {
  const s = str(v, 'simple')
  if (s === 'medium' || s === 'complex') return s
  return 'simple'
}

/** Нормализация ответа API (payload в корне) под типы витрины. */
export function normalizeCeiling(raw: Record<string, unknown>): CeilingProduct {
  const colors = Array.isArray(raw.colors)
    ? raw.colors.map((c) => str(c)).filter(Boolean)
    : []
  const galleryPaths = Array.isArray(raw.galleryPaths)
    ? raw.galleryPaths.map((p) => resolveMediaUrl(str(p))).filter(Boolean)
    : []
  const specs =
    raw.specs && typeof raw.specs === 'object' && !Array.isArray(raw.specs)
      ? Object.fromEntries(
          Object.entries(raw.specs as Record<string, unknown>).map(([k, v]) => [k, str(v)]),
        )
      : {}

  return {
    id: str(raw.id),
    slug: str(raw.slug),
    title: str(raw.title),
    type: ceilingType(raw.type),
    description: str(raw.description),
    material: str(raw.material),
    installInfo: str(raw.installInfo),
    colors,
    pricePerM2Min: num(raw.pricePerM2Min),
    pricePerM2Max: num(raw.pricePerM2Max, num(raw.pricePerM2Min)),
    complexity: complexity(raw.complexity),
    popular: bool(raw.popular),
    isNew: bool(raw.isNew),
    imagePath: imagePathFrom(raw),
    galleryPaths,
    specs,
  }
}

export function normalizeMaterial(raw: Record<string, unknown>): MaterialProduct {
  const specs =
    raw.specs && typeof raw.specs === 'object' && !Array.isArray(raw.specs)
      ? Object.fromEntries(
          Object.entries(raw.specs as Record<string, unknown>).map(([k, v]) => [k, str(v)]),
        )
      : {}
  const packOptions = Array.isArray(raw.packOptions)
    ? raw.packOptions.map((o) => {
        const item = o as Record<string, unknown>
        return {
          label: str(item.label),
          multiplier: num(item.multiplier, 1),
        }
      })
    : undefined

  const old = raw.oldPrice != null ? num(raw.oldPrice) : undefined

  return {
    id: str(raw.id),
    slug: str(raw.slug),
    title: str(raw.title),
    sku: str(raw.sku),
    description: str(raw.description),
    price: num(raw.price),
    oldPrice: old,
    inStock: bool(raw.inStock, true),
    stockCount: num(raw.stockCount),
    category: str(raw.category),
    packOptions,
    imagePath: imagePathFrom(raw),
    specs,
  }
}

export function normalizeBlogPost(raw: Record<string, unknown>): BlogPost {
  return {
    id: str(raw.id),
    slug: str(raw.slug),
    title: str(raw.title),
    excerpt: str(raw.excerpt),
    content: str(raw.content),
    publishedAt: str(raw.publishedAt),
    imagePath: imagePathFrom(raw),
    metaTitle: raw.metaTitle != null ? str(raw.metaTitle) : undefined,
    metaDescription:
      raw.metaDescription != null ? str(raw.metaDescription) : undefined,
  }
}

export function normalizeGalleryItem(raw: Record<string, unknown>): GalleryItem {
  return {
    id: str(raw.id),
    title: str(raw.title),
    roomType: str(raw.roomType),
    ceilingType: ceilingType(raw.ceilingType),
    imagePath: imagePathFrom(raw),
  }
}
