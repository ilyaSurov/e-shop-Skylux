<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import { fetchMyLeads, fetchMyOrders, type AccountLead, type AccountOrder } from '@/api/account'
import { USE_STUBS } from '@/api/client'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

const mode = ref<'login' | 'register'>('login')
const email = ref('')
const password = ref('')
const name = ref('')
const formError = ref('')
const loading = ref(false)

const tab = ref<'orders' | 'leads'>('orders')
const orders = ref<AccountOrder[]>([])
const leads = ref<AccountLead[]>([])
const dataLoading = ref(false)
const dataError = ref('')
const authHint = ref('')

const orderStatusLabels: Record<string, string> = {
  new: 'Новый',
  confirmed: 'Подтверждён',
  shipped: 'Отправлен',
  completed: 'Выполнен',
  cancelled: 'Отменён',
}

const leadStatusLabels: Record<string, string> = {
  new: 'Новая',
  contacted: 'На связи',
  scheduled: 'Запланирована',
  done: 'Выполнена',
  cancelled: 'Отменена',
}

const leadTypeLabels: Record<string, string> = {
  quick: 'Быстрая заявка',
  callback: 'Обратный звонок',
  calculator: 'Расчёт с калькулятора',
  ceiling: 'Заявка на потолок',
}

function formatDate(iso: string) {
  return new Date(iso).toLocaleString('ru-RU', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function formatMoney(n: number) {
  return new Intl.NumberFormat('ru-RU').format(n)
}

const displayName = computed(() => auth.user?.name || auth.user?.email || '')

onMounted(() => {
  if (route.hash === '#register') mode.value = 'register'
  if (route.query.intent === 'review') {
    authHint.value = 'Войдите или зарегистрируйтесь, чтобы оставить отзыв на сайте.'
  }
  if (auth.isAuthenticated) loadCabinetData()
})

watch(
  () => auth.isAuthenticated,
  (ok) => {
    if (ok) loadCabinetData()
  },
)

async function submitAuth() {
  formError.value = ''
  loading.value = true
  try {
    if (mode.value === 'login') {
      await auth.login(email.value, password.value)
    } else {
      if (password.value.length < 8) {
        formError.value = 'Пароль — минимум 8 символов'
        return
      }
      await auth.register(email.value, password.value, name.value)
    }
    password.value = ''
    await loadCabinetData()
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
    if (redirect.startsWith('/')) {
      await router.push(redirect + (route.query.intent === 'review' ? '#reviews' : ''))
    } else {
      router.replace({ name: 'account' })
    }
  } catch (e) {
    formError.value = e instanceof Error ? e.message : 'Ошибка авторизации'
  } finally {
    loading.value = false
  }
}

async function loadCabinetData() {
  if (!auth.isAuthenticated) return
  if (USE_STUBS) {
    orders.value = []
    leads.value = []
    return
  }
  dataLoading.value = true
  dataError.value = ''
  try {
    const [o, l] = await Promise.all([fetchMyOrders(), fetchMyLeads()])
    orders.value = o
    leads.value = l
  } catch (e) {
    dataError.value = e instanceof Error ? e.message : 'Не удалось загрузить данные'
  } finally {
    dataLoading.value = false
  }
}

function logout() {
  auth.logout()
  orders.value = []
  leads.value = []
}
</script>

<template>
  <div class="page container account">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Личный кабинет' }]" />
    <h1 class="page-title">Личный кабинет</h1>

    <template v-if="!auth.isAuthenticated">
      <div class="auth-card">
        <div class="auth-tabs" role="tablist">
          <button
            type="button"
            class="auth-tab"
            :class="{ 'auth-tab--active': mode === 'login' }"
            @click="mode = 'login'"
          >
            Вход
          </button>
          <button
            type="button"
            class="auth-tab"
            :class="{ 'auth-tab--active': mode === 'register' }"
            @click="mode = 'register'"
          >
            Регистрация
          </button>
        </div>

        <p v-if="authHint" class="auth-hint">{{ authHint }}</p>
        <p class="page-lead">
          {{
            mode === 'login'
              ? 'Войдите, чтобы видеть заказы и заявки, оформленные под вашим аккаунтом.'
              : 'Создайте аккаунт по email — заказы и заявки будут привязаны к профилю.'
          }}
        </p>

        <form class="form" @submit.prevent="submitAuth">
          <BaseInput v-model="email" label="Email" type="email" autocomplete="email" required />
          <BaseInput
            v-if="mode === 'register'"
            v-model="name"
            label="Имя"
            autocomplete="name"
          />
          <BaseInput
            v-model="password"
            label="Пароль"
            type="password"
            :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
            required
          />
          <p v-if="formError" class="form-error">{{ formError }}</p>
          <BaseButton type="submit" block :disabled="loading">
            {{ loading ? 'Подождите…' : mode === 'login' ? 'Войти' : 'Зарегистрироваться' }}
          </BaseButton>
        </form>
      </div>
    </template>

    <template v-else>
      <div class="cabinet-head">
        <p class="welcome">Здравствуйте, <strong>{{ displayName }}</strong></p>
        <BaseButton variant="secondary" @click="logout">Выйти</BaseButton>
      </div>

      <p class="hint">
        Здесь отображаются заказы материалов и заявки на потолки, оформленные, пока вы были авторизованы.
      </p>

      <div class="cabinet-tabs">
        <button
          type="button"
          class="cabinet-tab"
          :class="{ 'cabinet-tab--active': tab === 'orders' }"
          @click="tab = 'orders'"
        >
          Заказы ({{ orders.length }})
        </button>
        <button
          type="button"
          class="cabinet-tab"
          :class="{ 'cabinet-tab--active': tab === 'leads' }"
          @click="tab = 'leads'"
        >
          Заявки ({{ leads.length }})
        </button>
      </div>

      <p v-if="dataLoading" class="muted">Загрузка…</p>
      <p v-else-if="dataError" class="form-error">{{ dataError }}</p>

      <div v-else-if="tab === 'orders'" class="list">
        <p v-if="!orders.length" class="empty">У вас пока нет заказов, оформленных под этим аккаунтом.</p>
        <article v-for="o in orders" :key="o.id" class="list-card">
          <div class="list-card__row">
            <span class="list-card__title">{{ o.orderNumber }}</span>
            <span class="badge">{{ orderStatusLabels[o.status] ?? o.status }}</span>
          </div>
          <p class="list-card__meta">{{ formatDate(o.createdAt) }} · {{ formatMoney(o.total) }} ₽</p>
        </article>
      </div>

      <div v-else class="list">
        <p v-if="!leads.length" class="empty">Заявок пока нет.</p>
        <article v-for="l in leads" :key="l.id" class="list-card">
          <div class="list-card__row">
            <span class="list-card__title">{{ leadTypeLabels[l.leadType] ?? l.leadType }}</span>
            <span class="badge">{{ leadStatusLabels[l.status] ?? l.status }}</span>
          </div>
          <p class="list-card__meta">{{ formatDate(l.createdAt) }} · {{ l.phone }}</p>
          <p v-if="l.ceilingSlug" class="list-card__sub">Потолок: {{ l.ceilingSlug }}</p>
        </article>
      </div>
    </template>
  </div>
</template>

<style scoped>
.account {
  max-width: 720px;
}

.auth-hint {
  padding: 12px 14px;
  margin-bottom: 12px;
  background: var(--color-surface);
  border-radius: var(--radius-md);
  font-size: 14px;
  color: var(--color-primary);
}

.auth-card,
.list-card {
  background: var(--color-white);
  padding: 24px;
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-soft);
}

.auth-tabs,
.cabinet-tabs {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.auth-tab,
.cabinet-tab {
  flex: 1;
  padding: 10px 16px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  background: var(--color-bg);
  cursor: pointer;
  font-weight: 600;
  font-size: 14px;
}

.auth-tab--active,
.cabinet-tab--active {
  background: var(--color-primary);
  color: #fff;
  border-color: var(--color-primary);
}

.form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 16px;
}

.form-error {
  color: var(--color-danger, #c0392b);
  font-size: 14px;
}

.cabinet-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 8px;
  flex-wrap: wrap;
}

.welcome {
  font-size: 18px;
}

.hint {
  color: var(--color-muted);
  font-size: 14px;
  margin-bottom: 20px;
}

.list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.list-card__row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 12px;
}

.list-card__title {
  font-weight: 600;
}

.list-card__meta,
.list-card__sub {
  margin-top: 6px;
  font-size: 14px;
  color: var(--color-muted);
}

.badge {
  font-size: 12px;
  padding: 4px 10px;
  border-radius: 999px;
  background: var(--color-surface);
  white-space: nowrap;
}

.empty,
.muted {
  color: var(--color-muted);
  padding: 16px 0;
}
</style>
