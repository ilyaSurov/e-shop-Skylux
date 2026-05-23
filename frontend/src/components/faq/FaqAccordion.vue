<script setup lang="ts">
import { ref } from 'vue'
import type { FaqItem } from '@/api/faq'

defineProps<{
  items: FaqItem[]
}>()

const openId = ref<string | null>(null)

function toggle(id: string) {
  openId.value = openId.value === id ? null : id
}

function isOpen(id: string) {
  return openId.value === id
}
</script>

<template>
  <div class="accordion" role="presentation">
    <div
      v-for="item in items"
      :key="item.id"
      class="accordion__item"
      :class="{ 'accordion__item--open': isOpen(item.id) }"
    >
      <button
        type="button"
        class="accordion__trigger"
        :aria-expanded="isOpen(item.id)"
        :aria-controls="`faq-panel-${item.id}`"
        :id="`faq-trigger-${item.id}`"
        @click="toggle(item.id)"
      >
        <span class="accordion__question">{{ item.question }}</span>
        <span class="accordion__icon" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="20" height="20" fill="none">
            <path
              d="M6 9l6 6 6-6"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </svg>
        </span>
      </button>
      <div
        :id="`faq-panel-${item.id}`"
        class="accordion__panel"
        role="region"
        :aria-labelledby="`faq-trigger-${item.id}`"
        :hidden="!isOpen(item.id)"
      >
        <div class="accordion__answer">{{ item.answer }}</div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.accordion {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-width: 820px;
}

.accordion__item {
  background: var(--color-surface);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-soft);
  overflow: hidden;
  transition:
    border-color var(--transition),
    box-shadow var(--transition);
}

.accordion__item:hover {
  border-color: rgba(74, 144, 194, 0.35);
}

.accordion__item--open {
  border-color: var(--color-primary);
  box-shadow: var(--shadow-hover);
}

.accordion__trigger {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 20px;
  background: transparent;
  border: none;
  cursor: pointer;
  text-align: left;
  font: inherit;
  color: var(--color-text);
}

.accordion__trigger:focus-visible {
  outline: 2px solid var(--color-primary);
  outline-offset: -2px;
}

.accordion__question {
  font-family: var(--font-secondary);
  font-size: 1.05rem;
  font-weight: 600;
  line-height: 1.35;
  flex: 1;
}

.accordion__icon {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: rgba(74, 144, 194, 0.1);
  color: var(--color-primary);
  transition: transform var(--transition), background var(--transition);
}

.accordion__item--open .accordion__icon {
  transform: rotate(180deg);
  background: var(--color-primary);
  color: #fff;
}

.accordion__panel {
  border-top: 1px solid var(--color-border);
  animation: faq-open 0.25s ease;
}

.accordion__panel[hidden] {
  display: none;
}

.accordion__answer {
  padding: 0 20px 20px;
  color: var(--color-muted);
  line-height: 1.65;
  font-size: 0.98rem;
}

@keyframes faq-open {
  from {
    opacity: 0;
    transform: translateY(-4px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

@media (max-width: 640px) {
  .accordion__trigger {
    padding: 16px;
  }
  .accordion__answer {
    padding: 0 16px 16px;
  }
}
</style>
