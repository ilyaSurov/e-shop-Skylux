<script setup lang="ts">
import { onMounted, ref } from "vue";
import { ApiError } from "@/api/client";
import {
  getOrder,
  listOrders,
  patchOrderStatus,
  type OrderDetail,
  type OrderRow,
} from "@/api/admin";

const orders = ref<OrderRow[]>([]);
const selected = ref<OrderDetail | null>(null);
const loading = ref(true);
const detailLoading = ref(false);
const saving = ref(false);
const error = ref("");
const statusDraft = ref("new");

const statuses = ["new", "confirmed", "shipped", "completed", "cancelled"];

function fmtDate(iso: string) {
  return new Date(iso).toLocaleString("ru-RU");
}

function fmtMoney(n: number) {
  return new Intl.NumberFormat("ru-RU", {
    style: "currency",
    currency: "RUB",
    maximumFractionDigits: 0,
  }).format(n);
}

function deliveryLabel(v: string) {
  const map: Record<string, string> = {
    pickup: "Самовывоз",
    courier: "Курьер",
    delivery: "Доставка",
  };
  return map[v] ?? v;
}

function paymentLabel(v: string) {
  const map: Record<string, string> = { online: "Онлайн", cash: "Наличные" };
  return map[v] ?? v;
}

async function load() {
  loading.value = true;
  error.value = "";
  try {
    orders.value = await listOrders();
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка загрузки";
  } finally {
    loading.value = false;
  }
}

async function openOrder(id: string) {
  detailLoading.value = true;
  try {
    selected.value = await getOrder(id);
    statusDraft.value = selected.value.status;
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Не удалось открыть заказ";
  } finally {
    detailLoading.value = false;
  }
}

async function saveStatus() {
  if (!selected.value) return;
  saving.value = true;
  try {
    await patchOrderStatus(selected.value.id, statusDraft.value);
    await load();
    await openOrder(selected.value.id);
  } catch (e) {
    error.value = e instanceof ApiError ? e.message : "Ошибка сохранения";
  } finally {
    saving.value = false;
  }
}

onMounted(load);
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Заказы</h1>
      <p class="sub">Откройте заказ, чтобы увидеть состав и данные доставки.</p>
    </header>

    <p v-if="error" class="error">{{ error }}</p>

    <div class="grid">
      <section class="panel list">
        <p v-if="loading" class="muted">Загрузка…</p>

        <table v-else class="table">
          <thead>
            <tr>
              <th>№</th>
              <th>Клиент</th>
              <th>Статус</th>
              <th>Сумма</th>
              <th>Дата</th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="o in orders"
              :key="o.id"
              class="row-click"
              :class="{ active: selected?.id === o.id }"
              @click="openOrder(o.id)"
            >
              <td>{{ o.orderNumber }}</td>
              <td>
                {{ o.customerName }}<br />
                <span class="muted small">{{ o.phone }}</span>
              </td>
              <td><span class="badge">{{ o.status }}</span></td>
              <td>{{ fmtMoney(o.total) }}</td>
              <td>{{ fmtDate(o.createdAt) }}</td>
            </tr>
            <tr v-if="!orders.length">
              <td colspan="5" class="muted">Заказов пока нет</td>
            </tr>
          </tbody>
        </table>
      </section>

      <section v-if="selected" class="panel detail">
        <p v-if="detailLoading" class="muted">Загрузка карточки заказа…</p>
        <template v-else>
          <h2>Заказ {{ selected.orderNumber }}</h2>
          <dl class="meta">
            <div><dt>Клиент</dt><dd>{{ selected.customerName }}</dd></div>
            <div><dt>Телефон</dt><dd>{{ selected.phone }}</dd></div>
            <div><dt>Email</dt><dd>{{ selected.email }}</dd></div>
            <div><dt>Доставка</dt><dd>{{ deliveryLabel(selected.delivery) }}</dd></div>
            <div v-if="selected.address"><dt>Адрес</dt><dd>{{ selected.address }}</dd></div>
            <div><dt>Оплата</dt><dd>{{ paymentLabel(selected.payment) }}</dd></div>
            <div v-if="selected.comment"><dt>Комментарий</dt><dd>{{ selected.comment }}</dd></div>
            <div><dt>Согласие</dt><dd>{{ selected.consent ? "Да" : "Нет" }}</dd></div>
          </dl>

          <label class="field">
            <span>Статус</span>
            <select v-model="statusDraft">
              <option v-for="s in statuses" :key="s" :value="s">{{ s }}</option>
            </select>
          </label>
          <button type="button" class="btn primary" :disabled="saving" @click="saveStatus">
            {{ saving ? "Сохранение…" : "Сохранить статус" }}
          </button>

          <h3>Состав заказа</h3>
          <table class="table compact">
            <thead>
              <tr>
                <th>Товар</th>
                <th>Артикул</th>
                <th>Кол-во</th>
                <th>Цена</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="it in selected.items" :key="it.id">
                <td>{{ it.title }}</td>
                <td>{{ it.sku || "—" }}</td>
                <td>{{ it.quantity }}</td>
                <td>{{ fmtMoney(it.price) }}</td>
              </tr>
            </tbody>
          </table>
        </template>
      </section>

      <section v-else class="panel detail muted-box">
        <p>Выберите заказ в списке</p>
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
.small {
  font-size: 0.8rem;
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
.field {
  display: flex;
  flex-direction: column;
  gap: 0.35rem;
  margin: 0.75rem 0;
  font-size: 0.9rem;
}
.field select {
  padding: 0.5rem;
  border-radius: 8px;
  border: 1px solid var(--border);
  background: rgba(8, 12, 18, 0.55);
  color: var(--text);
}
.compact th,
.compact td {
  padding: 0.45rem 0.55rem;
}
.muted-box {
  display: grid;
  place-items: center;
  min-height: 220px;
  color: var(--muted);
}
</style>
