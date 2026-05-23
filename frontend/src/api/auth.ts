import { apiData } from './client'

export type CustomerRole = 'customer'

export interface AuthUser {
  id: string
  email: string
  role: string
  name?: string
}

export interface AuthResult {
  accessToken: string
  user: AuthUser
}

export function login(email: string, password: string) {
  return apiData<AuthResult & { admin?: AuthUser }>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email: email.trim().toLowerCase(), password }),
  }).then((data) => ({
    accessToken: data.accessToken,
    user: data.user ?? data.admin!,
  }))
}

export function register(email: string, password: string, name?: string) {
  return apiData<AuthResult>('/auth/register', {
    method: 'POST',
    body: JSON.stringify({
      email: email.trim().toLowerCase(),
      password,
      name: name?.trim() || undefined,
    }),
  })
}

export function fetchMe(token: string) {
  return apiData<AuthUser>('/auth/me', {
    headers: { Authorization: `Bearer ${token}` },
  })
}
