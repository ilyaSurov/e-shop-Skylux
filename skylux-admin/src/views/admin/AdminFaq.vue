<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError } from "@/api/client";
import {
  deleteFaqItem,
  listFaqItems,
  upsertFaqItem,
  type FaqItemRow,
} from "@/api/admin";

const items = ref<FaqItemRow[]>([]);
const loading = ref(true);
const error = ref("");
const showForm = ref(false);
const form = ref({
  id: undefined as string | undefined,
  question: "",
  answer: "",
  sortOrder: 0,
  visible: true,
});

async function load() {
  loading.value = true;
  error.value = "";
  try {
    items.value = await listFaqItems();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка загрузки";
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  form.value = {
    id: undefined,
    question: "",
    answer: "",
    sortOrder: items.value.length + 1,
    visible: true,
  };
  showForm.value = true;
}

function openEdit(row: FaqItemRow) {
  form.value = {
    id: row.id,
    question: row.question,
    answer: row.answer,
    sortOrder: row.sortOrder,
    visible: row.visible,
  };
  showForm.value = true;
}

async function save() {
  error.value = "";
  try {
    const body: Record<string, unknown> = {
      question: form.value.question.trim(),
      answer: form.value.answer.trim(),
      sortOrder: form.value.sortOrder,
      visible: form.value.visible,
    };
    if (form.value.id) body.id = form.value.id;
    await upsertFaqItem(body);
    showForm.value = false;
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка сохранения";
  }
}

async function remove(row: FaqItemRow) {
  if (!confirm(`Удалить вопрос «${row.question}»?`)) return;
  try {
    await deleteFaqItem(row.id);
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка удаления";
  }
}

onMounted(load);
</script>

<template>
  <div>
    <header class="page-head row">
      <div>
        <h1>FAQ</h1>
        <p class="sub">
          Вопросы и ответы на странице /faq. Только с галочкой «На сайте» видны
          покупателям (аккордеон).
        </p>
      </div>
      <button type="button" class="btn primary" @click="openCreate">
        Добавить вопрос
      </button>
    </header>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading" class="muted">Загрузка…</p>

    <table v-else class="table panel">
      <thead>
        <tr>
          <th>Порядок</th>
          <th>Вопрос</th>
          <th>На сайте</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in items" :key="row.id">
          <td>{{ row.sortOrder }}</td>
          <td>
            <strong>{{ row.question }}</strong>
            <p class="muted preview">{{ row.answer }}</p>
          </td>
          <td>
            <span class="badge" :class="row.visible ? 'ok' : 'warn'">
              {{ row.visible ? "Да" : "Скрыт" }}
            </span>
          </td>
          <td class="actions">
            <button type="button" class="btn ghost" @click="openEdit(row)">
              Изменить
            </button>
            <button type="button" class="btn ghost danger" @click="remove(row)">
              Удалить
            </button>
          </td>
        </tr>
        <tr v-if="!items.length">
          <td colspan="4" class="muted">Нет вопросов</td>
        </tr>
      </tbody>
    </table>

    <dialog v-if="showForm" class="modal panel" open @click.self="showForm = false">
      <h2>{{ form.id ? "Редактирование" : "Новый вопрос" }}</h2>
      <label class="field">
        <span>Вопрос</span>
        <input v-model="form.question" required />
      </label>
      <label class="field">
        <span>Ответ</span>
        <textarea v-model="form.answer" rows="5" required />
      </label>
      <label class="field">
        <span>Порядок</span>
        <input v-model.number="form.sortOrder" type="number" min="0" />
      </label>
      <label class="field inline">
        <input v-model="form.visible" type="checkbox" />
        <span>Показывать на сайте</span>
      </label>
      <div class="modal-actions">
        <button type="button" class="btn ghost" @click="showForm = false">
          Отмена
        </button>
        <button type="button" class="btn primary" @click="save">Сохранить</button>
      </div>
    </dialog>
  </div>
</template>

<style scoped>
.page-head.row {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1rem;
  gap: 1rem;
}
.page-head h1 {
  margin: 0 0 0.35rem;
  font-size: 1.5rem;
}
.sub,
.muted {
  color: var(--muted);
}
.preview {
  margin: 0.35rem 0 0;
  font-size: 0.85rem;
  max-width: 48ch;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}
.error {
  color: var(--danger);
}
.actions {
  display: flex;
  gap: 0.35rem;
  flex-wrap: wrap;
}
.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 0.75rem;
  font-size: 0.9rem;
}
.field.inline {
  flex-direction: row;
  align-items: center;
}
.field input,
.field textarea {
  padding: 0.5rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(8, 12, 18, 0.55);
  color: var(--text);
}
.modal {
  position: fixed;
  inset: 0;
  margin: auto;
  width: min(520px, calc(100% - 2rem));
  max-height: 90vh;
  overflow: auto;
  z-index: 20;
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}
.btn.danger {
  color: var(--danger);
}
</style>
