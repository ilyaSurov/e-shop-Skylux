<script setup lang="ts">
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'О компании' }]" />
    <h1 class="page-title">О компании «Небеса»</h1>
    <div class="about">
      <div>
        <p class="page-lead">
          С 2010 года мы проектируем, производим и монтируем натяжные потолки для квартир, домов и коммерческих
          объектов в Москве и области.
        </p>
        <p>
          Наша команда — замерщики, монтажники и менеджеры с опытом от 5 лет. Мы работаем только с сертифицированными
          полотнами и даём гарантию на монтаж до 10 лет.
        </p>
        <p>
          Для профессионалов доступен интернет-магазин расходных материалов: ленты, профили, герметики и
          инструмент.
        </p>
        <BaseButton to="/contacts">Связаться с нами</BaseButton>
      </div>
      <ImagePlaceholder
        label="О компании — команда или офис"
        format="JPG, 800×600"
        path="/images/about/team.jpg"
        aspect="4 / 3"
      />
    </div>
  </div>
</template>

<style scoped>
.about {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 40px;
  align-items: start;
}
@media (max-width: 768px) {
  .about {
    grid-template-columns: 1fr;
  }
}
.about p {
  margin-bottom: 16px;
  line-height: 1.6;
}
.about .btn {
  margin-top: 16px;
}
</style>
