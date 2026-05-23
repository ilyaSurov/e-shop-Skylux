<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ApiError, apiProUpload, backendPublicFileUrl } from "@/api/client";
import {
  getCalcResult,
  proAddLeadAsset,
  proDeleteLeadAsset,
  proGetLead,
  proLeadComment,
  proListLeads,
  proPatchLead,
  type ProAsset,
  type ProLeadDetail,
  type ProLeadListItem,
} from "@/api/pro";

const route = useRoute();
const router = useRouter();

const list = ref<ProLeadListItem[]>([]);
const selected = ref<ProLeadDetail | null>(null);
const loading = ref(true);
const detailLoading = ref(false);
const error = ref("");

const statusDraft = ref("");
const visitLocal = ref("");
const comment = ref("");
const assetTitle = ref("");
const assetKind = ref<"drawing" | "estimate" | "document" | "photo">("document");
const uploading = ref(false);
const saving = ref(false);
const calcJson = ref<string | null>(null);
const calcLoading = ref(false);

const proStatuses = ["contacted", "scheduled", "done"] as const;

const statusLabel: Record<string, string> = {
  new: "Новая",
  contacted: "Связались",
  scheduled: "Запланировано",
  done: "Завершена",
  cancelled: "Отмена",
};

const kindLabel: Record<string, string> = {
  drawing: "Чертёж",
  estimate: "Смета",
  document: "Документ",
  photo: "Фото объекта",
};

function fileHref(path: string) {
  return backendPublicFileUrl(path);
}

async function loadList() {
  loading.value = true;
  error.value = "";
  try {
    list.value = (await proListLeads()) ?? [];
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  } finally {
    loading.value = false;
  }
}

async function openLead(id: string, replaceQuery = false) {
  detailLoading.value = true;
  calcJson.value = null;
  try {
    selected.value = await proGetLead(id);
    statusDraft.value = (
      proStatuses as readonly string[]
    ).includes(selected.value.status)
      ? (selected.value.status as (typeof proStatuses)[number])
      : "contacted";
    visitLocal.value = isoToLocal(selected.value.visitScheduledAt);
    if (selected.value.calculatorResultId) {
      loadCalc(selected.value.calculatorResultId);
    }
    if (replaceQuery) {
      await router.replace({ query: { ...route.query, open: id } });
    }
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Не удалось открыть";
  } finally {
    detailLoading.value = false;
  }
}

function isoToLocal(iso?: string) {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

async function loadCalc(id: string) {
  calcLoading.value = true;
  try {
    const res = await getCalcResult(id);
    calcJson.value = JSON.stringify(res.result, null, 2);
  } catch {
    calcJson.value = null;
  } finally {
    calcLoading.value = false;
  }
}

async function saveLead() {
  if (!selected.value || selected.value.status === "cancelled") return;
  saving.value = true;
  error.value = "";
  try {
    const body: {
      status?: string;
      visitScheduledAt?: string;
      clearVisitScheduled?: boolean;
    } = {};
    if (statusDraft.value && statusDraft.value !== selected.value.status) {
      body.status = statusDraft.value;
    }
    if (visitLocal.value) {
      body.visitScheduledAt = new Date(visitLocal.value).toISOString();
    } else if (selected.value.visitScheduledAt) {
      body.clearVisitScheduled = true;
    }
    if (Object.keys(body).length) {
      await proPatchLead(selected.value.id, body);
    }
    await loadList();
    await openLead(selected.value.id);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка сохранения";
  } finally {
    saving.value = false;
  }
}

async function sendComment() {
  if (!selected.value || !comment.value.trim()) return;
  try {
    await proLeadComment(selected.value.id, comment.value.trim());
    comment.value = "";
    await openLead(selected.value.id);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  }
}

async function onPickFile(ev: Event) {
  const inp = ev.target as HTMLInputElement;
  const file = inp.files?.[0];
  inp.value = "";
  if (!file || !selected.value) return;
  uploading.value = true;
  error.value = "";
  try {
    const up = await apiProUpload(file);
    const title = assetTitle.value.trim() || file.name || "Файл";
    await proAddLeadAsset(selected.value.id, {
      kind: assetKind.value,
      title,
      filePath: up.path,
    });
    assetTitle.value = "";
    await openLead(selected.value.id);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Загрузка не удалась";
  } finally {
    uploading.value = false;
  }
}

async function removeAsset(a: ProAsset) {
  if (!selected.value) return;
  if (!confirm(`Удалить «${a.title}»?`)) return;
  try {
    await proDeleteLeadAsset(selected.value.id, a.id);
    await openLead(selected.value.id);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка";
  }
}

function fmt(ts: string) {
  return new Date(ts).toLocaleString("ru-RU");
}

onMounted(async () => {
  await loadList();
  const open = route.query.open as string | undefined;
  if (open) await openLead(open);
});

watch(
  () => route.query.open,
  async (id) => {
    if (typeof id === "string" && id) await openLead(id);
    else if (!id) selected.value = null;
  },
);
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Заявки и замеры</h1>
      <p class="sub">
        Карточки назначенных заявок: контакты, расчёт с сайта, комментарии офиса,
        ваши чертежи, сметы и документы.
      </p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <div class="grid">
      <section class="panel list">
        <p v-if="loading" class="muted">Загрузка…</p>
        <p v-else-if="!list.length" class="muted">
          Нет назначенных заявок. Ожидайте назначения от администратора.
        </p>
        <table v-else class="table">
          <thead>
            <tr>
              <th>Статус</th>
              <th>Объект / телефон</th>
              <th>Визит</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="L in list"
              :key="L.id"
              :class="{ active: selected?.id === L.id }"
              @click="openLead(L.id, true)"
            >
              <td>
                <span class="badge">{{ statusLabel[L.status] ?? L.status }}</span>
                <span v-if="L.urgent" class="urgent">!</span>
              </td>
              <td>{{ L.address || "—" }} · {{ L.phone }}</td>
              <td class="muted">
                {{
                  L.visitScheduledAt
                    ? fmt(L.visitScheduledAt)
                    : L.preferredTime || "—"
                }}
              </td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="selected" class="panel detail">
        <p v-if="detailLoading" class="muted">Загрузка карточки…</p>
        <template v-else>
          <header class="detail-head">
            <h2>Заявка</h2>
            <span class="mono">{{ selected.id.slice(0, 8) }}…</span>
          </header>

          <div class="field-grid">
            <div>
              <div class="lab">Телефон</div>
              <div>{{ selected.phone }}</div>
            </div>
            <div v-if="selected.name">
              <div class="lab">Имя</div>
              <div>{{ selected.name }}</div>
            </div>
            <div v-if="selected.address">
              <div class="lab">Адрес</div>
              <div>{{ selected.address }}</div>
            </div>
            <div v-if="selected.preferredTime">
              <div class="lab">Пожелание по времени</div>
              <div>{{ selected.preferredTime }}</div>
            </div>
            <div v-if="selected.comment" class="full">
              <div class="lab">Комментарий клиента</div>
              <div>{{ selected.comment }}</div>
            </div>
          </div>

          <div class="section">
            <h3>Статус и выезд</h3>
            <p v-if="selected.status === 'new'" class="banner">
              Новая заявка от офиса — отметьте «Связались», когда вышли на контакт.
            </p>
            <p v-if="selected.status === 'cancelled'" class="banner warn">
              Заявка отменена офисом. Изменение статуса не требуется.
            </p>
            <div class="row">
              <label class="inline">
                Ваш статус
                <select v-model="statusDraft" class="input" :disabled="selected.status === 'cancelled'">
                  <option v-for="s in proStatuses" :key="s" :value="s">
                    {{ statusLabel[s] }}
                  </option>
                </select>
              </label>
              <label class="inline">
                Дата и время визита
                <input v-model="visitLocal" type="datetime-local" class="input" />
              </label>
              <button
                type="button"
                class="btn primary"
                :disabled="saving || selected.status === 'cancelled'"
                @click="saveLead"
              >
                Сохранить
              </button>
            </div>
            <p class="hint">
              Статусы «новая» и «отмена» выставляет офис. Вы можете вести заявку
              до «завершена».
            </p>
          </div>

          <div v-if="selected.calculatorResultId" class="section">
            <h3>Расчёт с сайта (смета калькулятора)</h3>
            <p v-if="calcLoading" class="muted">Загрузка расчёта…</p>
            <pre v-else-if="calcJson" class="calc-pre">{{ calcJson }}</pre>
            <p v-else class="muted">Нет данных расчёта</p>
          </div>

          <div class="section">
            <h3>Файлы по объекту</h3>
            <div class="upload-row">
              <select v-model="assetKind" class="input sm">
                <option value="drawing">Чертёж</option>
                <option value="estimate">Смета</option>
                <option value="document">Документ</option>
                <option value="photo">Фото</option>
              </select>
              <input
                v-model="assetTitle"
                type="text"
                class="input sm"
                placeholder="Подпись к файлу"
              />
              <label class="btn file-btn">
                {{ uploading ? "Загрузка…" : "Выбрать файл" }}
                <input
                  type="file"
                  class="hidden-file"
                  accept=".pdf,.png,.jpg,.jpeg,.webp,.dwg,.dxf"
                  :disabled="uploading"
                  @change="onPickFile"
                />
              </label>
            </div>
            <ul v-if="(selected.proAssets ?? []).length" class="asset-list">
              <li v-for="a in selected.proAssets ?? []" :key="a.id">
                <a :href="fileHref(a.filePath)" target="_blank" rel="noopener">
                  {{ kindLabel[a.kind] ?? a.kind }} — {{ a.title }}
                </a>
                <button type="button" class="btn linkish" @click="removeAsset(a)">
                  Удалить
                </button>
              </li>
            </ul>
            <p v-else class="muted">Файлов пока нет</p>
          </div>

          <div class="section">
            <h3>Комментарии</h3>
            <ul class="comments">
              <li v-for="c in selected.comments" :key="c.id">
                <div class="c-meta">
                  {{ c.authorName }} · {{ fmt(c.createdAt) }}
                </div>
                <div>{{ c.body }}</div>
              </li>
            </ul>
            <div class="comment-form">
              <textarea
                v-model="comment"
                class="input area"
                rows="3"
                placeholder="Заметка с объекта, договорённости…"
              />
              <button type="button" class="btn" @click="sendComment">
                Отправить
              </button>
            </div>
          </div>
        </template>
      </section>

      <section v-else class="panel placeholder muted">
        Выберите заявку слева, чтобы увидеть детали и прикрепить чертёж или смету.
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
  grid-template-columns: minmax(280px, 1fr) minmax(360px, 1.2fr);
  gap: 1rem;
  align-items: start;
}
@media (max-width: 960px) {
  .grid {
    grid-template-columns: 1fr;
  }
}
.table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.9rem;
}
.table th,
.table td {
  text-align: left;
  padding: 0.45rem 0.35rem;
  border-bottom: 1px solid var(--border);
}
.table tbody tr {
  cursor: pointer;
}
.table tbody tr:hover {
  background: rgba(126, 184, 218, 0.06);
}
.table tbody tr.active {
  background: rgba(126, 184, 218, 0.12);
}
.badge {
  font-size: 0.75rem;
}
.urgent {
  color: #e8a045;
  margin-left: 0.25rem;
}
.detail-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 1rem;
}
.detail-head h2 {
  margin: 0;
  font-size: 1.15rem;
}
.mono {
  font-family: ui-monospace, monospace;
  font-size: 0.8rem;
  color: var(--muted);
}
.field-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 0.65rem;
  margin-bottom: 1rem;
}
.field-grid .full {
  grid-column: 1 / -1;
}
.lab {
  font-size: 0.75rem;
  color: var(--muted);
  margin-bottom: 0.15rem;
}
.section {
  margin-top: 1rem;
  padding-top: 1rem;
  border-top: 1px solid var(--border);
}
.section h3 {
  margin: 0 0 0.5rem;
  font-size: 1rem;
}
.row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  align-items: flex-end;
}
.inline {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
  font-size: 0.85rem;
  color: var(--muted);
}
.input {
  padding: 0.4rem 0.5rem;
  border-radius: 6px;
  border: 1px solid var(--border);
  background: rgba(8, 12, 18, 0.6);
  color: var(--text);
}
.input.sm {
  min-width: 140px;
}
.input.area {
  width: 100%;
  resize: vertical;
}
.btn {
  padding: 0.45rem 0.75rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(126, 184, 218, 0.12);
  color: var(--text);
  cursor: pointer;
}
.btn.primary {
  background: rgba(90, 166, 212, 0.35);
}
.btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}
.btn.linkish {
  background: transparent;
  border: none;
  color: #c77;
  font-size: 0.85rem;
  padding: 0.2rem 0.4rem;
}
.file-btn {
  position: relative;
  overflow: hidden;
  display: inline-block;
}
.hidden-file {
  position: absolute;
  opacity: 0;
  inset: 0;
  cursor: pointer;
}
.hint {
  font-size: 0.8rem;
  color: var(--muted);
  margin: 0.5rem 0 0;
}
.calc-pre {
  max-height: 220px;
  overflow: auto;
  font-size: 0.75rem;
  padding: 0.65rem;
  border-radius: 8px;
  background: rgba(0, 0, 0, 0.35);
  border: 1px solid var(--border);
}
.upload-row {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
  margin-bottom: 0.75rem;
}
.asset-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
}
.asset-list li {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
}
.asset-list a {
  color: #7eb8da;
}
.comments {
  list-style: none;
  margin: 0 0 0.75rem;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.c-meta {
  font-size: 0.75rem;
  color: var(--muted);
}
.comment-form {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  align-items: flex-start;
}
.placeholder {
  padding: 2rem 1rem;
  text-align: center;
}
.banner {
  font-size: 0.9rem;
  padding: 0.5rem 0.65rem;
  border-radius: 8px;
  background: rgba(126, 184, 218, 0.12);
  border: 1px solid rgba(126, 184, 218, 0.25);
  margin: 0 0 0.75rem;
}
.banner.warn {
  background: rgba(200, 100, 80, 0.12);
  border-color: rgba(200, 100, 80, 0.3);
}
.muted {
  color: var(--muted);
}
</style>
