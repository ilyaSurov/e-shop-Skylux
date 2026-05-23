<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import PriceCalculator from '@/components/calculator/PriceCalculator.vue'
import { fetchCeilingBySlug } from '@/api/catalog'
import { CEILING_TYPE_LABELS } from '@/config/calculator.config'
import type { CeilingProduct } from '@/types'

const route = useRoute()
const product = ref<CeilingProduct | null>(null)

async function load() {
  const slug = route.params.slug as string
  const res = await fetchCeilingBySlug(slug)
  product.value = res.data ?? null
}

onMounted(load)
watch(() => route.params.slug, load)

const breadcrumbs = computed(() => [
  { label: 'Главная', to: '/' },
  { label: 'Потолки', to: '/ceilings' },
  { label: product.value?.title ?? '…' },
])
</script>

<template>
  <div v-if="product" class="page container">
    <Breadcrumbs :items="breadcrumbs" />
    <div class="detail">
      <div class="detail__gallery">
        <ImagePlaceholder :label="product.title" format="WebP" :path="product.imagePath" aspect="4 / 3" />
        <div v-if="product.galleryPaths.length" class="thumbs">
          <ImagePlaceholder
            v-for="(p, i) in product.galleryPaths"
            :key="i"
            label="Галерея"
            format="WebP"
            :path="p"
            aspect="1 / 1"
          />
        </div>
      </div>
      <div class="detail__info">
        <span class="tag">{{ CEILING_TYPE_LABELS[product.type] }}</span>
        <h1 class="page-title">{{ product.title }}</h1>
        <p class="price">{{ product.pricePerM2Min }}–{{ product.pricePerM2Max }} ₽/м²</p>
        <p>{{ product.description }}</p>
        <dl class="specs">
          <div v-for="(v, k) in product.specs" :key="k"><dt>{{ k }}</dt><dd>{{ v }}</dd></div>
          <div><dt>Материал</dt><dd>{{ product.material }}</dd></div>
          <div><dt>Монтаж</dt><dd>{{ product.installInfo }}</dd></div>
          <div><dt>Цвета</dt><dd>{{ product.colors.join(', ') }}</dd></div>
        </dl>
        <div class="detail__cta">
          <BaseButton to="/contacts">Заказать замер</BaseButton>
          <BaseButton variant="secondary" to="/calculator">Калькулятор</BaseButton>
        </div>
      </div>
    </div>
    <section class="calc-section">
      <PriceCalculator :default-ceiling-type="product.type" :ceiling-slug="product.slug" />
    </section>
  </div>
  <div v-else class="page container"><p>Загрузка…</p></div>
</template>

<style scoped>
.detail {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 40px;
  margin-bottom: 48px;
}
@media (max-width: 900px) {
  .detail {
    grid-template-columns: 1fr;
  }
}
.thumbs {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
  margin-top: 8px;
}
.tag {
  color: var(--color-primary);
  font-size: 13px;
  text-transform: uppercase;
  font-weight: 600;
}
.price {
  font-size: 24px;
  font-weight: 700;
  margin: 12px 0;
  color: var(--color-primary);
}
.specs {
  margin: 20px 0;
  display: grid;
  gap: 8px;
}
.specs div {
  display: flex;
  gap: 12px;
  font-size: 14px;
}
.specs dt {
  color: var(--color-muted);
  min-width: 120px;
}
.detail__cta {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-top: 24px;
}
.calc-section {
  margin-top: 32px;
}
</style>
