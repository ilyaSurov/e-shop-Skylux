import {
  BASE_PRICE_PER_M2,
  TYPE_COEFFICIENTS,
  SPOTLIGHT_PRICE,
  CHANDELIER_PRICE,
  PIPE_BYPASS_PRICE,
  EXTRA_CORNER_PRICE,
  FREE_CORNERS,
  COMPLEXITY_COEFFICIENTS,
  ROUND_TO,
  MIN_AREA,
} from '@/config/calculator.config'
import type { CalcInput, CalcResult } from '@/types'

function roundTotal(value: number): number {
  return Math.round(value / ROUND_TO) * ROUND_TO
}

export function resolveArea(input: CalcInput): number {
  if (input.areaMode === 'dimensions' && input.length > 0 && input.width > 0) {
    return input.length * input.width
  }
  return input.area
}

export function calculatePrice(input: CalcInput): CalcResult {
  const area = Math.max(resolveArea(input), MIN_AREA)
  const typeCoef = TYPE_COEFFICIENTS[input.ceilingType] ?? 1
  const complexityCoef = COMPLEXITY_COEFFICIENTS[input.complexity] ?? 1

  const baseArea = area * BASE_PRICE_PER_M2 * typeCoef
  const typeSurcharge = area * BASE_PRICE_PER_M2 * (typeCoef - 1)
  const complexityFee = baseArea * (complexityCoef - 1)
  const baseWithComplexity = baseArea * complexityCoef

  const spotlightsCost = input.spotlights * SPOTLIGHT_PRICE
  const chandelierCost = input.hasChandelier ? CHANDELIER_PRICE : 0
  const pipesCost = input.pipeBypasses * PIPE_BYPASS_PRICE
  const extraCorners = Math.max(0, input.corners - FREE_CORNERS) * EXTRA_CORNER_PRICE

  const optionsPrice = spotlightsCost + chandelierCost + pipesCost + extraCorners
  const subtotal = baseWithComplexity + optionsPrice

  let discount = 0
  if (input.promoCode?.toUpperCase() === 'NEBESA10') {
    discount = Math.round(subtotal * 0.1)
  }

  const total = roundTotal(subtotal - discount)

  const breakdown = [
    { label: `Базовая стоимость (${area.toFixed(1)} м²)`, amount: Math.round(baseArea) },
  ]

  if (typeSurcharge > 0) {
    breakdown.push({ label: 'Надбавка за тип полотна', amount: Math.round(typeSurcharge) })
  }
  if (complexityFee > 0) {
    breakdown.push({ label: 'Надбавка за сложность монтажа', amount: Math.round(complexityFee) })
  }
  if (spotlightsCost > 0) {
    breakdown.push({
      label: `Светильники (${input.spotlights} шт.)`,
      amount: spotlightsCost,
    })
  }
  if (chandelierCost > 0) {
    breakdown.push({ label: 'Установка люстры', amount: chandelierCost })
  }
  if (pipesCost > 0) {
    breakdown.push({ label: 'Обход труб', amount: pipesCost })
  }
  if (extraCorners > 0) {
    breakdown.push({ label: 'Дополнительные углы', amount: extraCorners })
  }
  if (discount > 0) {
    breakdown.push({ label: 'Скидка по промокоду', amount: -discount })
  }

  breakdown.push({ label: 'Итого (ориентировочно)', amount: total })

  return {
    breakdown,
    subtotal: Math.round(subtotal),
    discount,
    total,
    area,
  }
}
