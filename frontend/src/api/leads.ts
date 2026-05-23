import type { ApiResponse, LeadPayload } from '@/types'
import { USE_STUBS, apiDataOptionalAuth, delay } from './client'

export async function createLead(payload: LeadPayload): Promise<ApiResponse<{ id: string }>> {
  if (USE_STUBS) {
    await delay(600)
    console.info('[API STUB] POST /leads', payload)
    return {
      success: true,
      data: { id: `lead-${Date.now()}` },
      message: 'Заявка принята. Менеджер свяжется с вами в ближайшее время.',
    }
  }
  try {
    const data = await apiDataOptionalAuth<{ id: string; message?: string }>('/leads', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return {
      success: true,
      data: { id: data.id },
      message: data.message ?? 'Заявка принята.',
    }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка сети' }
  }
}

export async function requestCallback(phone: string, urgent?: boolean): Promise<ApiResponse<{ id: string }>> {
  return createLead({
    type: 'callback',
    phone,
    urgent,
    consent: true,
  })
}
