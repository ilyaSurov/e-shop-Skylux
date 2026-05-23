<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import { fetchGallery } from '@/api/catalog'
import { CEILING_TYPE_LABELS } from '@/config/calculator.config'
import type { GalleryItem } from '@/types'

const items = ref<GalleryItem[]>([])

onMounted(async () => {
  const res = await fetchGallery()
  items.value = res.data ?? []
})
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Наши работы' }]" />
    <h1 class="page-title">Фотогалерея работ</h1>
    <p class="page-lead">Реальные объекты с натяжными потолками «Небеса».</p>
    <div class="gallery grid-3">
      <figure v-for="item in items" :key="item.id" class="gallery__item">
        <ImagePlaceholder :label="item.title" format="WebP" :path="item.imagePath" aspect="4 / 3" />
        <figcaption>
          <strong>{{ item.title }}</strong>
          <span>{{ item.roomType }} · {{ CEILING_TYPE_LABELS[item.ceilingType] }}</span>
        </figcaption>
      </figure>
    </div>
  </div>
</template>

<style scoped>
.gallery__item {
  margin: 0;
  background: var(--color-white);
  border-radius: var(--radius-lg);
  overflow: hidden;
  box-shadow: var(--shadow-soft);
}
figcaption {
  padding: 12px 16px;
  font-size: 14px;
}
figcaption span {
  display: block;
  color: var(--color-muted);
  margin-top: 4px;
}
</style>
