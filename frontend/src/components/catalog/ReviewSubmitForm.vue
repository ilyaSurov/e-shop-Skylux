<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import IconStar from '@/components/icons/IconStar.vue'
import { submitReview } from '@/api/reviews'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()

function tryOpenAfterAuth() {
  if (auth.isAuthenticated && route.hash === '#reviews') {
    open.value = true
  }
}

onMounted(tryOpenAfterAuth)
watch(() => auth.isAuthenticated, (ok) => {
  if (ok) tryOpenAfterAuth()
})

const open = ref(false)
const rating = ref(5)
const city = ref('')
const text = ref('')
const loading = ref(false)
const error = ref('')
const success = ref(false)

function goToLogin() {
  router.push({
    name: 'account',
    query: {
      redirect: '/',
      intent: 'review',
    },
    hash: '#login',
  })
}

function onWriteClick() {
  if (!auth.isAuthenticated) {
    goToLogin()
    return
  }
  open.value = true
  error.value = ''
  success.value = false
}

async function onSubmit() {
  if (!auth.isAuthenticated) {
    goToLogin()
    return
  }
  const trimmed = text.value.trim()
  if (trimmed.length < 10) {
    error.value = 'Напишите отзыв не короче 10 символов'
    return
  }
  if (rating.value < 1 || rating.value > 5) {
    error.value = 'Выберите оценку от 1 до 5'
    return
  }

  loading.value = true
  error.value = ''
  try {
    await submitReview({
      text: trimmed,
      rating: rating.value,
      city: city.value.trim() || undefined,
    })
    success.value = true
    open.value = false
    text.value = ''
    city.value = ''
    rating.value = 5
    emit('submitted')
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'Не удалось отправить отзыв'
  } finally {
    loading.value = false
  }
}

const emit = defineEmits<{ submitted: [] }>()
</script>

<template>
  <div class="review-form-wrap">
    <BaseButton v-if="!open && !success" variant="secondary" @click="onWriteClick">
      Оставить отзыв
    </BaseButton>

    <p v-if="success" class="review-form-ok">
      Спасибо! Отзыв отправлен на модерацию и появится на сайте после проверки.
    </p>

    <form v-if="open" class="review-form" @submit.prevent="onSubmit">
      <p class="review-form-lead">Вы вошли как {{ auth.user?.email }}</p>

      <div class="review-form-stars">
        <span class="review-form-label">Оценка</span>
        <div class="stars" role="group" aria-label="Оценка">
          <button
            v-for="n in 5"
            :key="n"
            type="button"
            class="star-btn"
            :class="{ 'star-btn--on': n <= rating }"
            :aria-label="`${n} из 5`"
            :aria-pressed="n <= rating"
            @click="rating = n"
          >
            <IconStar />
          </button>
        </div>
      </div>

      <BaseInput v-model="city" label="Город (необязательно)" />
      <label class="field">
        <span class="review-form-label">Текст отзыва</span>
        <textarea v-model="text" class="textarea" rows="4" required minlength="10" placeholder="Расскажите о вашем опыте…" />
      </label>

      <p v-if="error" class="review-form-error">{{ error }}</p>

      <div class="review-form-actions">
        <BaseButton type="submit" :disabled="loading">
          {{ loading ? 'Отправка…' : 'Отправить' }}
        </BaseButton>
        <BaseButton type="button" variant="secondary" @click="open = false">Отмена</BaseButton>
      </div>
    </form>
  </div>
</template>

<style scoped>
.review-form-wrap {
  margin-top: 24px;
}

.review-form {
  margin-top: 16px;
  max-width: 520px;
  padding: 24px;
  background: var(--color-white);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-soft);
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.review-form-lead {
  font-size: 14px;
  color: var(--color-muted);
}

.review-form-label {
  display: block;
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 6px;
}

.review-form-stars .stars {
  display: flex;
  gap: 4px;
}

.star-btn {
  border: none;
  background: transparent;
  padding: 4px;
  cursor: pointer;
  color: var(--color-border);
  line-height: 0;
}

.star-btn--on {
  color: var(--color-warning);
}

.star-btn :deep(svg) {
  width: 28px;
  height: 28px;
}

.field {
  display: block;
}

.textarea {
  width: 100%;
  padding: 12px 14px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  font-family: inherit;
  font-size: 15px;
  resize: vertical;
}

.review-form-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 4px;
}

.review-form-error {
  color: var(--color-danger, #c0392b);
  font-size: 14px;
}

.review-form-ok {
  color: var(--color-success);
  font-size: 15px;
  padding: 12px 16px;
  background: var(--color-white);
  border-radius: var(--radius-md);
  max-width: 520px;
}
</style>
