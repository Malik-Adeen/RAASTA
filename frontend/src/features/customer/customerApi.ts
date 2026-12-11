import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiFetch } from '../../api/client'
import { keys } from '../../api/queries'
import type {
  Contact,
  LoginResponse,
  Order,
  OrderList,
  ParcelSpec,
  PaymentType,
  Point,
  ServiceType,
  Status,
} from '../../api/types'

export interface LocationInput {
  address: string
  lat: number
  lng: number
}

export interface QuoteInput {
  pickup: LocationInput
  drop: LocationInput
  parcel: ParcelSpec
  serviceType: ServiceType
}

export interface BookInput extends QuoteInput {
  sender: Contact
  recipient: Contact
  paymentType: PaymentType
}

export interface Quote {
  pricePkr: number
  distanceKm: number
  serviceType: ServiceType
}

export interface BookResult {
  orderId: string
  trackingId: string
  pricePkr: number
  distanceKm?: number
  status: Status
  deliveryOtp: string
}

export interface MineParams {
  status?: string
  limit?: number
  offset?: number
}

export const registerCustomer = (input: { name: string; email: string; phone: string; password: string }) =>
  apiFetch<LoginResponse>('/auth/register', { method: 'POST', body: input, anonymous: true })

export const fetchQuote = (input: QuoteInput, signal?: AbortSignal) =>
  apiFetch<Quote>('/quotes', { method: 'POST', body: input, signal })

export const bookOrder = (input: BookInput) => apiFetch<BookResult>('/orders', { method: 'POST', body: input })

export const fetchMyOrders = (params: MineParams, signal?: AbortSignal) => {
  const q = new URLSearchParams()
  if (params.status) q.set('status', params.status)
  if (params.limit) q.set('limit', String(params.limit))
  if (params.offset) q.set('offset', String(params.offset))
  const s = q.toString()
  return apiFetch<OrderList>(`/orders/mine${s ? `?${s}` : ''}`, { signal })
}

export const useMyOrders = (params: MineParams) =>
  useQuery({ queryKey: ['orders', 'mine', params], queryFn: ({ signal }) => fetchMyOrders(params, signal) })

export function useBookOrder() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: bookOrder,
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['orders'] }),
  })
}

export function useCustomerTransition() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ orderId, action, reason }: { orderId: string; action: 'cancel' | 'reschedule'; reason?: string }) =>
      apiFetch<Order>(`/orders/${encodeURIComponent(orderId)}/transition`, {
        method: 'POST',
        body: { action, reason },
      }),
    onSuccess: (_o, v) => {
      void qc.invalidateQueries({ queryKey: ['orders'] })
      void qc.invalidateQueries({ queryKey: keys.order(v.orderId) })
    },
  })
}

export type { Point }
