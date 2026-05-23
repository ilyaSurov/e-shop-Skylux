<script setup lang="ts">
import { onMounted, ref } from 'vue'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import { fetchBlogPosts } from '@/api/catalog'
import type { BlogPost } from '@/types'

const posts = ref<BlogPost[]>([])

onMounted(async () => {
  const res = await fetchBlogPosts()
  posts.value = res.data ?? []
})
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Блог' }]" />
    <h1 class="page-title">Блог и статьи</h1>
    <p class="page-lead">Советы по выбору потолков, уходу и освещению.</p>
    <div class="posts">
      <article v-for="post in posts" :key="post.id" class="post-card">
        <RouterLink :to="{ name: 'blog-post', params: { slug: post.slug } }">
          <ImagePlaceholder :label="post.title" format="WebP" :path="post.imagePath" aspect="16 / 9" />
        </RouterLink>
        <div class="post-card__body">
          <time :datetime="post.publishedAt">{{ post.publishedAt }}</time>
          <h2>
            <RouterLink :to="{ name: 'blog-post', params: { slug: post.slug } }">{{ post.title }}</RouterLink>
          </h2>
          <p>{{ post.excerpt }}</p>
          <RouterLink :to="{ name: 'blog-post', params: { slug: post.slug } }" class="read-more">Читать →</RouterLink>
        </div>
      </article>
    </div>
  </div>
</template>

<style scoped>
.posts {
  display: flex;
  flex-direction: column;
  gap: 32px;
}
.post-card {
  display: grid;
  grid-template-columns: 320px 1fr;
  gap: 24px;
  background: var(--color-white);
  border-radius: var(--radius-lg);
  overflow: hidden;
  box-shadow: var(--shadow-soft);
}
@media (max-width: 768px) {
  .post-card {
    grid-template-columns: 1fr;
  }
}
.post-card__body {
  padding: 24px 24px 24px 0;
}
@media (max-width: 768px) {
  .post-card__body {
    padding: 0 24px 24px;
  }
}
.post-card time {
  font-size: 13px;
  color: var(--color-muted);
}
.post-card h2 {
  font-size: 22px;
  margin: 8px 0;
}
.post-card h2 a {
  color: inherit;
  text-decoration: none;
}
.read-more {
  font-weight: 600;
  margin-top: 12px;
  display: inline-block;
}
</style>
