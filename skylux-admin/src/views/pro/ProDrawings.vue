<script setup lang="ts">
import { onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { ApiError, backendPublicFileUrl } from "@/api/client";
import { proListAssets, type ProAsset } from "@/api/pro";

const items = ref<ProAsset[]>([]);
const error = ref("");
const loading = ref(true);

const kindLabel: Record<string, string> = {
  drawing: "Чертёж",
  estimate: "Смета",
  document: "Документ",
  photo: "Фото",
};

onMounted(async () => {
  try {
    items.value = (await proListAssets("drawing")) ?? [];
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  } finally {
    loading.value = false;
  }
});

function fmt(ts: string) {
  return new Date(ts).toLocaleString("ru-RU");
}
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Чертежи</h1>
      <p class="sub">
        Планы помещений, развёртки и схемы, загруженные вами по заявкам. Добавить
        файл можно в карточке заявки («Чертёж»).
      </p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading" class="muted">Загрузка…</p>

    <div v-else-if="!items.length" class="panel muted">
      Чертежей пока нет.
      <RouterLink to="/pro/tasks">Перейти к заявкам</RouterLink>
    </div>

    <div v-else class="grid">
      <article v-for="a in items" :key="a.id" class="panel card">
        <div
          v-if="a.filePath.match(/\.(png|jpg|jpeg|webp)$/i)"
          class="thumb"
        >
          <img :src="backendPublicFileUrl(a.filePath)" :alt="a.title" />
        </div>
        <div v-else class="thumb file-placeholder" aria-hidden="true" />
        <h2 class="title">{{ a.title }}</h2>
        <p class="muted">
          {{ kindLabel[a.kind] }} ·
          <RouterLink :to="'/pro/tasks?open=' + a.leadId">открыть заявку</RouterLink>
        </p>
        <p class="muted sm">{{ fmt(a.createdAt) }}</p>
        <a
          class="btn"
          :href="backendPublicFileUrl(a.filePath)"
          target="_blank"
          rel="noopener"
        >
          Открыть файл
        </a>
      </article>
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
.sub {
  margin: 0;
  color: var(--muted);
  max-width: 72ch;
  line-height: 1.45;
}
.error {
  color: var(--danger);
}
.grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 1rem;
}
.card .title {
  margin: 0.5rem 0 0.35rem;
  font-size: 1.05rem;
}
.thumb {
  height: 140px;
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid var(--border);
  background: rgba(15, 22, 32, 0.9);
}
.thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}
.file-placeholder {
  background: repeating-linear-gradient(
      90deg,
      rgba(126, 184, 218, 0.08),
      rgba(126, 184, 218, 0.08) 10px,
      transparent 10px,
      transparent 20px
    ),
    rgba(15, 22, 32, 0.95);
}
.muted {
  margin: 0 0 0.35rem;
  color: var(--muted);
  font-size: 0.9rem;
}
.muted.sm {
  font-size: 0.8rem;
}
.btn {
  display: inline-block;
  margin-top: 0.65rem;
  padding: 0.45rem 0.75rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(126, 184, 218, 0.12);
  color: #7eb8da;
  text-decoration: none;
  font-size: 0.9rem;
}
</style>
