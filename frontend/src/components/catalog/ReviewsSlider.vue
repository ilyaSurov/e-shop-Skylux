<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import type { Review } from '@/types'
import ReviewCard from '@/components/catalog/ReviewCard.vue'
import IconChevron from '@/components/icons/IconChevron.vue'

const props = defineProps<{
  reviews: Review[]
}>()

const GAP = 24

const viewportEl = ref<HTMLElement | null>(null)
const viewportWidth = ref(0)

function slidesPerViewFor(w: number): number {
  if (w < 640) return 1
  if (w < 1024) return 2
  return 3
}

const slidesPerView = computed(() => slidesPerViewFor(viewportWidth.value))

const maxIndex = computed(() =>
  Math.max(0, props.reviews.length - slidesPerView.value),
)

const currentIndex = ref(0)

const slideWidthPx = computed(() => {
  const spv = slidesPerView.value
  const W = viewportWidth.value
  if (!W || spv < 1) return 0
  return (W - GAP * (spv - 1)) / spv
})

const slideStride = computed(() => slideWidthPx.value + GAP)

const translatePx = computed(() => -currentIndex.value * slideStride.value)

watch([() => props.reviews.length, slidesPerView], () => {
  currentIndex.value = Math.min(currentIndex.value, maxIndex.value)
})

let ro: ResizeObserver | undefined

function onResize() {
  if (!viewportEl.value) return
  viewportWidth.value = viewportEl.value.getBoundingClientRect().width
}

onMounted(() => {
  if (!viewportEl.value) return
  onResize()
  ro = new ResizeObserver(onResize)
  ro.observe(viewportEl.value)
})

onBeforeUnmount(() => {
  ro?.disconnect()
})

function prev() {
  currentIndex.value = Math.max(0, currentIndex.value - 1)
}

function next() {
  currentIndex.value = Math.min(maxIndex.value, currentIndex.value + 1)
}

const canNavigate = computed(() => maxIndex.value > 0)

const dotCount = computed(() => maxIndex.value + 1)
</script>

<template>
  <div class="reviews-slider" role="region" aria-roledescription="carousel" aria-label="Отзывы клиентов">
    <div v-if="canNavigate" class="reviews-slider__head">
      <button
        type="button"
        class="reviews-slider__nav"
        aria-label="Предыдущие отзывы"
        :disabled="currentIndex <= 0"
        @click="prev"
      >
        <IconChevron class="reviews-slider__icon reviews-slider__icon--prev" />
      </button>
      <button
        type="button"
        class="reviews-slider__nav"
        aria-label="Следующие отзывы"
        :disabled="currentIndex >= maxIndex"
        @click="next"
      >
        <IconChevron class="reviews-slider__icon" />
      </button>
    </div>

    <div ref="viewportEl" class="reviews-slider__viewport">
      <div
        class="reviews-slider__track"
        :style="{
          transform: `translate3d(${translatePx}px, 0, 0)`,
          gap: `${GAP}px`,
        }"
      >
        <div
          v-for="r in reviews"
          :key="r.id"
          class="reviews-slider__slide"
          :style="{
            width: slideWidthPx > 0 ? `${slideWidthPx}px` : undefined,
          }"
          role="group"
          aria-roledescription="slide"
        >
          <ReviewCard :review="r" />
        </div>
      </div>
    </div>

    <div
      v-if="canNavigate && dotCount > 1"
      class="reviews-slider__dots"
      role="tablist"
      aria-label="Страницы отзывов"
    >
      <button
        v-for="page in dotCount"
        :key="page"
        type="button"
        class="reviews-slider__dot"
        :class="{ 'reviews-slider__dot--active': currentIndex === page - 1 }"
        :aria-label="`Слайд ${page} из ${dotCount}`"
        :aria-current="currentIndex === page - 1 ? 'true' : undefined"
        @click="currentIndex = page - 1"
      />
    </div>
  </div>
</template>

<style scoped>
.reviews-slider {
  position: relative;
  margin-top: 8px;
}

.reviews-slider__head {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  margin-bottom: 16px;
}

.reviews-slider__nav {
  width: 44px;
  height: 44px;
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  background: var(--color-white);
  color: var(--color-text);
  cursor: pointer;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition:
    background var(--transition),
    color var(--transition),
    opacity var(--transition);
}

.reviews-slider__nav:hover:not(:disabled) {
  background: var(--color-surface);
  color: var(--color-primary);
}

.reviews-slider__nav:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.reviews-slider__icon {
  width: 22px;
  height: 22px;
}

.reviews-slider__icon--prev {
  transform: rotate(180deg);
}

.reviews-slider__viewport {
  overflow: hidden;
  margin: 0 -2px;
  padding: 2px;
}

.reviews-slider__track {
  display: flex;
  align-items: stretch;
  transition: transform 0.4s cubic-bezier(0.33, 1, 0.68, 1);
  will-change: transform;
}

.reviews-slider__slide {
  flex-grow: 0;
  flex-shrink: 0;
  min-width: 0;
}

.reviews-slider__slide :deep(.review) {
  height: 100%;
}

.reviews-slider__dots {
  display: flex;
  justify-content: center;
  gap: 8px;
  margin-top: 20px;
}

.reviews-slider__dot {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  border: none;
  padding: 0;
  background: var(--color-border);
  cursor: pointer;
  transition:
    transform 0.2s ease,
    background 0.2s ease;
}

.reviews-slider__dot:hover {
  background: var(--color-muted);
}

.reviews-slider__dot--active {
  background: var(--color-primary);
  transform: scale(1.15);
}

@media (max-width: 640px) {
  .reviews-slider__head {
    margin-bottom: 12px;
  }
}
</style>
