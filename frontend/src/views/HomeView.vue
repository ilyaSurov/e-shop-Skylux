<script setup lang="ts">
import { onMounted, ref } from 'vue'
import ImagePlaceholder from '@/components/ui/ImagePlaceholder.vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import PriceCalculator from '@/components/calculator/PriceCalculator.vue'
import CeilingCard from '@/components/catalog/CeilingCard.vue'
import ReviewsSlider from '@/components/catalog/ReviewsSlider.vue'
import ReviewSubmitForm from '@/components/catalog/ReviewSubmitForm.vue'
import { fetchCeilings } from '@/api/catalog'
import { fetchApprovedReviews } from '@/api/reviews'
import type { CeilingProduct, Review } from '@/types'
import IconRuler from '@/components/icons/IconRuler.vue'
import IconShield from '@/components/icons/IconShield.vue'
import IconTruck from '@/components/icons/IconTruck.vue'

const featured = ref<CeilingProduct[]>([])
const reviews = ref<Review[]>([])
const reviewsLoading = ref(true)

async function loadReviews() {
  reviewsLoading.value = true
  try {
    reviews.value = await fetchApprovedReviews()
  } catch {
    reviews.value = []
  } finally {
    reviewsLoading.value = false
  }
}

onMounted(async () => {
  const res = await fetchCeilings()
  featured.value = (res.data ?? []).filter((c) => c.popular).slice(0, 3)
  loadReviews()
})
</script>

<template>
  <section class="hero">
    <div class="container hero__grid">
      <div class="hero__content">
        <h1>Натяжные потолки, которые поднимают настроение</h1>
        <p>Замер, монтаж и гарантия 10 лет. Рассчитайте стоимость за минуту и оставьте заявку на бесплатный замер.</p>
        <div class="hero__cta">
          <BaseButton to="/calculator">Рассчитать стоимость</BaseButton>
          <BaseButton to="/ceilings" variant="secondary">Смотреть каталог</BaseButton>
        </div>
      </div>
      <ImagePlaceholder
        label="Hero — главный баннер"
        format="JPG, 1920×800"
        path="/images/hero/main-banner.jpg"
        aspect="16 / 9"
      />
    </div>
  </section>

  <section class="section container">
    <div class="benefits grid-3">
      <article>
        <IconRuler class="benefit-icon" />
        <h3>Бесплатный замер</h3>
        <p>Специалист приедет в удобное время и составит точную смету.</p>
      </article>
      <article>
        <IconShield class="benefit-icon" />
        <h3>Гарантия 10 лет</h3>
        <p>На полотно и работы по монтажу при соблюдении условий.</p>
      </article>
      <article>
        <IconTruck class="benefit-icon" />
        <h3>Доставка материалов</h3>
        <p>Расходники для монтажников — онлайн с доставкой по Москве.</p>
      </article>
    </div>
  </section>

  <section class="section section--surface">
    <div class="container">
      <h2 class="section-title">Калькулятор стоимости</h2>
      <PriceCalculator compact :show-lead-form="false" />
    </div>
  </section>

  <section class="section container">
    <div class="section-head">
      <h2 class="section-title">Популярные потолки</h2>
      <BaseButton to="/ceilings" variant="secondary">Весь каталог</BaseButton>
    </div>
    <div class="grid-3">
      <CeilingCard v-for="p in featured" :key="p.id" :product="p" />
    </div>
  </section>

  <section id="reviews" class="section section--surface">
    <div class="container">
      <h2 class="section-title">Отзывы клиентов</h2>
      <p v-if="reviewsLoading" class="reviews-muted">Загрузка отзывов…</p>
      <p v-else-if="!reviews.length" class="reviews-muted">Пока нет опубликованных отзывов. Станьте первым!</p>
      <ReviewsSlider v-else :reviews="reviews" />
      <ReviewSubmitForm @submitted="loadReviews" />
    </div>
  </section>
</template>

<style scoped>
.hero {
  padding: 48px 0;
  background: linear-gradient(180deg, var(--color-surface) 0%, var(--color-bg) 100%);
}
.hero__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 32px;
  align-items: center;
}
@media (max-width: 900px) {
  .hero__grid {
    grid-template-columns: 1fr;
  }
}
.hero h1 {
  font-size: clamp(32px, 5vw, 44px);
  margin-bottom: 16px;
}
.hero p {
  color: var(--color-muted);
  font-size: 18px;
  margin-bottom: 24px;
}
.hero__cta {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}
.benefit-icon {
  width: 40px;
  height: 40px;
  color: var(--color-primary);
  margin-bottom: 12px;
}
.benefits article {
  background: var(--color-white);
  padding: 24px;
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-soft);
}
.benefits h3 {
  font-size: 18px;
  margin-bottom: 8px;
}
.section--surface {
  background: var(--color-surface);
}
.section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 24px;
  flex-wrap: wrap;
  gap: 12px;
}
.reviews-muted {
  color: var(--color-muted);
  margin-bottom: 8px;
}
</style>
