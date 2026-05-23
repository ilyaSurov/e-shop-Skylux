import type { CeilingType, ComplexityLevel } from '@/types'

export const CEILING_TYPE_LABELS: Record<CeilingType, string> = {
  matte: 'Матовый',
  glossy: 'Глянцевый',
  satin: 'Сатиновый',
  floating: 'Парящий',
  multilevel: 'Многоуровневый',
  photoprint: 'С фотопечатью',
}

export const COMPLEXITY_LABELS: Record<ComplexityLevel, string> = {
  simple: 'Простая',
  medium: 'Средняя',
  complex: 'Сложная',
}

/** Базовая цена за м² (руб.) — менять без правки UI */
export const BASE_PRICE_PER_M2 = 450

/** Коэффициент типа полотна */
export const TYPE_COEFFICIENTS: Record<CeilingType, number> = {
  matte: 1,
  glossy: 1.15,
  satin: 1.1,
  floating: 1.35,
  multilevel: 1.5,
  photoprint: 1.4,
}

/** Фиксированная цена за точку света (руб.) */
export const SPOTLIGHT_PRICE = 350

/** Цена за люстру (руб.) */
export const CHANDELIER_PRICE = 500

/** Цена за обход трубы (руб.) */
export const PIPE_BYPASS_PRICE = 400

/** Надбавка за угол свыше 4 (руб. за угол) */
export const EXTRA_CORNER_PRICE = 150
export const FREE_CORNERS = 4

/** Коэффициент сложности монтажа */
export const COMPLEXITY_COEFFICIENTS: Record<ComplexityLevel, number> = {
  simple: 1,
  medium: 1.15,
  complex: 1.3,
}

/** Минимальная площадь (м²) */
export const MIN_AREA = 1
export const MAX_DIMENSION = 30
export const MAX_AREA = 200
export const MAX_SPOTLIGHTS = 50

/** Округление итога до рублей (10 — до десятков) */
export const ROUND_TO = 10

export const CALC_DISCLAIMER =
  'Расчёт предварительный. Точная стоимость определяется после замера специалистом на объекте.'
