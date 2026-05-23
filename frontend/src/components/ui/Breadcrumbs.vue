<script setup lang="ts">
defineProps<{ items: { label: string; to?: string }[] }>()
</script>

<template>
  <nav class="breadcrumbs" aria-label="Хлебные крошки">
    <ol>
      <li v-for="(item, i) in items" :key="i">
        <RouterLink v-if="item.to" :to="item.to">{{ item.label }}</RouterLink>
        <span v-else aria-current="page">{{ item.label }}</span>
        <span v-if="i < items.length - 1" class="sep" aria-hidden="true">/</span>
      </li>
    </ol>
  </nav>
</template>

<style scoped>
.breadcrumbs ol {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
  list-style: none;
  font-size: 14px;
  color: var(--color-muted);
  margin-bottom: 24px;
}
.breadcrumbs a {
  color: var(--color-muted);
}
.breadcrumbs a:hover {
  color: var(--color-primary);
}
.sep {
  margin: 0 4px;
}
</style>
