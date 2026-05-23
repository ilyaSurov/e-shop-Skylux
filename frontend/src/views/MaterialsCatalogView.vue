<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import MaterialCard from '@/components/catalog/MaterialCard.vue'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import { fetchMaterials } from '@/api/catalog'
import type { MaterialProduct } from '@/types'

const list = ref<MaterialProduct[]>([])
const category = ref('')

onMounted(async () => {
  const res = await fetchMaterials()
  list.value = res.data ?? []
})

const categories = computed(() => {
  const set = new Set(list.value.map((m) => m.category))
  return [{ value: '', label: 'Все категории' }, ...[...set].map((c) => ({ value: c, label: c }))]
})

const filtered = computed(() =>
  category.value ? list.value.filter((m) => m.category === category.value) : list.value,
)
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Расходные материалы' }]" />
    <h1 class="page-title">Расходные материалы</h1>
    <p class="page-lead">Лента, крепёж, герметик и инструмент — с доставкой и самовывозом.</p>
    <BaseSelect v-model="category" label="Категория" :options="categories" class="filter" />
    <div class="grid-4">
      <MaterialCard v-for="p in filtered" :key="p.id" :product="p" />
    </div>
  </div>
</template>

<style scoped>
.filter {
  max-width: 280px;
  margin-bottom: 24px;
}
</style>
