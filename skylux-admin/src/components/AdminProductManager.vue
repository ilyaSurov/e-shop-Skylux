<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { ApiError, apiUpload, backendPublicFileUrl } from "@/api/client";
import {
  deleteProduct,
  listProducts,
  upsertProduct,
  type ProductRow,
} from "@/api/admin";

const props = defineProps<{
  kind: "ceiling" | "material";
  title: string;
  uploadFolder: "ceilings" | "materials";
}>();

type CeilingType =
  | "matte"
  | "glossy"
  | "satin"
  | "floating"
  | "multilevel"
  | "photoprint";
type Complexity = "simple" | "medium" | "complex";

const CEILING_TYPES: { value: CeilingType; label: string }[] = [
  { value: "matte", label: "Матовый" },
  { value: "glossy", label: "Глянцевый" },
  { value: "satin", label: "Сатиновый" },
  { value: "floating", label: "Парящий" },
  { value: "multilevel", label: "Многоуровневый" },
  { value: "photoprint", label: "Фотопечать" },
];

const COMPLEXITIES: { value: Complexity; label: string }[] = [
  { value: "simple", label: "Простой" },
  { value: "medium", label: "Средний" },
  { value: "complex", label: "Сложный" },
];

const items = ref<ProductRow[]>([]);
const loading = ref(true);
const error = ref("");
const showForm = ref(false);

const common = ref({
  id: "" as string | undefined,
  slug: "",
  title: "",
  sku: "",
  category: "",
  sortOrder: 0,
  visible: true,
});

const ceiling = ref({
  type: "matte" as CeilingType,
  description: "",
  material: "",
  installInfo: "",
  colors: "",
  pricePerM2Min: 450,
  pricePerM2Max: 550,
  complexity: "simple" as Complexity,
  popular: false,
  isNew: false,
  imagePath: "",
});

const material = ref({
  description: "",
  price: 0,
  oldPrice: 0,
  hasOldPrice: false,
  inStock: true,
  stockCount: 0,
  imagePath: "",
});

const isCeiling = computed(() => props.kind === "ceiling");

function imageSrc(path: string) {
  return backendPublicFileUrl(path);
}

function thumbPath(row: ProductRow) {
  return String(row.imagePath ?? "");
}

function clearError() {
  error.value = "";
}

function resetCeiling() {
  ceiling.value = {
    type: "matte",
    description: "",
    material: "",
    installInfo: "",
    colors: "",
    pricePerM2Min: 450,
    pricePerM2Max: 550,
    complexity: "simple",
    popular: false,
    isNew: false,
    imagePath: "",
  };
}

function resetMaterial() {
  material.value = {
    description: "",
    price: 0,
    oldPrice: 0,
    hasOldPrice: false,
    inStock: true,
    stockCount: 0,
    imagePath: "",
  };
}

async function load() {
  loading.value = true;
  clearError();
  try {
    items.value = await listProducts(props.kind);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка загрузки";
  } finally {
    loading.value = false;
  }
}

function openCreate() {
  common.value = {
    id: undefined,
    slug: "",
    title: "",
    sku: "",
    category: "",
    sortOrder: items.value.length + 1,
    visible: true,
  };
  resetCeiling();
  resetMaterial();
  showForm.value = true;
}

function openEdit(row: ProductRow) {
  common.value = {
    id: String(row.id ?? ""),
    slug: String(row.slug ?? ""),
    title: String(row.title ?? ""),
    sku: String(row.sku ?? ""),
    category: String(row.category ?? ""),
    sortOrder: Number(row.sortOrder ?? 0),
    visible: Boolean(row.visible),
  };
  if (props.kind === "ceiling") {
    ceiling.value = {
      type: (String(row.type || "matte") as CeilingType) || "matte",
      description: String(row.description ?? ""),
      material: String(row.material ?? ""),
      installInfo: String(row.installInfo ?? ""),
      colors: Array.isArray(row.colors) ? row.colors.join(", ") : "",
      pricePerM2Min: Number(row.pricePerM2Min ?? 0),
      pricePerM2Max: Number(row.pricePerM2Max ?? 0),
      complexity: (String(row.complexity || "simple") as Complexity) || "simple",
      popular: Boolean(row.popular),
      isNew: Boolean(row.isNew),
      imagePath: String(row.imagePath ?? ""),
    };
  } else {
    const oldPriceRaw = Number(row.oldPrice ?? 0);
    material.value = {
      description: String(row.description ?? ""),
      price: Number(row.price ?? 0),
      oldPrice: oldPriceRaw,
      hasOldPrice: !!row.oldPrice && oldPriceRaw > 0,
      inStock: row.inStock !== false,
      stockCount: Number(row.stockCount ?? 0),
      imagePath: String(row.imagePath ?? ""),
    };
  }
  showForm.value = true;
}

function buildPayload() {
  if (props.kind === "ceiling") {
    return {
      type: ceiling.value.type,
      description: ceiling.value.description.trim(),
      material: ceiling.value.material.trim(),
      installInfo: ceiling.value.installInfo.trim(),
      colors: ceiling.value.colors
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean),
      pricePerM2Min: Number(ceiling.value.pricePerM2Min || 0),
      pricePerM2Max: Number(
        ceiling.value.pricePerM2Max || ceiling.value.pricePerM2Min || 0,
      ),
      complexity: ceiling.value.complexity,
      popular: ceiling.value.popular,
      isNew: ceiling.value.isNew,
      imagePath: ceiling.value.imagePath,
      galleryPaths: [],
      specs: {},
    };
  }

  const payload: Record<string, unknown> = {
    description: material.value.description.trim(),
    price: Number(material.value.price || 0),
    inStock: material.value.inStock,
    stockCount: Number(material.value.stockCount || 0),
    imagePath: material.value.imagePath,
    specs: {},
  };
  if (material.value.hasOldPrice && Number(material.value.oldPrice) > 0) {
    payload.oldPrice = Number(material.value.oldPrice);
  }
  return payload;
}

async function save() {
  clearError();
  if (!common.value.slug.trim() || !common.value.title.trim()) {
    error.value = "Заполните slug и название";
    return;
  }
  try {
    await upsertProduct({
      kind: props.kind,
      slug: common.value.slug.trim(),
      title: common.value.title.trim(),
      sku: common.value.sku.trim(),
      category: common.value.category.trim(),
      visible: common.value.visible,
      sortOrder: common.value.sortOrder,
      payload: buildPayload(),
    });
    showForm.value = false;
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Не удалось сохранить";
  }
}

async function remove(row: ProductRow) {
  if (!confirm(`Удалить «${row.title}»?`)) return;
  try {
    await deleteProduct(String(row.id));
    await load();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Не удалось удалить";
  }
}

async function onFile(e: Event) {
  const input = e.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  try {
    const res = await apiUpload(props.uploadFolder, file);
    if (props.kind === "ceiling") {
      ceiling.value.imagePath = res.path;
    } else {
      material.value.imagePath = res.path;
    }
  } catch (err) {
    error.value =
      err instanceof ApiError ? err.message : "Ошибка загрузки файла";
  }
  input.value = "";
}

onMounted(load);
</script>

<template>
  <div>
    <header class="page-head row">
      <div>
        <h1>{{ title }}</h1>
        <p class="sub">Удобная форма без ручного редактирования Payload JSON.</p>
      </div>
      <button type="button" class="btn primary" @click="openCreate">
        Добавить
      </button>
    </header>

    <p v-if="error" class="error">{{ error }}</p>
    <p v-if="loading" class="muted">Загрузка…</p>

    <table v-else class="table panel">
      <thead>
        <tr>
          <th>Фото</th>
          <th>Название</th>
          <th>Slug</th>
          <th>{{ isCeiling ? "Цена (м²)" : "Цена" }}</th>
          <th>Видимость</th>
          <th></th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="row in items" :key="String(row.id)">
          <td>
            <img v-if="thumbPath(row)" :src="imageSrc(thumbPath(row))" alt="" class="thumb" />
            <span v-else class="muted">—</span>
          </td>
          <td>{{ String(row.title ?? "") }}</td>
          <td><code>{{ String(row.slug ?? "") }}</code></td>
          <td>
            <template v-if="isCeiling">
              {{ Number(row.pricePerM2Min ?? 0) }}–{{ Number(row.pricePerM2Max ?? 0) }} ₽
            </template>
            <template v-else>{{ Number(row.price ?? 0) }} ₽</template>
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
          <td colspan="6" class="muted">Пока нет позиций</td>
        </tr>
      </tbody>
    </table>

    <dialog v-if="showForm" class="modal panel" open @click.self="showForm = false">
      <h2>{{ common.id ? "Редактирование" : "Новая позиция" }}</h2>

      <div class="form-grid">
        <label class="field">
          <span>Slug</span>
          <input v-model="common.slug" required />
        </label>
        <label class="field">
          <span>Название</span>
          <input v-model="common.title" required />
        </label>
        <label class="field">
          <span>SKU</span>
          <input v-model="common.sku" />
        </label>
        <label class="field">
          <span>Категория</span>
          <input v-model="common.category" />
        </label>
        <label class="field">
          <span>Порядок сортировки</span>
          <input v-model.number="common.sortOrder" type="number" min="0" />
        </label>
      </div>

      <label class="field">
        <span>Изображение</span>
        <input type="file" accept="image/*" @change="onFile" />
      </label>
      <img
        v-if="isCeiling ? ceiling.imagePath : material.imagePath"
        :src="imageSrc(isCeiling ? ceiling.imagePath : material.imagePath)"
        alt=""
        class="preview"
      />

      <template v-if="isCeiling">
        <div class="form-grid">
          <label class="field">
            <span>Тип потолка</span>
            <select v-model="ceiling.type">
              <option v-for="it in CEILING_TYPES" :key="it.value" :value="it.value">
                {{ it.label }}
              </option>
            </select>
          </label>
          <label class="field">
            <span>Материал</span>
            <input v-model="ceiling.material" />
          </label>
          <label class="field">
            <span>Цена от (₽/м²)</span>
            <input v-model.number="ceiling.pricePerM2Min" type="number" min="0" />
          </label>
          <label class="field">
            <span>Цена до (₽/м²)</span>
            <input v-model.number="ceiling.pricePerM2Max" type="number" min="0" />
          </label>
          <label class="field">
            <span>Сложность монтажа</span>
            <select v-model="ceiling.complexity">
              <option v-for="it in COMPLEXITIES" :key="it.value" :value="it.value">
                {{ it.label }}
              </option>
            </select>
          </label>
          <label class="field">
            <span>Цвета (через запятую)</span>
            <input v-model="ceiling.colors" />
          </label>
        </div>
        <label class="field">
          <span>Описание</span>
          <textarea v-model="ceiling.description" rows="3" />
        </label>
        <label class="field">
          <span>Инфо по монтажу</span>
          <textarea v-model="ceiling.installInfo" rows="3" />
        </label>
        <div class="inline-row">
          <label class="field inline">
            <input v-model="ceiling.popular" type="checkbox" />
            <span>Популярный</span>
          </label>
          <label class="field inline">
            <input v-model="ceiling.isNew" type="checkbox" />
            <span>Новинка</span>
          </label>
        </div>
      </template>

      <template v-else>
        <div class="form-grid">
          <label class="field">
            <span>Цена (₽)</span>
            <input v-model.number="material.price" type="number" min="0" />
          </label>
          <label class="field inline">
            <input v-model="material.hasOldPrice" type="checkbox" />
            <span>Указывать старую цену</span>
          </label>
          <label v-if="material.hasOldPrice" class="field">
            <span>Старая цена (₽)</span>
            <input v-model.number="material.oldPrice" type="number" min="0" />
          </label>
          <label class="field inline">
            <input v-model="material.inStock" type="checkbox" />
            <span>В наличии</span>
          </label>
          <label class="field">
            <span>Остаток (шт)</span>
            <input v-model.number="material.stockCount" type="number" min="0" />
          </label>
        </div>
        <label class="field">
          <span>Описание</span>
          <textarea v-model="material.description" rows="4" />
        </label>
      </template>

      <label class="field inline">
        <input v-model="common.visible" type="checkbox" />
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
  gap: 1rem;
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
.actions {
  display: flex;
  gap: 0.35rem;
  flex-wrap: wrap;
}
code {
  font-size: 0.85rem;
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
.modal {
  position: fixed;
  inset: 0;
  margin: auto;
  width: min(760px, calc(100% - 2rem));
  max-height: 90vh;
  overflow: auto;
  border: 1px solid var(--border);
  z-index: 20;
}
.modal h2 {
  margin-top: 0;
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
  margin-bottom: 0.75rem;
  font-size: 0.9rem;
}
.field.inline {
  flex-direction: row;
  align-items: center;
}
.inline-row {
  display: flex;
  gap: 1rem;
  flex-wrap: wrap;
}
.field input,
.field textarea,
.field select {
  padding: 0.5rem 0.6rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(8, 12, 18, 0.55);
  color: var(--text);
  font-size: 0.9rem;
}
.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 0.5rem;
}
.btn.danger {
  color: var(--danger);
}
@media (max-width: 900px) {
  .form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
