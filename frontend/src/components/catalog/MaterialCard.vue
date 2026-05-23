<script setup lang="ts">
import type { MaterialProduct } from '@/types'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import { useCartStore } from '@/stores/cart'

const props = defineProps<{ product: MaterialProduct }>()
const cart = useCartStore()

function addToCart() {
  if (props.product.inStock) cart.add(props.product)
}
</script>

<template>
  <article class="card">
    <RouterLink :to="{ name: 'material-detail', params: { slug: product.slug } }" class="card__img">
      <ImagePlaceholder :label="product.title" format="WebP" :path="product.imagePath" aspect="1 / 1" />
      <span v-if="!product.inStock" class="badge">Нет в наличии</span>
    </RouterLink>
    <div class="card__body">
      <p class="card__sku">Арт. {{ product.sku }}</p>
      <h3 class="card__title">
        <RouterLink :to="{ name: 'material-detail', params: { slug: product.slug } }">{{ product.title }}</RouterLink>
      </h3>
      <p class="card__cat">{{ product.category }}</p>
      <p class="card__price">
        <span>{{ product.price }} ₽</span>
        <span v-if="product.oldPrice" class="old">{{ product.oldPrice }} ₽</span>
      </p>
      <BaseButton block :disabled="!product.inStock" @click="addToCart">В корзину</BaseButton>
    </div>
  </article>
</template>

<style scoped>
.card {
  background: var(--color-white);
  border-radius: var(--radius-lg);
  overflow: hidden;
  box-shadow: var(--shadow-soft);
  transition: transform var(--transition);
}
.card:hover {
  transform: translateY(-4px);
}
.card__img {
  position: relative;
  display: block;
}
.badge {
  position: absolute;
  inset: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.85);
  font-weight: 600;
}
.card__body {
  padding: 16px;
}
.card__sku {
  font-size: 12px;
  color: var(--color-muted);
}
.card__title {
  font-size: 16px;
  margin: 4px 0;
}
.card__title a {
  color: inherit;
  text-decoration: none;
}
.card__cat {
  font-size: 13px;
  color: var(--color-muted);
  margin-bottom: 8px;
}
.card__price {
  font-size: 20px;
  font-weight: 700;
  margin-bottom: 12px;
}
.old {
  font-size: 14px;
  color: var(--color-muted);
  text-decoration: line-through;
  margin-left: 8px;
  font-weight: 400;
}
</style>
