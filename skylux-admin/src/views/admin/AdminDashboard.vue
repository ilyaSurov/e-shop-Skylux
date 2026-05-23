<script setup lang="ts">
import { onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { ApiError } from "@/api/client";
import { getStats, type DashboardStats } from "@/api/admin";

const stats = ref<DashboardStats | null>(null);
const error = ref("");

const cards = [
  { key: "leadsNew" as const, label: "Новые заявки" },
  { key: "ordersNew" as const, label: "Новые заказы" },
  { key: "reviewsPending" as const, label: "Отзывы на модерации" },
  { key: "productsVisible" as const, label: "Товаров на сайте" },
];

onMounted(async () => {
  try {
    stats.value = await getStats();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Не удалось загрузить статистику";
  }
});
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Обзор магазина</h1>
      <p class="sub">Актуальные показатели с API.</p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <div class="card-grid cols-2">
      <div v-for="c in cards" :key="c.key" class="panel">
        <div class="stat-label">{{ c.label }}</div>
        <div class="stat-value">{{ stats ? stats[c.key] : "—" }}</div>
      </div>
    </div>

    <section class="panel soon">
      <h2>Быстрые ссылки</h2>
      <ul>
        <li><RouterLink to="/admin/leads">Обработать заявки</RouterLink></li>
        <li><RouterLink to="/admin/reviews">Модерировать отзывы</RouterLink></li>
        <li><RouterLink to="/admin/ceilings">Каталог потолков</RouterLink></li>
        <li><RouterLink to="/admin/gallery">Портфолио — наши работы</RouterLink></li>
        <li><RouterLink to="/admin/faq">FAQ — вопросы и ответы</RouterLink></li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.page-head {
  margin-bottom: 1.25rem;
}
.page-head h1 {
  margin: 0 0 0.35rem;
  font-size: 1.5rem;
}
.sub {
  margin: 0;
  color: var(--muted);
}
.error {
  color: var(--danger);
}
.soon h2 {
  margin-top: 0;
  font-size: 1.05rem;
}
.soon ul {
  margin: 0;
  padding-left: 1.1rem;
  color: var(--muted);
  line-height: 1.6;
}
</style>
