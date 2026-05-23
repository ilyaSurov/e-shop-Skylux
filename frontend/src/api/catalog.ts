import type { ApiResponse, BlogPost, CeilingProduct, GalleryItem, MaterialProduct } from '@/types'
import { blogPosts, ceilings, galleryItems, materials } from '@/data/mock'
import {
  normalizeBlogPost,
  normalizeCeiling,
  normalizeGalleryItem,
  normalizeMaterial,
} from './normalize'
import { USE_STUBS, apiData, delay } from './client'

function asRecordList(data: unknown): Record<string, unknown>[] {
  if (!Array.isArray(data)) return []
  return data.filter((x) => x && typeof x === 'object') as Record<string, unknown>[]
}

function asRecord(data: unknown): Record<string, unknown> | null {
  if (!data || typeof data !== 'object' || Array.isArray(data)) return null
  return data as Record<string, unknown>
}

export async function fetchCeilings(): Promise<ApiResponse<CeilingProduct[]>> {
  if (USE_STUBS) {
    await delay(300)
    console.info('[API STUB] GET /ceilings')
    return { success: true, data: ceilings }
  }
  try {
    const raw = await apiData<unknown>('/ceilings')
    return { success: true, data: asRecordList(raw).map(normalizeCeiling) }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}

export async function fetchCeilingBySlug(slug: string): Promise<ApiResponse<CeilingProduct | null>> {
  if (USE_STUBS) {
    await delay(200)
    const item = ceilings.find((c) => c.slug === slug) ?? null
    console.info('[API STUB] GET /ceilings/' + slug)
    return { success: true, data: item }
  }
  try {
    const raw = await apiData<unknown>(`/ceilings/${encodeURIComponent(slug)}`)
    const rec = asRecord(raw)
    return { success: true, data: rec ? normalizeCeiling(rec) : null }
  } catch {
    return { success: true, data: null }
  }
}

export async function fetchMaterials(category?: string): Promise<ApiResponse<MaterialProduct[]>> {
  if (USE_STUBS) {
    await delay(300)
    let list = materials
    if (category) list = list.filter((m) => m.category === category)
    console.info('[API STUB] GET /products', { category })
    return { success: true, data: list }
  }
  try {
    const q = category ? `?category=${encodeURIComponent(category)}` : ''
    const raw = await apiData<unknown>(`/products${q}`)
    return { success: true, data: asRecordList(raw).map(normalizeMaterial) }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}

export async function fetchMaterialBySlug(slug: string): Promise<ApiResponse<MaterialProduct | null>> {
  if (USE_STUBS) {
    await delay(200)
    const item = materials.find((m) => m.slug === slug) ?? null
    console.info('[API STUB] GET /products/' + slug)
    return { success: true, data: item }
  }
  try {
    const raw = await apiData<unknown>(`/products/${encodeURIComponent(slug)}`)
    const rec = asRecord(raw)
    return { success: true, data: rec ? normalizeMaterial(rec) : null }
  } catch {
    return { success: true, data: null }
  }
}

export async function fetchBlogPosts(): Promise<ApiResponse<BlogPost[]>> {
  if (USE_STUBS) {
    await delay(250)
    return { success: true, data: blogPosts }
  }
  try {
    const raw = await apiData<unknown>('/blog/posts')
    return { success: true, data: asRecordList(raw).map(normalizeBlogPost) }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}

export async function fetchBlogPost(slug: string): Promise<ApiResponse<BlogPost | null>> {
  if (USE_STUBS) {
    await delay(200)
    return { success: true, data: blogPosts.find((p) => p.slug === slug) ?? null }
  }
  try {
    const raw = await apiData<unknown>(`/blog/posts/${encodeURIComponent(slug)}`)
    const rec = asRecord(raw)
    return { success: true, data: rec ? normalizeBlogPost(rec) : null }
  } catch {
    return { success: true, data: null }
  }
}

export async function fetchGallery(): Promise<ApiResponse<GalleryItem[]>> {
  if (USE_STUBS) {
    await delay(250)
    return { success: true, data: galleryItems }
  }
  try {
    const raw = await apiData<unknown>('/gallery')
    return { success: true, data: asRecordList(raw).map(normalizeGalleryItem) }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}
