<script setup lang="ts">
import { ref } from 'vue'
import BaseModal from '@/components/ui/BaseModal.vue'
import QuickLeadForm from '@/components/forms/QuickLeadForm.vue'

const leadOpen = ref(false)
const year = new Date().getFullYear()
</script>

<template>
  <footer class="footer">
    <div class="container footer__grid">
      <div>
        <p class="footer__brand">Небеса</p>
        <p class="footer__desc">Натяжные потолки и расходные материалы с 2010 года</p>
      </div>
      <div>
        <p class="footer__title">Каталог</p>
        <RouterLink to="/ceilings">Потолки</RouterLink>
        <RouterLink to="/materials">Материалы</RouterLink>
        <RouterLink to="/gallery">Наши работы</RouterLink>
      </div>
      <div>
        <p class="footer__title">Клиентам</p>
        <RouterLink to="/calculator">Калькулятор</RouterLink>
        <RouterLink to="/faq">FAQ</RouterLink>
        <RouterLink to="/blog">Блог</RouterLink>
        <RouterLink to="/account">Личный кабинет</RouterLink>
      </div>
      <div>
        <p class="footer__title">Контакты</p>
        <a href="tel:+74951234567">+7 (495) 123-45-67</a>
        <a href="mailto:info@nebesa.ru">info@nebesa.ru</a>
        <p>Москва, ул. Примерная, 1</p>
        <button type="button" class="footer__cta" @click="leadOpen = true">Оставить заявку</button>
      </div>
    </div>
    <div class="container footer__bottom">
      <p>© {{ year }} Небеса. Все права защищены.</p>
      <RouterLink to="/privacy">Политика конфиденциальности</RouterLink>
    </div>
    <BaseModal title="Заявка" :open="leadOpen" @close="leadOpen = false">
      <QuickLeadForm @success="leadOpen = false" />
    </BaseModal>
  </footer>
</template>

<style scoped>
.footer {
  background: var(--color-surface);
  padding: 48px 0 24px;
  margin-top: 48px;
}
.footer__grid {
  display: grid;
  grid-template-columns: 1.5fr 1fr 1fr 1fr;
  gap: 32px;
  margin-bottom: 32px;
}
@media (max-width: 768px) {
  .footer__grid {
    grid-template-columns: 1fr 1fr;
  }
}
.footer__brand {
  font-family: var(--font-secondary);
  font-size: 24px;
  font-weight: 700;
  margin-bottom: 8px;
}
.footer__desc {
  color: var(--color-muted);
  font-size: 14px;
}
.footer__title {
  font-weight: 600;
  margin-bottom: 12px;
}
.footer a,
.footer__cta {
  display: block;
  color: var(--color-muted);
  font-size: 14px;
  margin-bottom: 8px;
  background: none;
  border: none;
  padding: 0;
  cursor: pointer;
  text-align: left;
  font-family: inherit;
}
.footer a:hover,
.footer__cta:hover {
  color: var(--color-primary);
}
.footer__cta {
  margin-top: 8px;
  font-weight: 600;
  color: var(--color-primary);
}
.footer__bottom {
  display: flex;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 8px;
  padding-top: 24px;
  border-top: 1px solid var(--color-border);
  font-size: 13px;
  color: var(--color-muted);
}
</style>
