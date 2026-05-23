import type { Review } from '@/types'
import { USE_STUBS, apiData, apiDataAuth, delay } from './client'
import { reviews as mockReviews } from '@/data/mock'

export interface SubmitReviewPayload {
  text: string
  rating: number
  city?: string
  targetType?: string
  targetSlug?: string
}

export async function fetchApprovedReviews(limit = 30): Promise<Review[]> {
  if (USE_STUBS) {
    await delay(300)
    return mockReviews
  }
  return apiData<Review[]>(`/reviews?limit=${limit}`)
}

export async function submitReview(payload: SubmitReviewPayload): Promise<{ id: string; status: string }> {
  if (USE_STUBS) {
    await delay(500)
    console.info('[API STUB] POST /reviews', payload)
    return { id: `review-${Date.now()}`, status: 'pending' }
  }
  return apiDataAuth<{ id: string; status: string }>('/reviews', {
    method: 'POST',
    body: JSON.stringify(payload),
  })
}
