import type { ApiResponse, CalcInput, CalcResult } from '@/types'
import { calculatePrice } from '@/utils/pricing'
import { USE_STUBS, apiData, delay } from './client'

export async function postCalculate(input: CalcInput): Promise<ApiResponse<CalcResult>> {
  if (USE_STUBS) {
    await delay(300)
    console.info('[API STUB] POST /calculator/calculate', input)
    return { success: true, data: calculatePrice(input) }
  }
  try {
    const data = await apiData<CalcResult>('/calculator/calculate', {
      method: 'POST',
      body: JSON.stringify(input),
    })
    return { success: true, data }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}

export async function saveCalculation(
  input: CalcInput,
  result: CalcResult,
): Promise<ApiResponse<{ id: string; url: string }>> {
  if (USE_STUBS) {
    await delay(500)
    const id = `calc-${Date.now().toString(36)}`
    const url = `${window.location.origin}/calculator?saved=${id}`
    console.info('[API STUB] POST /calculator/save', { input, result, id })
    return { success: true, data: { id, url } }
  }
  try {
    const data = await apiData<{ id: string; url: string }>('/calculator/save', {
      method: 'POST',
      body: JSON.stringify({ input, result }),
    })
    return { success: true, data }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}

export async function fetchCalculatorConfig(): Promise<ApiResponse<Record<string, unknown>>> {
  if (USE_STUBS) {
    await delay(200)
    console.info('[API STUB] GET /calculator/config')
    return { success: true, data: { stub: true } }
  }
  try {
    const data = await apiData<Record<string, unknown>>('/calculator/config')
    return { success: true, data }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}
