<script setup lang="ts">
import BaseButton from '@/components/ui/BaseButton.vue'
</script>

<template>
  <div class="page container not-found">
    <h1 class="page-title">404</h1>
    <p>Страница не найдена</p>
    <BaseButton to="/">На главную</BaseButton>
  </div>
</template>

<style scoped>
.not-found {
  text-align: center;
  padding: 80px 0;
}
.not-found p {
  color: var(--color-muted);
  margin-bottom: 24px;
}
</style>
