<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import FaqAccordion from '@/components/faq/FaqAccordion.vue'
import { fetchFaq, type FaqItem } from '@/api/faq'

const items = ref<FaqItem[]>([])
const loading = ref(true)
const error = ref('')

onMounted(async () => {
  const res = await fetchFaq()
  if (!res.success) {
    error.value = res.error ?? 'Не удалось загрузить вопросы'
    loading.value = false
    return
  }
  items.value = res.data ?? []
  loading.value = false
})
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'FAQ' }]" />
    <header class="faq-head">
      <h1 class="page-title">Частые вопросы</h1>
      <p class="page-lead">
        Ответы о замере, монтаже, гарантии и заказе материалов. Не нашли ответ —
        <RouterLink to="/contacts">напишите нам</RouterLink>.
      </p>
    </header>

    <p v-if="loading" class="state">Загрузка…</p>
    <p v-else-if="error" class="state state--error">{{ error }}</p>
    <p v-else-if="!items.length" class="state">Пока нет опубликованных вопросов.</p>
    <FaqAccordion v-else :items="items" />
  </div>
</template>

<style scoped>
.faq-head {
  margin-bottom: 32px;
  max-width: 640px;
}
.state {
  color: var(--color-muted);
}
.state--error {
  color: #c0392b;
}
</style>
