<script setup lang="ts">
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import QuickLeadForm from '@/components/forms/QuickLeadForm.vue'
import CallbackForm from '@/components/forms/CallbackForm.vue'
import YandexMap from '@/components/ui/YandexMap.vue'
import { OFFICE_ADDRESS, OFFICE_COORDS, OFFICE_MAP_ZOOM } from '@/config/contacts'
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Контакты' }]" />
    <h1 class="page-title">Контакты</h1>
    <div class="contacts">
      <div>
        <p><strong>Телефон:</strong> <a href="tel:+74951234567">+7 (495) 123-45-67</a></p>
        <p><strong>Email:</strong> <a href="mailto:info@nebesa.ru">info@nebesa.ru</a></p>
        <p><strong>Адрес:</strong> {{ OFFICE_ADDRESS }}</p>
        <p><strong>Режим:</strong> Пн–Сб 9:00–20:00</p>
        <h2 class="section-title">Быстрая заявка</h2>
        <QuickLeadForm />
        <h2 class="section-title">Обратный звонок</h2>
        <CallbackForm />
      </div>
      <YandexMap
        :latitude="OFFICE_COORDS.latitude"
        :longitude="OFFICE_COORDS.longitude"
        :zoom="OFFICE_MAP_ZOOM"
        :address="OFFICE_ADDRESS"
        title="Офис на карте"
        aspect="4 / 3"
      />
    </div>
  </div>
</template>

<style scoped>
.contacts {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 40px;
}
@media (max-width: 900px) {
  .contacts {
    grid-template-columns: 1fr;
  }
}
.contacts p {
  margin-bottom: 12px;
}
.section-title {
  margin-top: 32px;
  font-size: 20px;
}
</style>
