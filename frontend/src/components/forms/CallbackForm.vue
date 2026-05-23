<script setup lang="ts">
import { ref } from 'vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import { requestCallback } from '@/api/leads'
import { formatPhone, isValidPhone } from '@/composables/usePhoneMask'

const emit = defineEmits<{ success: [] }>()

const phone = ref('')
const urgent = ref(false)
const error = ref('')
const loading = ref(false)

function onPhone(v: string | number) {
  phone.value = formatPhone(String(v))
}

async function submit() {
  if (!isValidPhone(phone.value)) {
    error.value = 'Укажите корректный телефон'
    return
  }
  loading.value = true
  try {
    await requestCallback(phone.value, urgent.value)
    emit('success')
    phone.value = ''
    urgent.value = false
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <form class="callback" @submit.prevent="submit">
    <BaseInput :model-value="phone" label="Телефон" required :error="error" @update:model-value="onPhone" />
    <label class="check">
      <input v-model="urgent" type="checkbox" />
      <span>Срочный звонок</span>
    </label>
    <BaseButton type="submit" block :disabled="loading">Перезвоните мне</BaseButton>
  </form>
</template>

<style scoped>
.callback {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.check {
  display: flex;
  gap: 8px;
  font-size: 14px;
}
</style>
