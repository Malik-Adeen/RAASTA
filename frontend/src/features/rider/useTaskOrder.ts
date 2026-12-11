import { useQuery } from '@tanstack/react-query'
import * as api from '../../api/client'
import { keys, queryClient } from '../../api/queries'
import type { Order, OrderDetail, OrderList } from '../../api/types'
import type { InfiniteData } from '@tanstack/react-query'

/** Find an order the list queries already hold, so the task page can paint at once. */
function fromCaches(id: string): Order | undefined {
  const tasks = queryClient.getQueryData<OrderList['items']>(keys.myTasks)
  const t = tasks?.find((o) => o.id === id)
  if (t) return t
  const hist = queryClient.getQueryData<InfiniteData<OrderList>>(keys.myHistory)
  for (const page of hist?.pages ?? []) {
    const h = page.items.find((o) => o.id === id)
    if (h) return h
  }
  return undefined
}

/**
 * One order for the task page. Seeded from the task / history list (placeholder, no waterfall) while the
 * detail (timeline, fresh photos) loads. A rider only receives their own orders; anything else is a 404.
 */
export function useTaskOrder(id: string) {
  return useQuery<OrderDetail>({
    queryKey: keys.order(id),
    queryFn: ({ signal }) => api.getOrder(id, signal),
    placeholderData: () => {
      const o = fromCaches(id)
      return o ? { ...o, timeline: [], route: [] } : undefined
    },
  })
}

/** Warm the single-order query on pointerdown / hover of a card. */
export const prefetchTaskOrder = (id: string) =>
  void queryClient.prefetchQuery({
    queryKey: keys.order(id),
    queryFn: ({ signal }) => api.getOrder(id, signal),
    staleTime: 15_000,
  })
