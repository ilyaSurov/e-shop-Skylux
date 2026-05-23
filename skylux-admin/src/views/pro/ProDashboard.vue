<script setup lang="ts">
import { onMounted, ref } from "vue";
import { RouterLink } from "vue-router";
import { ApiError } from "@/api/client";
import { proDashboard, type ProDashboardData } from "@/api/pro";

const data = ref<ProDashboardData | null>(null);
const error = ref("");

const statusLabel: Record<string, string> = {
  new: "Новые",
  contacted: "На связи",
  scheduled: "По графику",
  done: "Завершено",
  cancelled: "Отмена",
};

onMounted(async () => {
  try {
    const raw = await proDashboard();
    data.value = {
      stats: {
        assignedTotal: raw?.stats?.assignedTotal ?? 0,
        byStatus: raw?.stats?.byStatus ?? {},
        upcomingVisits: raw?.stats?.upcomingVisits ?? 0,
      },
      recentLeads: raw?.recentLeads ?? [],
    };
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  }
});
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Обзор</h1>
      <p class="sub">
        Заявки, назначенные вам в админ-панели, замеры, файлы по объектам и
        согласованные выезды.
      </p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <template v-if="data">
      <section class="stats-grid">
        <article class="panel stat">
          <div class="stat-val">{{ data.stats.assignedTotal }}</div>
          <div class="stat-lab">Всего в работе</div>
        </article>
        <article class="panel stat accent">
          <div class="stat-val">{{ data.stats.upcomingVisits }}</div>
          <div class="stat-lab">Предстоящих визитов</div>
        </article>
      </section>

      <section class="panel">
        <h2>По статусам</h2>
        <ul class="status-list">
          <li v-for="(n, st) in data.stats.byStatus" :key="st">
            <span>{{ statusLabel[st] ?? st }}</span>
            <strong>{{ n }}</strong>
          </li>
        </ul>
      </section>

      <section class="panel">
        <div class="row-title">
          <h2>Последние заявки</h2>
          <RouterLink to="/pro/tasks" class="link">Все заявки →</RouterLink>
        </div>
        <p v-if="!data.recentLeads.length" class="muted">
          Пока нет назначенных заявок — администратор назначит вас в карточке лида.
        </p>
        <ul v-else class="mini-list">
          <li v-for="L in data.recentLeads.slice(0, 8)" :key="L.id">
            <RouterLink :to="{ path: '/pro/tasks', query: { open: L.id } }">
              <span class="badge sm">{{ L.status }}</span>
              {{ L.address || L.phone }}
              <span v-if="L.urgent" class="urgent">срочно</span>
            </RouterLink>
          </li>
        </ul>
      </section>

      <section class="panel shortcuts">
        <h2>Быстрый доступ</h2>
        <div class="short-grid">
          <RouterLink class="short" to="/pro/tasks">Заявки и файлы</RouterLink>
          <RouterLink class="short" to="/pro/drawings">Чертежи</RouterLink>
          <RouterLink class="short" to="/pro/documents">Сметы и документы</RouterLink>
          <RouterLink class="short" to="/pro/schedule">График выездов</RouterLink>
        </div>
      </section>
    </template>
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
  max-width: 70ch;
  line-height: 1.45;
}
.error {
  color: var(--danger);
}
.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 0.75rem;
  margin-bottom: 1rem;
}
.stat {
  text-align: center;
  padding: 1rem;
}
.stat-val {
  font-size: 1.75rem;
  font-weight: 700;
}
.stat-lab {
  font-size: 0.85rem;
  color: var(--muted);
  margin-top: 0.25rem;
}
.stat.accent {
  border-color: rgba(126, 184, 218, 0.35);
}
h2 {
  margin: 0 0 0.75rem;
  font-size: 1.05rem;
}
.status-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.35rem;
}
.status-list li {
  display: flex;
  justify-content: space-between;
  color: var(--muted);
}
.row-title {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.75rem;
}
.row-title h2 {
  margin: 0;
}
.link {
  font-size: 0.9rem;
  color: #7eb8da;
  text-decoration: none;
}
.link:hover {
  text-decoration: underline;
}
.mini-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.mini-list a {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: var(--text);
  text-decoration: none;
  padding: 0.35rem 0;
  border-bottom: 1px solid var(--border);
}
.mini-list a:hover {
  color: #7eb8da;
}
.badge.sm {
  font-size: 0.65rem;
  text-transform: uppercase;
}
.urgent {
  color: #e8a045;
  font-size: 0.75rem;
}
.shortcuts {
  margin-top: 1rem;
}
.short-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 0.5rem;
}
.short {
  padding: 0.65rem 0.75rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(126, 184, 218, 0.06);
  color: var(--text);
  text-decoration: none;
  font-size: 0.9rem;
}
.short:hover {
  border-color: rgba(126, 184, 218, 0.35);
}
.muted {
  color: var(--muted);
}
</style>
