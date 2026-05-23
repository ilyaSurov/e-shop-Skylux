<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { ApiError } from "@/api/client";
import { proListLeads, type ProLeadListItem } from "@/api/pro";

const leads = ref<ProLeadListItem[]>([]);
const error = ref("");
const loading = ref(true);

const scheduled = computed(() =>
  (leads.value ?? []).filter(
    (L) =>
      L.visitScheduledAt &&
      (L.status === "scheduled" || L.status === "contacted"),
  ),
);

function dayKey(iso: string) {
  const d = new Date(iso);
  return d.toLocaleDateString("ru-RU", {
    weekday: "short",
    day: "numeric",
    month: "long",
    year: "numeric",
  });
}

const byDay = computed(() => {
  const sorted = [...scheduled.value].sort(
    (a, b) =>
      new Date(a.visitScheduledAt!).getTime() -
      new Date(b.visitScheduledAt!).getTime(),
  );
  const m = new Map<string, ProLeadListItem[]>();
  for (const L of sorted) {
    const k = dayKey(L.visitScheduledAt!);
    if (!m.has(k)) m.set(k, []);
    m.get(k)!.push(L);
  }
  return Array.from(m.entries());
});

const statusLabel: Record<string, string> = {
  new: "Новая",
  contacted: "Связались",
  scheduled: "По плану",
  done: "Завершена",
  cancelled: "Отмена",
};

onMounted(async () => {
  try {
    leads.value = (await proListLeads()) ?? [];
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  } finally {
    loading.value = false;
  }
});

function timeOnly(iso: string) {
  return new Date(iso).toLocaleTimeString("ru-RU", {
    hour: "2-digit",
    minute: "2-digit",
  });
}
</script>

<template>
  <div>
    <header class="page-head">
      <h1>График выездов</h1>
      <p class="sub">
        Даты из поля «Дата и время визита» в карточке заявки. Укажите время в
        разделе
        <RouterLink to="/pro/tasks">Заявки и замеры</RouterLink>.
      </p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading" class="muted">Загрузка…</p>

    <template v-else>
      <p v-if="!scheduled.length" class="panel muted">
        Запланированных визитов с указанной датой пока нет. Откройте заявку и
        задайте дату и время выезда.
      </p>

      <div v-else class="stack">
        <section v-for="[day, rows] in byDay" :key="day" class="panel day">
          <h2 class="day-title">{{ day }}</h2>
          <ul>
            <li v-for="L in rows" :key="L.id">
              <span class="time">{{ timeOnly(L.visitScheduledAt!) }}</span>
              <RouterLink class="addr" :to="'/pro/tasks?open=' + L.id">
                {{ L.address || L.phone }}
              </RouterLink>
              <span class="badge sm">{{ statusLabel[L.status] ?? L.status }}</span>
            </li>
          </ul>
        </section>
      </div>
    </template>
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
.sub a {
  color: #7eb8da;
}
.error {
  color: var(--danger);
}
.stack {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.day-title {
  margin: 0 0 0.65rem;
  font-size: 1.08rem;
}
.day ul {
  margin: 0;
  padding: 0;
  list-style: none;
  display: flex;
  flex-direction: column;
  gap: 0.45rem;
}
.day li {
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 0.5rem 0.75rem;
  color: var(--muted);
}
.time {
  font-weight: 600;
  color: var(--text);
  min-width: 3.2rem;
}
.addr {
  color: #7eb8da;
  text-decoration: none;
}
.addr:hover {
  text-decoration: underline;
}
.badge.sm {
  font-size: 0.7rem;
}
.muted {
  color: var(--muted);
}
</style>
