<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import MaterialCard from '@/components/catalog/MaterialCard.vue'
import { fetchMaterialBySlug, fetchMaterials } from '@/api/catalog'
import { useCartStore } from '@/stores/cart'
import type { MaterialProduct } from '@/types'

const route = useRoute()
const cart = useCartStore()
const product = ref<MaterialProduct | null>(null)
const related = ref<MaterialProduct[]>([])
const qty = ref(1)

async function load() {
  const slug = route.params.slug as string
  const res = await fetchMaterialBySlug(slug)
  product.value = res.data ?? null
  const all = await fetchMaterials()
  related.value = (all.data ?? []).filter((m) => m.id !== product.value?.id && m.category === product.value?.category).slice(0, 3)
}

onMounted(load)
watch(() => route.params.slug, load)

const breadcrumbs = computed(() => [
  { label: 'Главная', to: '/' },
  { label: 'Материалы', to: '/materials' },
  { label: product.value?.title ?? '…' },
])

function addToCart() {
  if (product.value?.inStock) {
    cart.add(product.value, qty.value)
  }
}
</script>

<template>
  <div v-if="product" class="page container">
    <Breadcrumbs :items="breadcrumbs" />
    <div class="detail">
      <ImagePlaceholder :label="product.title" format="WebP" :path="product.imagePath" aspect="1 / 1" />
      <div>
        <p class="sku">Арт. {{ product.sku }}</p>
        <h1 class="page-title">{{ product.title }}</h1>
        <p class="price">{{ product.price }} ₽</p>
        <p v-if="!product.inStock" class="out">Нет в наличии</p>
        <p>{{ product.description }}</p>
        <dl class="specs">
          <div v-for="(v, k) in product.specs" :key="k"><dt>{{ k }}</dt><dd>{{ v }}</dd></div>
        </dl>
        <label v-if="product.inStock" class="qty">
          Количество
          <input v-model.number="qty" type="number" min="1" :max="product.stockCount" />
        </label>
        <BaseButton block :disabled="!product.inStock" @click="addToCart">В корзину</BaseButton>
        <BaseButton block variant="secondary" to="/cart">Перейти в корзину</BaseButton>
      </div>
    </div>
    <section v-if="related.length" class="related">
      <h2 class="section-title">С этим покупают</h2>
      <div class="grid-3">
        <MaterialCard v-for="p in related" :key="p.id" :product="p" />
      </div>
    </section>
  </div>
  <div v-else class="page container">Загрузка…</div>
</template>

<style scoped>
.detail {
  display: grid;
  grid-template-columns: 400px 1fr;
  gap: 40px;
  margin-bottom: 48px;
}
@media (max-width: 768px) {
  .detail {
    grid-template-columns: 1fr;
  }
}
.sku {
  color: var(--color-muted);
  font-size: 14px;
}
.price {
  font-size: 28px;
  font-weight: 700;
  color: var(--color-primary);
  margin: 12px 0;
}
.out {
  color: var(--color-error);
  font-weight: 600;
}
.specs {
  margin: 16px 0;
  display: grid;
  gap: 8px;
  font-size: 14px;
}
.specs div {
  display: flex;
  gap: 12px;
}
.specs dt {
  color: var(--color-muted);
  min-width: 100px;
}
.qty {
  display: flex;
  flex-direction: column;
  gap: 6px;
  margin: 16px 0;
  font-size: 14px;
}
.qty input {
  min-height: 44px;
  padding: 8px 12px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  max-width: 120px;
}
.detail :deep(.btn) {
  margin-bottom: 8px;
}
.related {
  margin-top: 32px;
}
</style>
