<script setup lang="ts">
defineProps<{
  modelValue: string | number
  label?: string
  options: { value: string | number; label: string }[]
  error?: string
  id?: string
}>()
defineEmits<{ 'update:modelValue': [value: string] }>()
</script>

<template>
  <label class="field">
    <span v-if="label" class="field__label">{{ label }}</span>
    <select
      :id="id"
      class="field__select"
      :class="{ 'field__select--error': error }"
      :value="modelValue"
      @change="$emit('update:modelValue', ($event.target as HTMLSelectElement).value)"
    >
      <option v-for="opt in options" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
    </select>
    <span v-if="error" class="field__error" role="alert">{{ error }}</span>
  </label>
</template>

<style scoped>
.field {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.field__label {
  font-size: 14px;
  font-weight: 500;
}
.field__select {
  min-height: 44px;
  padding: 12px;
  background: var(--color-white);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  font: inherit;
}
.field__select:focus {
  outline: none;
  box-shadow: 0 0 0 4px rgba(111, 179, 255, 0.12);
}
.field__error {
  font-size: 13px;
  color: var(--color-error);
}
</style>
