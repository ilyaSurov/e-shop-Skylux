<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { ApiError, backendPublicFileUrl } from "@/api/client";
import { proListAssets, type ProAsset } from "@/api/pro";

const tab = ref<"estimate" | "document" | "photo">("estimate");
const all = ref<ProAsset[]>([]);
const error = ref("");
const loading = ref(true);

const filtered = computed(() => {
  return (all.value ?? []).filter((a) => a.kind === tab.value);
});

const kindLabel: Record<string, string> = {
  estimate: "Сметы",
  document: "Документы",
  photo: "Фото объекта",
};

onMounted(async () => {
  try {
    all.value = (await proListAssets()) ?? [];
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
      <h1>Сметы и документы</h1>
      <p class="sub">
        Договоры, коммерческие предложения, сметы в PDF/Excel, фотофиксация. Загрузка — в карточке заявки.
      </p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <div class="tabs">
      <button
        type="button"
        :class="{ active: tab === 'estimate' }"
        @click="tab = 'estimate'"
      >
        Сметы
      </button>
      <button
        type="button"
        :class="{ active: tab === 'document' }"
        @click="tab = 'document'"
      >
        Документы
      </button>
      <button
        type="button"
        :class="{ active: tab === 'photo' }"
        @click="tab = 'photo'"
      >
        Фото
      </button>
    </div>

    <p v-if="loading" class="muted">Загрузка…</p>

    <p v-else-if="!filtered.length" class="panel muted">
      В категории «{{ kindLabel[tab] }}» пока пусто.
      <RouterLink to="/pro/tasks">К заявкам</RouterLink>
    </p>

    <ul v-else class="list panel">
        <li v-for="a in filtered" :key="a.id">
          <div>
            <strong>{{ a.title }}</strong>
            <div class="meta">
              {{ a.leadAddress || a.leadPhone || "Заявка" }}
              · {{ fmt(a.createdAt) }}
            </div>
          </div>
          <div class="actions">
            <RouterLink class="link" :to="'/pro/tasks?open=' + a.leadId">
              Заявка
            </RouterLink>
            <a
              :href="backendPublicFileUrl(a.filePath)"
              target="_blank"
              rel="noopener"
              class="link"
              >Файл</a
            >
          </div>
        </li>
      </ul>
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
  max-width: 74ch;
  line-height: 1.45;
}
.error {
  color: var(--danger);
}
.tabs {
  display: flex;
  gap: 0.5rem;
  margin-bottom: 1rem;
  flex-wrap: wrap;
}
.tabs button {
  padding: 0.45rem 0.75rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(126, 184, 218, 0.06);
  color: var(--muted);
  cursor: pointer;
}
.tabs button.active {
  color: var(--text);
  border-color: rgba(126, 184, 218, 0.35);
  background: rgba(126, 184, 218, 0.14);
}
.list {
  list-style: none;
  margin: 0;
  padding: 0;
}
.list li {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
  padding: 0.75rem 0;
  border-bottom: 1px solid var(--border);
}
.list li:last-child {
  border-bottom: none;
}
.meta {
  font-size: 0.85rem;
  color: var(--muted);
  margin-top: 0.25rem;
}
.actions {
  display: flex;
  gap: 0.75rem;
  flex-shrink: 0;
}
.link {
  color: #7eb8da;
  text-decoration: none;
  font-size: 0.9rem;
}
.link:hover {
  text-decoration: underline;
}
.muted {
  color: var(--muted);
}
</style>
