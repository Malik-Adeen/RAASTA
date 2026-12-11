import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { apiFetch } from '../../api/client'
import * as api from '../../api/client'
import type { Kpis, OrderList, Point } from '../../api/types'

export const useKpis = () =>
  useQuery({ queryKey: ['kpis'], queryFn: ({ signal }) => apiFetch<Kpis>('/dashboard/kpis', { signal }) })

export const useAlerts = () =>
  useQuery({ queryKey: ['alerts'], queryFn: ({ signal }) => api.listAlerts(signal) })

export function useResolveAlert() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => apiFetch<void>(`/alerts/${encodeURIComponent(id)}/resolve`, { method: 'POST' }),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['alerts'] }),
  })
}

const ACTIVE = 'out_for_delivery,in_transit,picked_up'
const PRIORITY = ['out_for_delivery', 'in_transit', 'picked_up']

/** Most urgent active order id: out_for_delivery, else in_transit, else picked_up, else latest. */
export function useUrgentOrderId(enabled: boolean) {
  return useQuery({
    queryKey: ['orders', 'dashboard-urgent'],
    enabled,
    queryFn: async ({ signal }) => {
      const active = await apiFetch<OrderList>(`/orders?status=${ACTIVE}&limit=20`, { signal })
      for (const s of PRIORITY) {
        const hit = active.items.find((o) => o.status === s)
        if (hit) return hit.id
      }
      const latest = await apiFetch<OrderList>('/orders?limit=1', { signal })
      return latest.items[0]?.id ?? null
    },
  })
}

/** Oldest order still waiting for a rider (booked / at hub). */
export async function fetchOldestUnassigned(): Promise<string | null> {
  const res = await apiFetch<OrderList>('/orders?status=booked,at_hub&limit=50')
  const waiting = res.items.filter((o) => !o.riderId)
  waiting.sort((a, b) => a.createdAt.localeCompare(b.createdAt))
  return waiting[0]?.id ?? null
}

const R = 6371
const rad = (d: number) => (d * Math.PI) / 180
export function haversineKm(a: Point, b: Point): number {
  const dLat = rad(b.lat - a.lat)
  const dLng = rad(b.lng - a.lng)
  const h = Math.sin(dLat / 2) ** 2 + Math.cos(rad(a.lat)) * Math.cos(rad(b.lat)) * Math.sin(dLng / 2) ** 2
  return 2 * R * Math.asin(Math.sqrt(h))
}

export function routeKm(route: Point[]): number {
  let sum = 0
  for (let i = 1; i < route.length; i++) sum += haversineKm(route[i - 1], route[i])
  return sum
}
