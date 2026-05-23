import type { CartLine } from '@/stores/cart'
import { apiDataAuth } from './client'

export interface AccountOrder {
  id: string
  orderNumber: string
  status: string
  total: number
  createdAt: string
}

export interface AccountLead {
  id: string
  status: string
  leadType: string
  name?: string
  phone: string
  ceilingSlug?: string
  createdAt: string
}

function toCartPayload(items: CartLine[]) {
  return items.map((i) => ({
    productId: i.productId || undefined,
    slug: i.slug,
    title: i.title,
    sku: i.sku,
    price: i.price,
    quantity: i.quantity,
  }))
}

export function fetchMyOrders() {
  return apiDataAuth<AccountOrder[]>('/me/orders')
}

export function fetchMyLeads() {
  return apiDataAuth<AccountLead[]>('/me/leads')
}

export function syncCart(items: CartLine[]) {
  return apiDataAuth<CartLine[]>('/me/cart/sync', {
    method: 'POST',
    body: JSON.stringify({ items: toCartPayload(items) }),
  })
}

export function saveCart(items: CartLine[]) {
  return apiDataAuth<{ ok: boolean }>('/me/cart', {
    method: 'PUT',
    body: JSON.stringify({ items: toCartPayload(items) }),
  })
}

export function fetchServerCart() {
  return apiDataAuth<
    { slug: string; title: string; sku: string; price: number; quantity: number; productId?: string }[]
  >('/me/cart')
}
