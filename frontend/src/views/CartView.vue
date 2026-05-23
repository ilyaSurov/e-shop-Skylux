<script setup lang="ts">
import { useRouter } from 'vue-router'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import { useCartStore } from '@/stores/cart'

const cart = useCartStore()
const router = useRouter()
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Корзина' }]" />
    <h1 class="page-title">Корзина</h1>
    <p v-if="!cart.items.length" class="empty">Корзина пуста. <RouterLink to="/materials">Перейти в каталог</RouterLink></p>
    <table v-else class="cart-table">
      <thead>
        <tr>
          <th>Товар</th>
          <th>Цена</th>
          <th>Кол-во</th>
          <th>Сумма</th>
          <th />
        </tr>
      </thead>
      <tbody>
        <tr v-for="item in cart.items" :key="item.productId">
          <td>
            <RouterLink :to="{ name: 'material-detail', params: { slug: item.slug } }">{{ item.title }}</RouterLink>
            <span class="sku">{{ item.sku }}</span>
          </td>
          <td>{{ item.price }} ₽</td>
          <td>
            <input
              type="number"
              min="1"
              :value="item.quantity"
              @change="cart.setQuantity(item.productId, Number(($event.target as HTMLInputElement).value))"
            />
          </td>
          <td>{{ item.price * item.quantity }} ₽</td>
          <td>
            <button type="button" class="remove" @click="cart.remove(item.productId)">×</button>
          </td>
        </tr>
      </tbody>
    </table>
    <footer v-if="cart.items.length" class="cart-footer">
      <p class="total">Итого: <strong>{{ cart.totalSum }} ₽</strong></p>
      <BaseButton @click="router.push('/checkout')">Оформить заказ</BaseButton>
    </footer>
  </div>
</template>

<style scoped>
.empty {
  color: var(--color-muted);
  padding: 32px 0;
}
.cart-table {
  width: 100%;
  border-collapse: collapse;
  background: var(--color-white);
  border-radius: var(--radius-lg);
  overflow: hidden;
  box-shadow: var(--shadow-soft);
}
.cart-table th,
.cart-table td {
  padding: 16px;
  text-align: left;
  border-bottom: 1px solid var(--color-border);
}
.sku {
  display: block;
  font-size: 12px;
  color: var(--color-muted);
}
.cart-table input {
  width: 64px;
  min-height: 40px;
  padding: 8px;
  border: 1px solid var(--color-border);
  border-radius: var(--radius-sm);
}
.remove {
  width: 44px;
  height: 44px;
  border: none;
  background: transparent;
  font-size: 24px;
  cursor: pointer;
  color: var(--color-muted);
}
.cart-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-top: 24px;
  flex-wrap: wrap;
  gap: 16px;
}
.total {
  font-size: 20px;
}
@media (max-width: 600px) {
  .cart-table thead {
    display: none;
  }
  .cart-table tr {
    display: block;
    margin-bottom: 16px;
    border-bottom: 2px solid var(--color-border);
  }
  .cart-table td {
    display: block;
  }
}
</style>
