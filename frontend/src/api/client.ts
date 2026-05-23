/** API URL: use `/api/v1` с Vite proxy → http://localhost:8080 или полный URL бэкенда */
const API_BASE = import.meta.env.VITE_API_BASE_URL ?? '/api/v1'

const USE_STUBS = import.meta.env.VITE_USE_API_STUBS !== 'false'

function delay(ms = 400): Promise<void> {
  return new Promise((r) => setTimeout(r, ms))
}

export interface ApiEnvelope<T> {
  success: boolean
  data?: T
  message?: string
  error?: { code?: string; message?: string; fields?: Record<string, string> }
}

/** Разворачивает success/data от бекенда (формат BackendAPISpecification). */
export async function apiJson<T>(
  path: string,
  options?: RequestInit,
): Promise<ApiEnvelope<T>> {
  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(options?.headers as Record<string, string>),
    },
  })
  const body = (await res.json()) as ApiEnvelope<T>
  return body
}

export async function apiData<T>(path: string, options?: RequestInit): Promise<T> {
  const envelope = await apiJson<T>(path, options)
  if (!envelope.success || envelope.data === undefined) {
    const msg =
      envelope.error?.message ??
      envelope.error?.code ??
      (typeof envelope.error === 'object' ? 'API error' : 'API error')
    throw new Error(msg)
  }
  return envelope.data
}

const CUSTOMER_TOKEN_KEY = 'skylux-customer-token'

export function getCustomerToken(): string | null {
  return localStorage.getItem(CUSTOMER_TOKEN_KEY)
}

export function authHeaders(): Record<string, string> {
  const token = getCustomerToken()
  return token ? { Authorization: `Bearer ${token}` } : {}
}

/** Запрос с Bearer-токеном покупателя (если есть). */
export async function apiDataAuth<T>(path: string, options?: RequestInit): Promise<T> {
  return apiData<T>(path, {
    ...options,
    headers: {
      ...authHeaders(),
      ...(options?.headers as Record<string, string>),
    },
  })
}

/** Публичный запрос с опциональной авторизацией (заказы/заявки под сессией). */
export async function apiDataOptionalAuth<T>(path: string, options?: RequestInit): Promise<T> {
  return apiData<T>(path, {
    ...options,
    headers: {
      ...authHeaders(),
      ...(options?.headers as Record<string, string>),
    },
  })
}

export { CUSTOMER_TOKEN_KEY }

/** @deprecated прямой fetch без обёртки — предпочтительно apiData / apiJson */
export async function apiFetch<T>(path: string, options?: RequestInit): Promise<T> {
  return apiData<T>(path, options)
}

export { USE_STUBS, delay, API_BASE }
