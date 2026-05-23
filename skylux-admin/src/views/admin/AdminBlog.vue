<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError, apiUpload, backendPublicFileUrl } from "@/api/client";
import { listBlogPosts, upsertBlogPost, type BlogPost } from "@/api/admin";

const posts = ref<BlogPost[]>([]);
const loading = ref(true);
const error = ref("");
const showForm = ref(false);
const form = ref({
  slug: "",
  title: "",
  excerpt: "",
  content: "",
  imagePath: "",
  metaTitle: "",
  metaDescription: "",
  publishedAt: "",
  visible: true,
});

function imageSrc(path: string) {
  return backendPublicFileUrl(path);
}

async function load() {
  loading.value = true;
  try {
    posts.value = await listBlogPosts();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  form.value = {
    slug: "",
    title: "",
    excerpt: "",
    content: "",
    imagePath: "",
    metaTitle: "",
    metaDescription: "",
    publishedAt: new Date().toISOString().slice(0, 10),
    visible: true,
  };
  showForm.value = true;
}

function openEdit(p: BlogPost) {
  form.value = {
    slug: p.slug,
    title: p.title,
    excerpt: p.excerpt,
    content: p.content,
    imagePath: p.imagePath ?? "",
    metaTitle: p.metaTitle ?? "",
    metaDescription: p.metaDescription ?? "",
    publishedAt: p.publishedAt ?? "",
    visible: p.visible !== false,
  };
  showForm.value = true;
}

async function save() {
  try {
    await upsertBlogPost({
      ...form.value,
      metaTitle: form.value.metaTitle.trim() || undefined,
      metaDescription: form.value.metaDescription.trim() || undefined,
    });
    showForm.value = false;
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка сохранения";
  }
}

async function onImage(e: Event) {
  const file = (e.target as HTMLInputElement).files?.[0];
  if (!file) return;
  const res = await apiUpload("blog", file);
  form.value.imagePath = res.path;
}

onMounted(load);
</script>

<template>
  <div>
    <header class="page-head row">
      <div>
        <h1>Блог</h1>
        <p class="sub">Статьи на сайте: создание и публикация.</p>
      </div>
      <button type="button" class="btn primary" @click="openCreate">Новая статья</button>
    </header>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading" class="muted">Загрузка…</p>

    <table v-else class="table panel">
      <thead>
        <tr>
          <th>Обложка</th>
          <th>Заголовок</th>
          <th>Slug</th>
          <th>Дата</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="p in posts" :key="p.id">
          <td>
            <img v-if="p.imagePath" :src="imageSrc(p.imagePath)" alt="" class="thumb" />
            <span v-else class="muted">—</span>
          </td>
          <td>{{ p.title }}</td>
          <td><code>{{ p.slug }}</code></td>
          <td>{{ p.publishedAt || "—" }}</td>
          <td><button type="button" class="btn ghost" @click="openEdit(p)">Изменить</button></td>
        </tr>
      </tbody>
    </table>

    <dialog v-if="showForm" class="modal panel" open @click.self="showForm = false">
      <h2>Статья</h2>
      <label class="field"><span>Slug</span><input v-model="form.slug" required /></label>
      <label class="field"><span>Заголовок</span><input v-model="form.title" required /></label>
      <label class="field"><span>Краткое описание</span><textarea v-model="form.excerpt" rows="2" /></label>
      <label class="field"><span>Текст</span><textarea v-model="form.content" rows="8" /></label>
      <label class="field"><span>Дата публикации</span><input v-model="form.publishedAt" type="date" /></label>
      <label class="field"><span>Картинка</span><input type="file" accept="image/*" @change="onImage" /></label>
      <p v-if="form.imagePath" class="muted">Путь: {{ form.imagePath }}</p>
      <img v-if="form.imagePath" :src="imageSrc(form.imagePath)" alt="" class="preview" />
      <label class="field"><span>Meta title</span><input v-model="form.metaTitle" /></label>
      <label class="field"><span>Meta description</span><textarea v-model="form.metaDescription" rows="2" /></label>
      <label class="field inline"><input v-model="form.visible" type="checkbox" /><span>Опубликовано</span></label>
      <div class="modal-actions">
        <button type="button" class="btn ghost" @click="showForm = false">Отмена</button>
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
.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin-bottom: 0.75rem;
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
  width: min(560px, calc(100% - 2rem));
  max-height: 90vh;
  overflow: auto;
  z-index: 20;
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}
</style>
