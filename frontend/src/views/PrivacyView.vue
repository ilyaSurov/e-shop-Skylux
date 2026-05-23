<script setup lang="ts">
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
</script>

<template>
  <div class="page container legal">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Политика конфиденциальности' }]" />
    <h1 class="page-title">Политика конфиденциальности</h1>
    <p>
      Настоящая политика описывает порядок обработки персональных данных на сайте «Небеса». Отправляя формы
      заявки или оформляя заказ, вы соглашаетесь на обработку указанных данных для связи и исполнения
      договора.
    </p>
    <h2>Какие данные собираем</h2>
    <p>Имя, телефон, email, адрес, параметры расчёта потолка, UTM-метки, данные заказа.</p>
    <h2>Цели обработки</h2>
    <p>Обработка заявок, оформление заказов, обратная связь, аналитика (после подключения метрик).</p>
    <h2>Хранение и защита</h2>
    <p>Данные хранятся на защищённых серверах с доступом по HTTPS. Срок хранения — согласно законодательству РФ.</p>
    <h2>Контакты</h2>
    <p>По вопросам персональных данных: <a href="mailto:privacy@nebesa.ru">privacy@nebesa.ru</a></p>
  </div>
</template>

<style scoped>
.legal h2 {
  font-size: 20px;
  margin: 24px 0 8px;
  font-family: var(--font-secondary);
}
.legal p {
  line-height: 1.6;
  color: var(--color-muted);
  margin-bottom: 12px;
}
</style>
