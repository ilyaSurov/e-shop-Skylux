<script setup lang="ts">
import IconClose from '@/components/icons/IconClose.vue'

defineProps<{ title: string; open: boolean }>()
defineEmits<{ close: [] }>()
</script>

<template>
  <Teleport to="body">
    <div v-if="open" class="modal-backdrop" @click.self="$emit('close')">
      <div class="modal" role="dialog" :aria-labelledby="'modal-title'">
        <header class="modal__head">
          <h2 id="modal-title" class="modal__title">{{ title }}</h2>
          <button type="button" class="modal__close" aria-label="Закрыть" @click="$emit('close')">
            <IconClose />
          </button>
        </header>
        <div class="modal__body">
          <slot />
        </div>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.modal-backdrop {
  position: fixed;
  inset: 0;
  z-index: 200;
  background: rgba(43, 43, 43, 0.4);
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 16px;
}
.modal {
  background: var(--color-white);
  border-radius: var(--radius-lg);
  max-width: 480px;
  width: 100%;
  max-height: 90vh;
  overflow: auto;
  box-shadow: var(--shadow-hover);
}
.modal__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 20px 24px;
  border-bottom: 1px solid var(--color-border);
}
.modal__title {
  font-size: 20px;
  font-family: var(--font-secondary);
}
.modal__close {
  width: 44px;
  height: 44px;
  border: none;
  background: transparent;
  cursor: pointer;
  color: var(--color-muted);
  display: flex;
  align-items: center;
  justify-content: center;
}
.modal__close :deep(svg) {
  width: 24px;
  height: 24px;
}
.modal__body {
  padding: 24px;
}
</style>
