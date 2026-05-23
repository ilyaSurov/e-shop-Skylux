<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import { fetchBlogPost } from '@/api/catalog'
import type { BlogPost } from '@/types'

const route = useRoute()
const post = ref<BlogPost | null>(null)

async function load() {
  const res = await fetchBlogPost(route.params.slug as string)
  post.value = res.data ?? null
}

onMounted(load)
watch(() => route.params.slug, load)
</script>

<template>
  <article v-if="post" class="page container article">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Блог', to: '/blog' }, { label: post.title }]" />
    <ImagePlaceholder :label="post.title" format="WebP" :path="post.imagePath" aspect="21 / 9" />
    <time :datetime="post.publishedAt">{{ post.publishedAt }}</time>
    <h1 class="page-title">{{ post.title }}</h1>
    <div class="article__content" v-html="post.content" />
  </article>
  <div v-else class="page container">Загрузка…</div>
</template>

<style scoped>
.article time {
  display: block;
  margin: 16px 0 8px;
  color: var(--color-muted);
  font-size: 14px;
}
.article__content {
  margin-top: 24px;
  line-height: 1.7;
}
.article__content :deep(p) {
  margin-bottom: 16px;
}
</style>
