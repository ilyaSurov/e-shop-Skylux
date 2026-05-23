<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    latitude: number
    longitude: number
    zoom?: number
    /** Подпись для скринридеров и ссылки «Открыть в Яндекс.Картах». */
    address?: string
    title?: string
    aspect?: string
  }>(),
  {
    zoom: 16,
    title: 'Карта',
    aspect: '4 / 3',
  },
)

/** Бесплатный embed: https://yandex.ru/dev/maps/mapwidget/ (без API-ключа). */
const embedSrc = computed(() => {
  const custom = import.meta.env.VITE_YANDEX_MAP_EMBED_SRC?.trim()
  if (custom) return custom

  const ll = `${props.longitude}%2C${props.latitude}`
  const pt = `${props.longitude}%2C${props.latitude},pm2rdm`
  return `https://yandex.ru/map-widget/v1/?ll=${ll}&z=${props.zoom}&pt=${pt}&lang=ru_RU`
})

const externalHref = computed(() => {
  if (props.address) {
    return `https://yandex.ru/maps/?text=${encodeURIComponent(props.address)}`
  }
  return `https://yandex.ru/maps/?pt=${props.longitude},${props.latitude}&z=${props.zoom}&l=map`
})
</script>

<template>
  <div class="yandex-map" :style="{ aspectRatio: aspect }">
    <iframe
      class="yandex-map__frame"
      :src="embedSrc"
      :title="title"
      allowfullscreen
      loading="lazy"
      referrerpolicy="no-referrer-when-downgrade"
    />
    <a
      class="yandex-map__link"
      :href="externalHref"
      target="_blank"
      rel="noopener noreferrer"
    >
      Открыть в Яндекс.Картах
    </a>
  </div>
</template>

<style scoped>
.yandex-map {
  position: relative;
  width: 100%;
  min-height: 280px;
  border-radius: var(--radius-md, 8px);
  overflow: hidden;
  border: 1px solid var(--color-border);
  background: var(--color-surface);
}
.yandex-map__frame {
  position: absolute;
  inset: 0;
  width: 100%;
  height: 100%;
  border: 0;
}
.yandex-map__link {
  position: absolute;
  right: 12px;
  bottom: 12px;
  z-index: 1;
  padding: 6px 12px;
  font-size: 13px;
  line-height: 1.3;
  color: var(--color-text);
  background: rgba(255, 255, 255, 0.92);
  border-radius: 6px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.12);
  text-decoration: none;
}
.yandex-map__link:hover {
  color: var(--color-primary);
}
</style>
