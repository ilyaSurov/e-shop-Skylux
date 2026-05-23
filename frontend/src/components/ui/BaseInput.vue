<script setup lang="ts">
defineProps<{
  modelValue: string | number
  label?: string
  type?: string
  placeholder?: string
  error?: string
  id?: string
  required?: boolean
  min?: number
  max?: number
  step?: number
}>()
defineEmits<{ 'update:modelValue': [value: string | number] }>()
</script>

<template>
  <label class="field">
    <span v-if="label" class="field__label">{{ label }}<span v-if="required" class="req">*</span></span>
    <input
      :id="id"
      class="field__input"
      :class="{ 'field__input--error': error }"
      :type="type ?? 'text'"
      :value="modelValue"
      :placeholder="placeholder"
      :required="required"
      :min="min"
      :max="max"
      :step="step"
      @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
    />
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
.req {
  color: var(--color-error);
}
.field__input {
  min-height: 44px;
  padding: 12px;
  background: var(--color-white);
  border: 1px solid var(--color-border);
  border-radius: var(--radius-md);
  font: inherit;
  color: var(--color-text);
  transition: box-shadow var(--transition);
}
.field__input:focus {
  outline: none;
  box-shadow: 0 0 0 4px rgba(111, 179, 255, 0.12);
  border-color: var(--color-primary);
}
.field__input--error {
  border-color: var(--color-error);
}
.field__error {
  font-size: 13px;
  color: var(--color-error);
}
</style>
