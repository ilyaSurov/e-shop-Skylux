<script setup lang="ts">
const clients = [
  { name: "Марина К.", phone: "+7 900 000-11-22", orders: 3, ltv: "182 400 ₽" },
  { name: "Сервис «Чистый дом»", phone: "+7 843 000-00-00", orders: 11, ltv: "604 900 ₽" },
];
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Клиенты</h1>
      <p class="sub">CRM-список: контакт, история заказов, LTV (пример).</p>
    </header>
    <div class="panel table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>Имя / компания</th>
            <th>Телефон</th>
            <th>Заказов</th>
            <th>LTV</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in clients" :key="c.phone">
            <td>{{ c.name }}</td>
            <td>{{ c.phone }}</td>
            <td>{{ c.orders }}</td>
            <td>{{ c.ltv }}</td>
          </tr>
        </tbody>
      </table>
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
.table-wrap {
  overflow: auto;
}
</style>