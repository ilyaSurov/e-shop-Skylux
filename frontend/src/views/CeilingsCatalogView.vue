<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import CeilingCard from '@/components/catalog/CeilingCard.vue'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import { fetchCeilings } from '@/api/catalog'
import { CEILING_TYPE_LABELS } from '@/config/calculator.config'
import type { CeilingProduct } from '@/types'

const list = ref<CeilingProduct[]>([])
const loadError = ref('')
const typeFilter = ref('')
const sort = ref('popular')

onMounted(async () => {
  const res = await fetchCeilings()
  if (!res.success) {
    loadError.value = res.error ?? 'Не удалось загрузить каталог'
    return
  }
  list.value = res.data ?? []
})

const filtered = computed(() => {
  let items = [...list.value]
  if (typeFilter.value) items = items.filter((c) => c.type === typeFilter.value)
  if (sort.value === 'price') items.sort((a, b) => a.pricePerM2Min - b.pricePerM2Min)
  else if (sort.value === 'new') items.sort((a, b) => Number(b.isNew) - Number(a.isNew))
  else items.sort((a, b) => Number(b.popular) - Number(a.popular))
  return items
})

const typeOptions = [
  { value: '', label: 'Все типы' },
  ...Object.entries(CEILING_TYPE_LABELS).map(([value, label]) => ({ value, label })),
]
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Каталог потолков' }]" />
    <h1 class="page-title">Каталог натяжных потолков</h1>
    <p class="page-lead">Выберите тип полотна. Покупка — через заявку на замер и консультацию специалиста.</p>
    <p v-if="loadError" class="api-error">{{ loadError }}. Проверьте, что бэкенд запущен на :8080.</p>
    <template v-else>
      <div class="filters">
        <BaseSelect v-model="typeFilter" label="Тип" :options="typeOptions" />
        <BaseSelect
          v-model="sort"
          label="Сортировка"
          :options="[
            { value: 'popular', label: 'По популярности' },
            { value: 'new', label: 'Новинки' },
            { value: 'price', label: 'По цене' },
          ]"
        />
      </div>
      <div class="grid-3">
        <CeilingCard v-for="p in filtered" :key="p.id" :product="p" />
      </div>
    </template>
  </div>
</template>

<style scoped>
.api-error {
  color: var(--color-danger, #c0392b);
  margin-bottom: 1rem;
}
.filters {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 16px;
  margin-bottom: 32px;
  max-width: 480px;
}
</style>
