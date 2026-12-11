import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiFetch } from '../../api/client'
import { keys } from '../../api/queries'
import type { Order, OrderList, Status, TransitionInput } from '../../api/types'

export interface OrderListParams {
  q?: string
  statuses?: Status[]
  zone?: string
  riderId?: string
  from?: string // YYYY-MM-DD
  to?: string
  limit: number
  offset: number
}

export interface AssignResult {
  orderId: string
  riderId: string
  strategy: string
  status: Status
}

function toQuery(p: OrderListParams): string {
  const sp = new URLSearchParams()
  if (p.q) sp.set('q', p.q)
  if (p.statuses && p.statuses.length) sp.set('status', p.statuses.join(','))
  if (p.zone) sp.set('zone', p.zone)
  if (p.riderId) sp.set('riderId', p.riderId)
  if (p.from) sp.set('from', p.from)
  if (p.to) sp.set('to', p.to)
  sp.set('limit', String(p.limit))
  sp.set('offset', String(p.offset))
  return sp.toString()
}

export const listOrders = (p: OrderListParams, signal?: AbortSignal) =>
  apiFetch<OrderList>(`/orders?${toQuery(p)}`, { signal })

export const listStrategies = (signal?: AbortSignal) =>
  apiFetch<{ items: string[] }>('/strategies', { signal }).then((r) => r.items)

export const assignOrder = (orderId: string, riderId: string) =>
  apiFetch<AssignResult>(`/orders/${encodeURIComponent(orderId)}/assign`, {
    method: 'POST',
    body: { riderId },
  })

export const autoAssignOrder = (orderId: string, strategy: string) =>
  apiFetch<AssignResult>(`/orders/${encodeURIComponent(orderId)}/auto-assign`, {
    method: 'POST',
    body: { strategy },
  })

export const transitionOrder = (orderId: string, input: TransitionInput) =>
  apiFetch<Order>(`/orders/${encodeURIComponent(orderId)}/transition`, { method: 'POST', body: input })

export function useOrdersList(params: OrderListParams) {
  return useQuery({
    queryKey: ['orders', params],
    queryFn: ({ signal }) => listOrders(params, signal),
    placeholderData: keepPreviousData,
  })
}

export const useStrategies = () =>
  useQuery({
    queryKey: ['strategies'],
    queryFn: ({ signal }) => listStrategies(signal),
    staleTime: 10 * 60_000,
  })

/** Invalidate everything an order change can touch. */
function useRefreshOrders() {
  const qc = useQueryClient()
  return (orderId: string) => {
    void qc.invalidateQueries({ queryKey: ['orders'] })
    void qc.invalidateQueries({ queryKey: keys.order(orderId) })
    void qc.invalidateQueries({ queryKey: keys.riders })
    void qc.invalidateQueries({ queryKey: ['kpis'] })
    void qc.invalidateQueries({ queryKey: ['alerts'] })
  }
}

export function useAssign() {
  const refresh = useRefreshOrders()
  return useMutation({
    mutationFn: (v: { orderId: string; riderId: string }) => assignOrder(v.orderId, v.riderId),
    onSettled: (_d, _e, v) => refresh(v.orderId),
  })
}

export function useAutoAssign() {
  const refresh = useRefreshOrders()
  return useMutation({
    mutationFn: (v: { orderId: string; strategy: string }) => autoAssignOrder(v.orderId, v.strategy),
    onSettled: (_d, _e, v) => refresh(v.orderId),
  })
}

export function useDispatcherTransition() {
  const refresh = useRefreshOrders()
  return useMutation({
    mutationFn: ({ orderId, ...input }: TransitionInput & { orderId: string }) =>
      transitionOrder(orderId, input),
    onSettled: (_d, _e, v) => refresh(v.orderId),
  })
}
