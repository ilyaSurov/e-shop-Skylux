import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import type { MaterialProduct } from '@/types'
import { fetchServerCart, saveCart, syncCart } from '@/api/account'
import { getCustomerToken } from '@/api/client'
import { USE_STUBS } from '@/api/client'

export interface CartLine {
  productId: string
  slug: string
  title: string
  sku: string
  price: number
  quantity: number
}

const GUEST_CART_KEY = 'skylux-guest-cart'
let saveTimer: ReturnType<typeof setTimeout> | null = null

function loadGuestCart(): CartLine[] {
  try {
    const raw = localStorage.getItem(GUEST_CART_KEY)
    if (!raw) return []
    const parsed = JSON.parse(raw) as CartLine[]
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

function persistGuestCart(items: CartLine[]) {
  localStorage.setItem(GUEST_CART_KEY, JSON.stringify(items))
}

function serverLinesToCart(
  rows: { slug: string; title: string; sku: string; price: number; quantity: number; productId?: string }[],
): CartLine[] {
  return rows.map((r) => ({
    productId: r.productId ?? '',
    slug: r.slug,
    title: r.title,
    sku: r.sku ?? '',
    price: Number(r.price),
    quantity: r.quantity,
  }))
}

export const useCartStore = defineStore('cart', () => {
  const items = ref<CartLine[]>(loadGuestCart())

  const totalCount = computed(() => items.value.reduce((s, i) => s + i.quantity, 0))
  const totalSum = computed(() => items.value.reduce((s, i) => s + i.price * i.quantity, 0))

  function isLoggedIn() {
    return !!getCustomerToken()
  }

  function scheduleServerSave() {
    if (!isLoggedIn() || USE_STUBS) return
    if (saveTimer) clearTimeout(saveTimer)
    saveTimer = setTimeout(() => {
      saveCart(items.value).catch(() => {})
    }, 400)
  }

  watch(
    items,
    (val) => {
      if (!isLoggedIn()) {
        persistGuestCart(val)
      } else {
        scheduleServerSave()
      }
    },
    { deep: true },
  )

  function add(product: MaterialProduct, qty = 1) {
    const existing = items.value.find((i) => i.productId === product.id || i.slug === product.slug)
    if (existing) {
      existing.quantity += qty
    } else {
      items.value.push({
        productId: product.id,
        slug: product.slug,
        title: product.title,
        sku: product.sku,
        price: product.price,
        quantity: qty,
      })
    }
  }

  function setQuantity(productId: string, quantity: number) {
    const line = items.value.find((i) => i.productId === productId)
    if (!line) return
    if (quantity <= 0) remove(productId)
    else line.quantity = quantity
  }

  function remove(productId: string) {
    items.value = items.value.filter((i) => i.productId !== productId)
  }

  function clear() {
    items.value = []
  }

  function applyLines(lines: CartLine[]) {
    items.value = lines
  }

  async function syncAfterLogin() {
    if (USE_STUBS) return
    const guestSnapshot = [...items.value]
    try {
      const merged = await syncCart(guestSnapshot)
      applyLines(serverLinesToCart(merged))
      localStorage.removeItem(GUEST_CART_KEY)
    } catch {
      /* оставляем локальную корзину */
    }
  }

  async function loadFromServer() {
    if (USE_STUBS || !isLoggedIn()) return
    try {
      const rows = await fetchServerCart()
      if (rows.length) {
        applyLines(serverLinesToCart(rows))
      }
    } catch {
      /* ignore */
    }
  }

  function onLogout() {
    persistGuestCart(items.value)
  }

  return {
    items,
    totalCount,
    totalSum,
    add,
    setQuantity,
    remove,
    clear,
    syncAfterLogin,
    loadFromServer,
    onLogout,
  }
})
