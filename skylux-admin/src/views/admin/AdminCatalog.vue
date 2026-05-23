<script setup lang="ts">
const materials = [
  { name: "ПВХ матовый белый", sku: "PVC-M-W", stock: "1 240 м²" },
  { name: "ПВХ глянец «Облако»", sku: "PVC-G-CL", stock: "860 м²" },
  { name: "Ткань Descor беж", sku: "DSC-BG", stock: "320 м²" },
];
</script>

<template>
  <div>
    <header class="page-head">
      <h1>Каталог материалов</h1>
      <p class="sub">Остатки и SKU для согласования с производством.</p>
    </header>
    <div class="card-grid cols-3">
      <article v-for="m in materials" :key="m.sku" class="panel">
        <h2 class="title">{{ m.name }}</h2>
        <p class="muted">Артикул: {{ m.sku }}</p>
        <p class="stock">На складе: <strong>{{ m.stock }}</strong></p>
      </article>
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
.title {
  margin: 0 0 0.35rem;
  font-size: 1.05rem;
}
.muted {
  margin: 0 0 0.75rem;
  color: var(--muted);
  font-size: 0.9rem;
}
.stock {
  margin: 0;
}
</style>