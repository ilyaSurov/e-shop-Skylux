<script setup lang="ts">
import { computed, ref } from 'vue'
import { isUploadedMedia, resolveMediaUrl } from '@/utils/media'

const props = withDefaults(
  defineProps<{
    format?: string
    path?: string
    aspect?: string
    label?: string
    fromApi?: boolean
  }>(),
  {
    format: 'WebP',
    aspect: '4 / 3',
    label: 'Изображение',
    fromApi: false,
  },
)

const loadError = ref(false)

const src = computed(() => {
  if (!props.path || loadError.value) return ''
  return resolveMediaUrl(props.path)
})

const showImage = computed(() => Boolean(src.value))

function onError() {
  loadError.value = true
}
</script>

<template>
  <div
    class="media"
    :class="{ 'media--photo': showImage }"
    :style="{ aspectRatio: aspect }"
    role="img"
    :aria-label="label"
  >
    <img
      v-if="showImage"
      :src="src"
      :alt="label"
      class="media__img"
      loading="lazy"
      @error="onError"
    />
    <template v-else>
      <svg class="media__icon" viewBox="0 0 48 48" fill="none" aria-hidden="true">
        <rect x="4" y="8" width="40" height="32" rx="4" stroke="currentColor" stroke-width="2" />
        <circle cx="16" cy="20" r="4" stroke="currentColor" stroke-width="2" />
        <path
          d="M8 36l12-12 8 8 6-6 6 10"
          stroke="currentColor"
          stroke-width="2"
          stroke-linecap="round"
          stroke-linejoin="round"
        />
      </svg>
      <p class="media__label">{{ label }}</p>
      <p v-if="path && !fromApi" class="media__meta"><strong>Формат:</strong> {{ format }}</p>
      <p v-if="path && isUploadedMedia(path)" class="media__hint">Загружено в админке</p>
      <p v-else-if="path" class="media__path">{{ path }}</p>
    </template>
  </div>
</template>

<style scoped>
.media {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 8px;
  padding: 16px;
  background: linear-gradient(135deg, var(--color-surface) 0%, #dce8f5 100%);
  border: 1px dashed var(--color-border);
  border-radius: var(--radius-md);
  color: var(--color-muted);
  text-align: center;
  width: 100%;
  overflow: hidden;
}
.media--photo {
  padding: 0;
  border-style: solid;
  background: #e8eef4;
}
.media__img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.media__icon {
  width: 48px;
  height: 48px;
  color: var(--color-primary);
  opacity: 0.7;
}
.media__label {
  font-weight: 600;
  color: var(--color-text);
  font-size: 14px;
}
.media__meta,
.media__hint {
  font-size: 12px;
}
.media__path {
  font-size: 11px;
  font-family: ui-monospace, monospace;
  word-break: break-all;
  max-width: 100%;
  color: var(--color-primary);
}
</style>
