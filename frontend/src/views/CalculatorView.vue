<script setup lang="ts">
import { useRoute } from 'vue-router'
import Breadcrumbs from '@/components/ui/Breadcrumbs.vue'
import PriceCalculator from '@/components/calculator/PriceCalculator.vue'
import type { CeilingType } from '@/types'

const route = useRoute()
const defaultType = (route.query.type as CeilingType) || undefined
</script>

<template>
  <div class="page container">
    <Breadcrumbs :items="[{ label: 'Главная', to: '/' }, { label: 'Калькулятор' }]" />
    <h1 class="page-title">Калькулятор стоимости потолка</h1>
    <p class="page-lead">Рассчитайте ориентировочную стоимость и оставьте заявку на бесплатный замер.</p>
    <PriceCalculator :default-ceiling-type="defaultType" />
  </div>
</template>
