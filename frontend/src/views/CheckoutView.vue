<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import { createOrder } from '@/api/orders'
import { formatPhone, isValidPhone } from '@/composables/usePhoneMask'
import { useCartStore } from '@/stores/cart'

const cart = useCartStore()
const auth = useAuthStore()
const router = useRouter()

function fillFromProfile() {
  if (!auth.user) return
  if (!email.value && auth.user.email) email.value = auth.user.email
  if (!name.value && auth.user.name) name.value = auth.user.name
}

onMounted(fillFromProfile)
watch(() => auth.user, fillFromProfile)

const name = ref('')
const phone = ref('')
const email = ref('')
const delivery = ref<'pickup' | 'courier' | 'delivery'>('courier')
const address = ref('')
const payment = ref<'online' | 'cash'>('online')
const comment = ref('')
const consent = ref(false)
const errors = ref<Record<string, string>>({})
const loading = ref(false)

function onPhone(v: string | number) {
  phone.value = formatPhone(String(v))
}

async function submit() {
  if (!cart.items.length) {
    router.push('/materials')
    return
  }
  const e: Record<string, string> = {}
  if (!name.value.trim()) e.name = 'Укажите имя'
  if (!isValidPhone(phone.value)) e.phone = 'Укажите телефон'
  if (!email.value.includes('@')) e.email = 'Укажите email'
  if (delivery.value !== 'pickup' && !address.value.trim()) e.address = 'Укажите адрес'
  if (!consent.value) e.consent = 'Необходимо согласие'
  errors.value = e
  if (Object.keys(e).length) return

  loading.value = true
  try {
    const res = await createOrder({
      items: cart.items.map((i) => ({
        productId: i.productId,
        slug: i.slug,
        title: i.title,
        price: i.price,
        quantity: i.quantity,
        sku: i.sku,
      })),
      name: name.value,
      phone: phone.value,
      email: email.value,
      delivery: delivery.value,
      address: address.value || undefined,
      payment: payment.value,
      comment: comment.value || undefined,
      consent: consent.value,
    })
    cart.clear()
    router.push({ name: 'order-success', query: { id: res.data?.orderId } })
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="page container checkout">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Корзина', to: '/cart' }, { label: 'Оформление' }]" />
    <h1 class="page-title">Оформление заказа</h1>
    <p class="summary">Товаров: {{ cart.totalCount }} · Сумма: {{ cart.totalSum }} ₽</p>
    <form class="form" @submit.prevent="submit">
      <BaseInput v-model="name" label="Имя" required :error="errors.name" />
      <BaseInput :model-value="phone" label="Телефон" required :error="errors.phone" @update:model-value="onPhone" />
      <BaseInput v-model="email" label="Email" type="email" required :error="errors.email" />
      <BaseSelect
        v-model="delivery"
        label="Доставка"
        :options="[
          { value: 'pickup', label: 'Самовывоз' },
          { value: 'courier', label: 'Курьер' },
          { value: 'delivery', label: 'Доставка по региону' },
        ]"
      />
      <BaseInput v-if="delivery !== 'pickup'" v-model="address" label="Адрес доставки" :error="errors.address" />
      <BaseSelect
        v-model="payment"
        label="Оплата"
        :options="[
          { value: 'online', label: 'Онлайн (заглушка)' },
          { value: 'cash', label: 'При получении' },
        ]"
      />
      <BaseInput v-model="comment" label="Комментарий к заказу" />
      <label class="check">
        <input v-model="consent" type="checkbox" />
        <span>Согласен на обработку персональных данных</span>
      </label>
      <p v-if="errors.consent" class="err">{{ errors.consent }}</p>
      <BaseButton type="submit" block :disabled="loading">{{ loading ? 'Оформление…' : 'Подтвердить заказ' }}</BaseButton>
    </form>
  </div>
</template>

<style scoped>
.checkout {
  max-width: 520px;
}
.summary {
  color: var(--color-muted);
  margin-bottom: 24px;
}
.form {
  display: flex;
  flex-direction: column;
  gap: 12px;
  background: var(--color-white);
  padding: 24px;
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-soft);
}
.check {
  display: flex;
  gap: 8px;
  font-size: 14px;
}
.err {
  color: var(--color-error);
  font-size: 13px;
}
</style>
