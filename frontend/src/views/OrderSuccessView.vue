<script setup lang="ts">
import { useRoute } from 'vue-router'
import BaseButton from '@/components/ui/BaseButton.vue'
import IconCheck from '@/components/icons/IconCheck.vue'

const route = useRoute()
const orderId = route.query.id as string | undefined
</script>

<template>
  <div class="page container success">
    <IconCheck class="success__icon" />
    <h1 class="page-title">Заказ оформлен</h1>
    <p v-if="orderId">Номер заказа: <strong>{{ orderId }}</strong></p>
    <p>Подтверждение отправлено на email (после подключения API).</p>
    <BaseButton to="/materials">В каталог</BaseButton>
  </div>
</template>

<style scoped>
.success {
  text-align: center;
  max-width: 480px;
  padding: 64px 0;
}
.success__icon {
  width: 64px;
  height: 64px;
  color: var(--color-success);
  margin: 0 auto 24px;
}
.success p {
  color: var(--color-muted);
  margin: 12px 0 24px;
}
</style>
