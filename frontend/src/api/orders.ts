import type { ApiResponse, OrderPayload } from '@/types'
import { USE_STUBS, apiDataOptionalAuth, delay } from './client'

export async function createOrder(payload: OrderPayload): Promise<ApiResponse<{ orderId: string }>> {
  if (USE_STUBS) {
    await delay(800)
    console.info('[API STUB] POST /orders', payload)
    return {
      success: true,
      data: { orderId: `ORD-${Date.now()}` },
      message: 'Заказ оформлен. Подтверждение отправлено на email.',
    }
  }
  try {
    const data = await apiDataOptionalAuth<{ orderId: string; id?: string; message?: string }>('/orders', {
      method: 'POST',
      body: JSON.stringify(payload),
    })
    return {
      success: true,
      data: { orderId: data.orderId },
      message: data.message,
    }
  } catch (e) {
    return { success: false, error: e instanceof Error ? e.message : 'Ошибка' }
  }
}
