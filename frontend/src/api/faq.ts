import type { ApiResponse } from '@/types'
import { faqItems as mockFaq } from '@/data/mock'
import { USE_STUBS, apiData, delay } from './client'

export interface FaqItem {
  id: string
  question: string
  answer: string
}

export interface FaqItemAdmin extends FaqItem {
  sortOrder: number
  visible: boolean
}

function normalizeFaq(raw: Record<string, unknown>): FaqItem {
  return {
    id: String(raw.id ?? ''),
    question: String(raw.question ?? raw.q ?? ''),
    answer: String(raw.answer ?? raw.a ?? ''),
  }
}

export async function fetchFaq(): Promise<ApiResponse<FaqItem[]>> {
  if (USE_STUBS) {
    await delay(200)
    return {
      success: true,
      data: mockFaq.map((item, i) => ({
        id: String(i),
        question: item.q,
        answer: item.a,
      })),
    }
  }
  try {
    const raw = await apiData<unknown>('/faq')
    const list = Array.isArray(raw) ? raw : []
    return {
      success: true,
      data: list
        .filter((x) => x && typeof x === 'object')
        .map((x) => normalizeFaq(x as Record<string, unknown>)),
    }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}
