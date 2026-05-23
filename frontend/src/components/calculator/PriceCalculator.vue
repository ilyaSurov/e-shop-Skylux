<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import BaseButton from '@/components/ui/BaseButton.vue'
import BaseInput from '@/components/ui/BaseInput.vue'
import BaseSelect from '@/components/ui/BaseSelect.vue'
import {
  CALC_DISCLAIMER,
  CEILING_TYPE_LABELS,
  COMPLEXITY_LABELS,
  MAX_AREA,
  MAX_DIMENSION,
  MAX_SPOTLIGHTS,
  MIN_AREA,
} from '@/config/calculator.config'
import { createLead } from '@/api/leads'
import { saveCalculation } from '@/api/calculator'
import { formatPhone, isValidPhone } from '@/composables/usePhoneMask'
import { getUtmParams } from '@/composables/useUtm'
import type { CalcInput, CalcResult, CeilingType } from '@/types'
import { calculatePrice, resolveArea } from '@/utils/pricing'

const props = withDefaults(
  defineProps<{
    compact?: boolean
    defaultCeilingType?: CeilingType
    ceilingSlug?: string
    showLeadForm?: boolean
  }>(),
  { compact: false, showLeadForm: true },
)

const areaMode = ref<'area' | 'dimensions'>('dimensions')
const input = reactive<CalcInput>({
  areaMode: 'dimensions',
  area: 18,
  length: 6,
  width: 3,
  ceilingType: props.defaultCeilingType ?? 'matte',
  corners: 4,
  spotlights: 4,
  hasChandelier: false,
  pipeBypasses: 0,
  complexity: 'simple',
  promoCode: '',
})

watch(
  () => props.defaultCeilingType,
  (t) => {
    if (t) input.ceilingType = t
  },
)

watch(areaMode, (m) => {
  input.areaMode = m
})

const errors = ref<Record<string, string>>({})
const result = computed<CalcResult>(() => calculatePrice({ ...input, areaMode: areaMode.value }))
const totalFormatted = computed(() =>
  new Intl.NumberFormat('ru-RU', { style: 'currency', currency: 'RUB', maximumFractionDigits: 0 }).format(
    result.value.total,
  ),
)

const typeOptions = Object.entries(CEILING_TYPE_LABELS).map(([value, label]) => ({ value, label }))
const complexityOptions = Object.entries(COMPLEXITY_LABELS).map(([value, label]) => ({
  value,
  label,
}))

function validateCalc(): boolean {
  const e: Record<string, string> = {}
  const area = resolveArea({ ...input, areaMode: areaMode.value })
  if (area < MIN_AREA || area > MAX_AREA) e.area = `Площадь от ${MIN_AREA} до ${MAX_AREA} м²`
  if (areaMode.value === 'dimensions') {
    if (input.length < 1 || input.length > MAX_DIMENSION) e.length = 'Укажите длину от 1 до 30 м'
    if (input.width < 1 || input.width > MAX_DIMENSION) e.width = 'Укажите ширину от 1 до 30 м'
  }
  if (input.spotlights < 0 || input.spotlights > MAX_SPOTLIGHTS) e.spotlights = 'Некорректное количество'
  errors.value = e
  return Object.keys(e).length === 0
}

const leadName = ref('')
const leadPhone = ref('')
const leadEmail = ref('')
const leadAddress = ref('')
const leadTime = ref('')
const leadComment = ref('')
const consent = ref(false)
const submitState = ref<'idle' | 'loading' | 'success' | 'error'>('idle')
const saveLink = ref('')
const saveLoading = ref(false)

function onPhoneInput(v: string | number) {
  leadPhone.value = formatPhone(String(v))
}

async function onSave() {
  if (!validateCalc()) return
  saveLoading.value = true
  try {
    const res = await saveCalculation({ ...input, areaMode: areaMode.value }, result.value)
    if (res.data?.url) saveLink.value = res.data.url
  } finally {
    saveLoading.value = false
  }
}

async function onSubmitLead() {
  if (!validateCalc()) return
  const e: Record<string, string> = {}
  if (!leadName.value.trim()) e.name = 'Укажите имя'
  if (!isValidPhone(leadPhone.value)) e.phone = 'Укажите корректный телефон'
  if (!consent.value) e.consent = 'Необходимо согласие'
  if (Object.keys(e).length) {
    errors.value = { ...errors.value, ...e }
    return
  }
  submitState.value = 'loading'
  try {
    await createLead({
      type: 'calculator',
      name: leadName.value,
      phone: leadPhone.value,
      email: leadEmail.value || undefined,
      address: leadAddress.value || undefined,
      preferredTime: leadTime.value || undefined,
      comment: leadComment.value || undefined,
      consent: consent.value,
      utm: getUtmParams(),
      ceilingSlug: props.ceilingSlug,
      calcSnapshot: { ...result.value, input: { ...input, areaMode: areaMode.value } },
    })
    submitState.value = 'success'
  } catch {
    submitState.value = 'error'
  }
}

function reset() {
  areaMode.value = 'dimensions'
  input.area = 18
  input.length = 6
  input.width = 3
  input.ceilingType = props.defaultCeilingType ?? 'matte'
  input.corners = 4
  input.spotlights = 4
  input.hasChandelier = false
  input.pipeBypasses = 0
  input.complexity = 'simple'
  input.promoCode = ''
  errors.value = {}
  submitState.value = 'idle'
  saveLink.value = ''
}
</script>

<template>
  <div class="calc" :class="{ 'calc--compact': compact }">
    <header class="calc__head">
      <h2 class="calc__title">{{ compact ? 'Быстрый расчёт' : 'Калькулятор стоимости' }}</h2>
      <p class="calc__disclaimer">{{ CALC_DISCLAIMER }}</p>
    </header>

    <div class="calc__modes">
      <button type="button" :class="{ active: areaMode === 'dimensions' }" @click="areaMode = 'dimensions'">
        По размерам
      </button>
      <button type="button" :class="{ active: areaMode === 'area' }" @click="areaMode = 'area'">По площади</button>
    </div>

    <div class="calc__grid">
      <div class="calc__fields">
        <template v-if="areaMode === 'dimensions'">
          <BaseInput v-model.number="input.length" label="Длина, м" type="number" :min="1" :step="0.1" :error="errors.length" />
          <BaseInput v-model.number="input.width" label="Ширина, м" type="number" :min="1" :step="0.1" :error="errors.width" />
        </template>
        <BaseInput v-else v-model.number="input.area" label="Площадь, м²" type="number" :min="1" :error="errors.area" />
        <BaseSelect v-model="input.ceilingType" label="Тип полотна" :options="typeOptions" />
        <BaseSelect v-model="input.complexity" label="Сложность монтажа" :options="complexityOptions" />
        <BaseInput v-model.number="input.spotlights" label="Светильники, шт." type="number" :min="0" :error="errors.spotlights" />
        <BaseInput v-model.number="input.corners" label="Углы помещения" type="number" :min="3" :max="20" />
        <BaseInput v-model.number="input.pipeBypasses" label="Обходы труб" type="number" :min="0" />
        <label class="check">
          <input v-model="input.hasChandelier" type="checkbox" />
          <span>Установка люстры</span>
        </label>
        <BaseInput v-if="!compact" :model-value="input.promoCode ?? ''" label="Промокод" placeholder="NEBESA10" @update:model-value="input.promoCode = String($event) || undefined" />
      </div>

      <aside class="calc__result">
        <p class="calc__area">Площадь: <strong>{{ result.area.toFixed(1) }} м²</strong></p>
        <p class="calc__total">{{ totalFormatted }}</p>
        <ul class="calc__breakdown">
          <li v-for="(line, i) in result.breakdown" :key="i" :class="{ 'calc__breakdown-total': i === result.breakdown.length - 1 }">
            <span>{{ line.label }}</span>
            <span>{{ new Intl.NumberFormat('ru-RU').format(line.amount) }} ₽</span>
          </li>
        </ul>
        <div class="calc__actions">
          <BaseButton v-if="!compact" variant="secondary" :disabled="saveLoading" @click="onSave">
            {{ saveLoading ? 'Сохранение…' : 'Сохранить расчёт' }}
          </BaseButton>
          <BaseButton variant="ghost" @click="reset">Сбросить</BaseButton>
        </div>
        <p v-if="saveLink" class="calc__saved">
          Ссылка на расчёт: <a :href="saveLink">{{ saveLink }}</a>
        </p>
      </aside>
    </div>

    <form v-if="showLeadForm && !compact" class="calc__lead" @submit.prevent="onSubmitLead">
      <h3>Оставить заявку на замер</h3>
      <div class="calc__lead-grid">
        <BaseInput v-model="leadName" label="Имя" required :error="errors.name" />
        <BaseInput :model-value="leadPhone" label="Телефон" required :error="errors.phone" @update:model-value="onPhoneInput" />
        <BaseInput v-model="leadEmail" label="Email" type="email" />
        <BaseInput v-model="leadAddress" label="Адрес" />
        <BaseInput v-model="leadTime" label="Удобное время звонка" />
        <BaseInput v-model="leadComment" label="Комментарий" />
      </div>
      <label class="check">
        <input v-model="consent" type="checkbox" required />
        <span>Согласен на обработку персональных данных</span>
      </label>
      <p v-if="errors.consent" class="err">{{ errors.consent }}</p>
      <BaseButton type="submit" :disabled="submitState === 'loading'">
        {{ submitState === 'loading' ? 'Отправка…' : 'Оставить заявку на замер' }}
      </BaseButton>
      <p v-if="submitState === 'success'" class="ok" role="status">Заявка отправлена! Мы свяжемся с вами.</p>
      <p v-if="submitState === 'error'" class="err" role="alert">Ошибка отправки. Попробуйте позже.</p>
    </form>
  </div>
</template>

<style scoped>
.calc {
  background: var(--color-white);
  border-radius: var(--radius-lg);
  padding: 24px;
  box-shadow: var(--shadow-soft);
}
.calc--compact {
  padding: 16px;
}
.calc__title {
  font-size: 22px;
  margin-bottom: 8px;
}
.calc__disclaimer {
  font-size: 13px;
  color: var(--color-muted);
  margin-bottom: 16px;
}
.calc__modes {
  display: flex;
  gap: 8px;
  margin-bottom: 20px;
}
.calc__modes button {
  flex: 1;
  min-height: 44px;
  border: 1px solid var(--color-border);
  background: var(--color-bg);
  border-radius: var(--radius-md);
  cursor: pointer;
  font-weight: 500;
}
.calc__modes button.active {
  border-color: var(--color-primary);
  background: rgba(111, 179, 255, 0.12);
  color: var(--color-primary);
}
.calc__grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 24px;
}
@media (max-width: 768px) {
  .calc__grid {
    grid-template-columns: 1fr;
  }
}
.calc__fields {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.check {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  cursor: pointer;
}
.check input {
  width: 20px;
  height: 20px;
}
.calc__result {
  background: var(--color-surface);
  border-radius: var(--radius-md);
  padding: 20px;
}
.calc__area {
  font-size: 14px;
  color: var(--color-muted);
  margin-bottom: 8px;
}
.calc__total {
  font-size: 32px;
  font-weight: 700;
  color: var(--color-primary);
  margin-bottom: 16px;
}
.calc__breakdown {
  list-style: none;
  font-size: 14px;
}
.calc__breakdown li {
  display: flex;
  justify-content: space-between;
  padding: 6px 0;
  border-bottom: 1px solid var(--color-border);
}
.calc__breakdown-total {
  font-weight: 700;
  border-bottom: none;
  padding-top: 12px;
}
.calc__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 16px;
}
.calc__saved {
  margin-top: 12px;
  font-size: 12px;
  word-break: break-all;
}
.calc__lead {
  margin-top: 32px;
  padding-top: 24px;
  border-top: 1px solid var(--color-border);
}
.calc__lead h3 {
  font-size: 18px;
  margin-bottom: 16px;
}
.calc__lead-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 12px;
  margin-bottom: 12px;
}
@media (max-width: 600px) {
  .calc__lead-grid {
    grid-template-columns: 1fr;
  }
}
.ok {
  color: var(--color-success);
  margin-top: 8px;
}
.err {
  color: var(--color-error);
  font-size: 13px;
}
</style>
