<script setup lang="ts">
import type { Review } from '@/types'
import IconStar from '@/components/icons/IconStar.vue'

defineProps<{ review: Review }>()
</script>

<template>
  <blockquote class="review">
    <div class="review__stars" aria-hidden="true">
      <IconStar v-for="n in review.rating" :key="n" />
    </div>
    <p class="review__text">«{{ review.text }}»</p>
    <footer>
      <cite>{{ review.author }}</cite>
      <span>
        <template v-if="review.city">{{ review.city }} · </template>{{ review.date }}
      </span>
    </footer>
  </blockquote>
</template>

<style scoped>
.review {
  background: var(--color-white);
  padding: 24px;
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-soft);
}
.review__stars {
  display: flex;
  gap: 2px;
  color: var(--color-warning);
  margin-bottom: 12px;
}
.review__stars :deep(svg) {
  width: 18px;
  height: 18px;
}
.review__text {
  font-size: 15px;
  margin-bottom: 16px;
  line-height: 1.6;
}
footer {
  font-size: 14px;
  color: var(--color-muted);
}
cite {
  font-style: normal;
  font-weight: 600;
  color: var(--color-text);
  display: block;
}
</style>
