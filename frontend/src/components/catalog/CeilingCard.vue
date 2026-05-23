<script setup lang="ts">
import type { CeilingProduct } from '@/types'
import { CEILING_TYPE_LABELS } from '@/config/calculator.config'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import BaseButton from '@/components/ui/BaseButton.vue'

defineProps<{ product: CeilingProduct }>()
</script>

<template>
  <article class="card">
    <RouterLink :to="{ name: 'ceiling-detail', params: { slug: product.slug } }" class="card__img">
      <ImagePlaceholder
        :label="product.title"
        format="WebP"
        :path="product.imagePath"
        aspect="4 / 3"
      />
      <span v-if="product.isNew" class="badge badge--new">Новинка</span>
      <span v-if="product.popular" class="badge badge--pop">Популярное</span>
    </RouterLink>
    <div class="card__body">
      <span class="card__type">{{ CEILING_TYPE_LABELS[product.type] }}</span>
      <h3 class="card__title">
        <RouterLink :to="{ name: 'ceiling-detail', params: { slug: product.slug } }">{{ product.title }}</RouterLink>
      </h3>
      <p class="card__price">от {{ product.pricePerM2Min }} ₽/м²</p>
      <p v-if="product.description" class="card__desc">{{ product.description.slice(0, 90) }}…</p>
      <div class="card__actions">
        <BaseButton :to="{ name: 'ceiling-detail', params: { slug: product.slug } }" variant="secondary">Подробнее</BaseButton>
        <BaseButton :to="{ name: 'calculator', query: { type: product.type } }">Рассчитать</BaseButton>
      </div>
    </div>
  </article>
</template>

<style scoped>
.card {
  background: var(--color-surface);
  border-radius: var(--radius-lg);
  overflow: hidden;
  box-shadow: var(--shadow-soft);
  transition: transform var(--transition), box-shadow var(--transition);
}
.card:hover {
  transform: translateY(-6px);
  box-shadow: var(--shadow-hover);
}
.card__img {
  position: relative;
  display: block;
}
.badge {
  position: absolute;
  top: 12px;
  left: 12px;
  padding: 4px 10px;
  border-radius: var(--radius-sm);
  font-size: 12px;
  font-weight: 600;
}
.badge--new {
  background: var(--color-primary);
  color: #fff;
}
.badge--pop {
  background: var(--color-warning);
  color: var(--color-text);
  left: auto;
  right: 12px;
}
.card__body {
  padding: 16px;
}
.card__type {
  font-size: 12px;
  color: var(--color-primary);
  text-transform: uppercase;
  letter-spacing: 0.05em;
}
.card__title {
  font-size: 18px;
  margin: 8px 0;
  font-family: var(--font-secondary);
}
.card__title a {
  color: inherit;
  text-decoration: none;
}
.card__price {
  font-weight: 600;
  margin-bottom: 8px;
}
.card__desc {
  font-size: 14px;
  color: var(--color-muted);
  margin-bottom: 16px;
}
.card__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
</style>
