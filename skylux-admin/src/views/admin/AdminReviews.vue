<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError } from "@/api/client";
import { listReviews, moderateReview, type ReviewRow } from "@/api/admin";

const reviews = ref<ReviewRow[]>([]);
const filter = ref("pending");
const loading = ref(true);
const error = ref("");

async function load() {
  loading.value = true;
  error.value = "";
  try {
    reviews.value = await listReviews(filter.value || undefined);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  } finally {
    loading.value = false;
  }
}

async function setStatus(id: string, status: string) {
  try {
    await moderateReview(id, status);
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка модерации";
  }
}

function stars(n: number) {
  return "★".repeat(n) + "☆".repeat(5 - n);
}

function setFilter(s: string) {
  filter.value = s;
  void load();
}

onMounted(load);
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Модерация отзывов</h1>
      <p class="sub">
        На сайте отзывы оставляют только авторизованные покупатели (роль customer).
        Здесь — одобрение или отклонение.
      </p>
    </header>

    <div class="filters">
      <button
        v-for="s in ['pending', 'approved', 'rejected', '']"
        :key="s || 'all'"
        type="button"
        class="btn ghost"
        :class="{ active: filter === s }"
        @click="setFilter(s)"
      >
        {{ s || "Все" }}
      </button>
    </div>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading" class="muted">Загрузка…</p>

    <div v-else class="card-grid">
      <article v-for="r in reviews" :key="r.id" class="panel">
        <header class="rev-head">
          <strong>{{ r.authorName }}</strong>
          <span class="badge">{{ r.status }}</span>
        </header>
        <p class="stars">{{ stars(r.rating) }}</p>
        <p>{{ r.text }}</p>
        <p v-if="r.city" class="muted">{{ r.city }}</p>
        <p class="muted small">{{ new Date(r.createdAt).toLocaleString("ru-RU") }}</p>
        <div v-if="r.status === 'pending'" class="actions">
          <button type="button" class="btn primary" @click="setStatus(r.id, 'approved')">
            Одобрить
          </button>
          <button type="button" class="btn ghost danger" @click="setStatus(r.id, 'rejected')">
            Отклонить
          </button>
        </div>
      </article>
      <p v-if="!reviews.length" class="muted">Нет отзывов в этой выборке</p>
    </div>
  </div>
</template>

<style scoped>
.page-head {
  margin-bottom: 1rem;
}
.page-head h1 {
  margin: 0 0 0.35rem;
  font-size: 1.5rem;
}
.sub,
.muted {
  color: var(--muted);
}
.small {
  font-size: 0.8rem;
}
.error {
  color: var(--danger);
}
.filters {
  display: flex;
  gap: 0.35rem;
  flex-wrap: wrap;
  margin-bottom: 1rem;
}
.btn.active {
  border-color: var(--accent);
  color: var(--accent);
}
.rev-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
}
.stars {
  color: var(--accent);
  letter-spacing: 0.05em;
}
.actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 0.75rem;
}
.btn.danger {
  color: var(--danger);
}
</style>
