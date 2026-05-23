<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError } from "@/api/client";
import {
  addLeadComment,
  getLead,
  listLeads,
  listProfessionals,
  patchLead,
  type LeadDetail,
  type LeadSummary,
  type ProfessionalRow,
} from "@/api/admin";

const leads = ref<LeadSummary[]>([]);
const selected = ref<LeadDetail | null>(null);
const professionals = ref<ProfessionalRow[]>([]);
const loading = ref(true);
const detailLoading = ref(false);
const error = ref("");
const comment = ref("");
const saving = ref(false);
const sendingComment = ref(false);
const statusDraft = ref("new");
const assignedProfessionalId = ref("");

const statuses = [
  "new",
  "contacted",
  "scheduled",
  "done",
  "cancelled",
];

async function load() {
  loading.value = true;
  error.value = "";
  try {
    leads.value = await listLeads();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  } finally {
    loading.value = false;
  }
}

async function loadProfessionals() {
  try {
    professionals.value = await listProfessionals();
  } catch {
    professionals.value = [];
  }
}

async function openLead(id: string) {
  detailLoading.value = true;
  try {
    selected.value = await getLead(id);
    statusDraft.value = selected.value.status;
    assignedProfessionalId.value = selected.value.assignedProfessionalId ?? "";
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Не удалось открыть заявку";
  } finally {
    detailLoading.value = false;
  }
}

async function saveLead() {
  if (!selected.value) return;
  saving.value = true;
  try {
    await patchLead(selected.value.id, {
      status: statusDraft.value,
      assignedProfessionalId: assignedProfessionalId.value || null,
    });
    await load();
    await openLead(selected.value.id);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка сохранения";
  } finally {
    saving.value = false;
  }
}

async function sendComment() {
  if (!selected.value || !comment.value.trim()) return;
  sendingComment.value = true;
  try {
    await addLeadComment(selected.value.id, comment.value.trim());
    comment.value = "";
    await openLead(selected.value.id);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка комментария";
  } finally {
    sendingComment.value = false;
  }
}

function fmtDate(iso: string) {
  return new Date(iso).toLocaleString("ru-RU");
}

onMounted(async () => {
  await Promise.all([load(), loadProfessionals()]);
});
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Заявки с сайта</h1>
      <p class="sub">Карточка заявки, назначение специалиста и внутренняя коммуникация.</p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <div class="grid">
      <section class="panel list">
        <p v-if="loading" class="muted">Загрузка…</p>
        <table v-else class="table">
          <thead>
            <tr>
              <th>Тип</th>
              <th>Контакт</th>
              <th>Статус</th>
              <th>Дата</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="l in leads"
              :key="l.id"
              class="row-click"
              :class="{ active: selected?.id === l.id }"
              @click="openLead(l.id)"
            >
              <td>{{ l.leadType }}</td>
              <td>{{ l.name || "—" }} · {{ l.phone }}</td>
              <td><span class="badge">{{ l.status }}</span></td>
              <td>{{ fmtDate(l.createdAt) }}</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="selected" class="panel detail">
        <p v-if="detailLoading" class="muted">Загрузка карточки…</p>
        <template v-else>
          <h2>Заявка</h2>
          <dl class="meta">
            <div><dt>Телефон</dt><dd>{{ selected.phone }}</dd></div>
            <div v-if="selected.email"><dt>Email</dt><dd>{{ selected.email }}</dd></div>
            <div v-if="selected.city"><dt>Город</dt><dd>{{ selected.city }}</dd></div>
            <div v-if="selected.address"><dt>Адрес</dt><dd>{{ selected.address }}</dd></div>
            <div v-if="selected.comment"><dt>Комментарий</dt><dd>{{ selected.comment }}</dd></div>
            <div v-if="selected.ceilingSlug"><dt>Потолок</dt><dd>{{ selected.ceilingSlug }}</dd></div>
          </dl>

          <div class="form-grid">
            <label class="field">
              <span>Статус</span>
              <select v-model="statusDraft">
                <option v-for="s in statuses" :key="s" :value="s">{{ s }}</option>
              </select>
            </label>
            <label class="field">
              <span>Назначить специалиста</span>
              <select v-model="assignedProfessionalId">
                <option value="">Не назначен</option>
                <option v-for="p in professionals" :key="p.id" :value="p.id">
                  {{ p.name || p.email }}
                </option>
              </select>
            </label>
          </div>
          <button type="button" class="btn primary" :disabled="saving" @click="saveLead">
            {{ saving ? "Сохранение…" : "Сохранить изменения" }}
          </button>

          <h3>Внутренние комментарии</h3>
          <div v-if="selected.comments?.length" class="comment-list">
            <article v-for="c in selected.comments" :key="c.id" class="comment-item">
              <p class="comment-meta">
                {{ c.authorName || "Сотрудник" }} · {{ fmtDate(c.createdAt) }}
              </p>
              <p>{{ c.body }}</p>
            </article>
          </div>
          <p v-else class="muted">Комментариев пока нет</p>

          <label class="field">
            <span>Добавить комментарий</span>
            <textarea v-model="comment" rows="3" />
          </label>
          <button type="button" class="btn ghost" :disabled="sendingComment" @click="sendComment">
            {{ sendingComment ? "Отправка…" : "Добавить комментарий" }}
          </button>
        </template>
      </section>

      <section v-else class="panel detail muted-box">
        <p>Выберите заявку в списке</p>
      </section>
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
.error {
  color: var(--danger);
}
.grid {
  display: grid;
  gap: 1rem;
}
@media (min-width: 1100px) {
  .grid {
    grid-template-columns: 1.1fr 1fr;
  }
}
.row-click {
  cursor: pointer;
}
.row-click:hover,
.row-click.active {
  background: rgba(126, 184, 218, 0.08);
}
.detail h2,
.detail h3 {
  margin-top: 0;
}
.meta {
  display: grid;
  gap: 0.5rem;
  margin-bottom: 1rem;
}
.meta dt {
  color: var(--muted);
  font-size: 0.8rem;
}
.meta dd {
  margin: 0;
}
.form-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.75rem;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin: 0.75rem 0;
  font-size: 0.9rem;
}
.field select,
.field textarea {
  padding: 0.5rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(8, 12, 18, 0.55);
  color: var(--text);
}
.comment-list {
  display: grid;
  gap: 0.5rem;
  margin-bottom: 0.75rem;
}
.comment-item {
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 0.6rem 0.7rem;
  background: rgba(8, 12, 18, 0.35);
}
.comment-meta {
  margin: 0 0 0.35rem;
  color: var(--muted);
  font-size: 0.8rem;
}
.muted-box {
  display: grid;
  place-items: center;
  min-height: 220px;
  color: var(--muted);
}
@media (max-width: 720px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
