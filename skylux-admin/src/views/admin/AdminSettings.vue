<script setup lang="ts">
const toggles = [
  { key: "notify_email", label: "Почтовые уведомления о новых заказах", on: true },
  { key: "sms_measure", label: "SMS клиенту при назначении замера", on: false },
];
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Настройки магазина</h1>
      <p class="sub">Флаги интеграций и уведомлений (без сохранения в MVP).</p>
    </header>
    <div class="panel list">
      <label v-for="t in toggles" :key="t.key" class="row">
        <span>{{ t.label }}</span>
        <input type="checkbox" :checked="t.on" disabled />
      </label>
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
}
.list {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}
.row {
  display: flex;
  justify-content: space-between;
  gap: 1rem;
  align-items: center;
  color: var(--muted);
}
</style>