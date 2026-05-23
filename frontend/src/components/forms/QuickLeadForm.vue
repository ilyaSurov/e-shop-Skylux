<script setup lang="ts">
import { ref } from 'vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import { createLead } from '@/api/leads'
import { formatPhone, isValidPhone } from '@/composables/usePhoneMask'
import { getUtmParams } from '@/composables/useUtm'

const emit = defineEmits<{ success: [] }>()

const name = ref('')
const phone = ref('')
const city = ref('')
const comment = ref('')
const consent = ref(false)
const errors = ref<Record<string, string>>({})
const loading = ref(false)

function onPhone(v: string | number) {
  phone.value = formatPhone(String(v))
}

async function submit() {
  const e: Record<string, string> = {}
  if (!name.value.trim()) e.name = 'Укажите имя'
  if (!isValidPhone(phone.value)) e.phone = 'Укажите телефон'
  if (!consent.value) e.consent = 'Необходимо согласие'
  errors.value = e
  if (Object.keys(e).length) return
  loading.value = true
  try {
    await createLead({
      type: 'quick',
      name: name.value,
      phone: phone.value,
      city: city.value || undefined,
      comment: comment.value || undefined,
      consent: consent.value,
      utm: getUtmParams(),
    })
    emit('success')
    name.value = ''
    phone.value = ''
    city.value = ''
    comment.value = ''
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <form class="lead-form" @submit.prevent="submit">
    <BaseInput v-model="name" label="Имя" required :error="errors.name" />
    <BaseInput :model-value="phone" label="Телефон" required :error="errors.phone" @update:model-value="onPhone" />
    <BaseInput v-model="city" label="Город" />
    <BaseInput v-model="comment" label="Комментарий" />
    <label class="check">
      <input v-model="consent" type="checkbox" />
      <span>Согласен на обработку персональных данных</span>
    </label>
    <p v-if="errors.consent" class="err">{{ errors.consent }}</p>
    <BaseButton type="submit" block :disabled="loading">{{ loading ? 'Отправка…' : 'Отправить заявку' }}</BaseButton>
  </form>
</template>

<style scoped>
.lead-form {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.check {
  display: flex;
  gap: 8px;
  font-size: 14px;
  align-items: flex-start;
}
.err {
  color: var(--color-error);
  font-size: 13px;
}
</style>
