<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError, apiUpload, backendPublicFileUrl } from "@/api/client";
import {
  deleteGalleryItem,
  listGalleryItems,
  upsertGalleryItem,
  type GalleryItemRow,
} from "@/api/admin";

const CEILING_TYPES = [
  { value: "matte", label: "Матовый" },
  { value: "glossy", label: "Глянцевый" },
  { value: "satin", label: "Сатиновый" },
  { value: "floating", label: "Парящий" },
  { value: "multilevel", label: "Многоуровневый" },
  { value: "photoprint", label: "С фотопечатью" },
];

const items = ref<GalleryItemRow[]>([]);
const loading = ref(true);
const error = ref("");
const showForm = ref(false);
const form = ref({
  id: "" as string | undefined,
  title: "",
  roomType: "",
  ceilingType: "matte",
  imagePath: "",
  sortOrder: 0,
  visible: true,
});

function imageSrc(path: string) {
  return backendPublicFileUrl(path);
}

async function load() {
  loading.value = true;
  error.value = "";
  try {
    items.value = await listGalleryItems();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка загрузки";
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  form.value = {
    id: undefined,
    title: "",
    roomType: "",
    ceilingType: "matte",
    imagePath: "",
    sortOrder: items.value.length + 1,
    visible: true,
  };
  showForm.value = true;
}

function openEdit(row: GalleryItemRow) {
  form.value = {
    id: row.id,
    title: row.title,
    roomType: row.roomType,
    ceilingType: row.ceilingType,
    imagePath: row.imagePath,
    sortOrder: row.sortOrder,
    visible: row.visible,
  };
  showForm.value = true;
}

async function save() {
  error.value = "";
  try {
    const body: Record<string, unknown> = {
      title: form.value.title.trim(),
      roomType: form.value.roomType.trim(),
      ceilingType: form.value.ceilingType,
      imagePath: form.value.imagePath,
      sortOrder: form.value.sortOrder,
      visible: form.value.visible,
    };
    if (form.value.id) {
      body.id = form.value.id;
    }
    await upsertGalleryItem(body);
    showForm.value = false;
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка сохранения";
  }
}

async function remove(row: GalleryItemRow) {
  if (!confirm(`Удалить работу «${row.title}»?`)) return;
  try {
    await deleteGalleryItem(row.id);
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка удаления";
  }
}

async function onImage(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0];
  if (!file) return;
  try {
    const res = await apiUpload("gallery", file);
    form.value.imagePath = res.path;
  } catch (err) {
    error.value =
      err instanceof ApiError ? err.message : "Ошибка загрузки файла";
  }
  (e.target as HTMLInputElement).value = "";
}

function typeLabel(v: string) {
  return CEILING_TYPES.find((t) => t.value === v)?.label ?? v;
}

onMounted(load);
</script>

<template>
  <div>
    <header class="page-head row">
      <div>
        <h1>Наши работы</h1>
        <p class="sub">
          Портфолио на сайте (раздел «Работы» /gallery). Только опубликованные
          (visible) видны покупателям.
        </p>
      </div>
      <button type="button" class="btn primary" @click="openCreate">
        Добавить работу
      </button>
    </header>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading" class="muted">Загрузка…</p>

    <table v-else class="table panel">
      <thead>
        <tr>
          <th>Фото</th>
          <th>Название</th>
          <th>Помещение</th>
          <th>Тип потолка</th>
          <th>Порядок</th>
          <th>На сайте</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in items" :key="row.id">
          <td>
            <img
              v-if="row.imagePath"
              :src="imageSrc(row.imagePath)"
              alt=""
              class="thumb"
            />
            <span v-else class="muted">—</span>
          </td>
          <td>{{ row.title }}</td>
          <td>{{ row.roomType || "—" }}</td>
          <td>{{ typeLabel(row.ceilingType) }}</td>
          <td>{{ row.sortOrder }}</td>
          <td>
            <span class="badge" :class="row.visible ? 'ok' : 'warn'">
              {{ row.visible ? "Да" : "Скрыто" }}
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
          <td colspan="7" class="muted">Пока нет работ — добавьте первую карточку</td>
        </tr>
      </tbody>
    </table>

    <dialog v-if="showForm" class="modal panel" open @click.self="showForm = false">
      <h2>{{ form.id ? "Редактирование" : "Новая работа" }}</h2>
      <label class="field">
        <span>Название</span>
        <input v-model="form.title" required placeholder="Гостиная, глянец" />
      </label>
      <label class="field">
        <span>Тип помещения</span>
        <input v-model="form.roomType" placeholder="Гостиная, Кухня…" />
      </label>
      <label class="field">
        <span>Тип потолка</span>
        <select v-model="form.ceilingType">
          <option v-for="t in CEILING_TYPES" :key="t.value" :value="t.value">
            {{ t.label }}
          </option>
        </select>
      </label>
      <label class="field">
        <span>Порядок сортировки</span>
        <input v-model.number="form.sortOrder" type="number" min="0" />
      </label>
      <label class="field">
        <span>Фото</span>
        <input type="file" accept="image/*" @change="onImage" />
      </label>
      <p v-if="form.imagePath" class="muted small">Путь: {{ form.imagePath }}</p>
      <img
        v-if="form.imagePath"
        :src="imageSrc(form.imagePath)"
        alt=""
        class="preview"
      />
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
.small {
  font-size: 0.8rem;
}
.error {
  color: var(--danger);
}
.thumb {
  width: 72px;
  height: 48px;
  object-fit: cover;
  border-radius: 6px;
}
.preview {
  max-width: 100%;
  max-height: 160px;
  border-radius: 8px;
  margin-bottom: 0.75rem;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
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
.field select {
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
  width: min(480px, calc(100% - 2rem));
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
