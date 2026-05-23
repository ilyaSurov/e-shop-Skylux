import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { CUSTOMER_TOKEN_KEY } from '@/api/client'
import { fetchMe, login as apiLogin, register as apiRegister, type AuthUser } from '@/api/auth'
import { useCartStore } from '@/stores/cart'

const USER_KEY = 'skylux-customer-user'

function loadUser(): AuthUser | null {
  try {
    const raw = localStorage.getItem(USER_KEY)
    return raw ? (JSON.parse(raw) as AuthUser) : null
  } catch {
    return null
  }
}

export const useAuthStore = defineStore('auth', () => {
  const token = ref<string | null>(localStorage.getItem(CUSTOMER_TOKEN_KEY))
  const user = ref<AuthUser | null>(loadUser())
  const bootstrapped = ref(false)
  const authError = ref<string | null>(null)

  const isAuthenticated = computed(() => !!token.value && !!user.value && user.value.role === 'customer')

  function persist(accessToken: string, nextUser: AuthUser) {
    if (nextUser.role !== 'customer') {
      throw new Error('Этот аккаунт предназначен для админ-панели, не для витрины')
    }
    token.value = accessToken
    user.value = nextUser
    localStorage.setItem(CUSTOMER_TOKEN_KEY, accessToken)
    localStorage.setItem(USER_KEY, JSON.stringify(nextUser))
    authError.value = null
  }

  function clear() {
    token.value = null
    user.value = null
    localStorage.removeItem(CUSTOMER_TOKEN_KEY)
    localStorage.removeItem(USER_KEY)
  }

  async function bootstrap() {
    if (!token.value) {
      bootstrapped.value = true
      return
    }
    try {
      const me = await fetchMe(token.value)
      if (me.role !== 'customer') {
        clear()
      } else {
        user.value = { ...me, name: me.name || user.value?.name }
        localStorage.setItem(USER_KEY, JSON.stringify(user.value))
        const cart = useCartStore()
        await cart.loadFromServer()
      }
    } catch {
      clear()
    } finally {
      bootstrapped.value = true
    }
  }

  async function login(email: string, password: string) {
    authError.value = null
    const res = await apiLogin(email, password)
    persist(res.accessToken, res.user)
    const cart = useCartStore()
    await cart.syncAfterLogin()
    return res.user
  }

  async function register(email: string, password: string, name?: string) {
    authError.value = null
    const res = await apiRegister(email, password, name)
    persist(res.accessToken, res.user)
    const cart = useCartStore()
    await cart.syncAfterLogin()
    return res.user
  }

  function logout() {
    const cart = useCartStore()
    cart.onLogout()
    clear()
  }

  return {
    token,
    user,
    bootstrapped,
    authError,
    isAuthenticated,
    bootstrap,
    login,
    register,
    logout,
    clear,
  }
})
