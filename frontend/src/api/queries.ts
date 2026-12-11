import { QueryClient, useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import * as api from './client'
import { ApiError } from './client'
import type { NewRiderInput, NotificationList, TransitionInput } from './types'

export const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      // Lists are kept fresh by WebSocket-driven invalidation (realtime/useLiveEvents.ts), which
      // ignores staleTime, so a longer window only avoids refetch-on-mount churn between pages.
      staleTime: 30_000,
      refetchOnWindowFocus: false,
      retry: (count, err) => !(err instanceof ApiError && err.status >= 400 && err.status < 500) && count < 1,
    },
  },
})

export const keys = {
  myTasks: ['my-tasks'] as const,
  // Children of myTasks on purpose: the one invalidation every order event already does
  // (realtime/useLiveEvents.ts, useTransition) also refreshes the rider's profile stats and history.
  myProfile: ['my-tasks', 'profile'] as const,
  myHistory: ['my-tasks', 'history'] as const,
  riders: ['riders'] as const,
  areas: ['areas'] as const,
  // Under ['riders'] so every riders/order invalidation refreshes it too.
  liveRiders: ['riders', 'live'] as const,
  hubs: ['hubs'] as const,
  // Per-day key; the live socket invalidates only today's (realtime/useLiveEvents.ts).
  dailyReport: (date: string) => ['reports', 'daily', date] as const,
  riderPhoto: (id: string) => ['rider-photo', id] as const,
  order: (id: string) => ['order', id] as const,
  track: (trackingId: string) => ['track', trackingId] as const,
  // Top-level and separate from orders on purpose: order-event invalidation never refetches it;
  // notification.created updates it directly (realtime/useLiveEvents.ts).
  notifications: ['notifications'] as const,
}

export const useMyTasks = () =>
  useQuery({ queryKey: keys.myTasks, queryFn: ({ signal }) => api.myTasks(signal) })

/** The rider's own profile with today's stats. */
export const useMyProfile = () =>
  useQuery({ queryKey: keys.myProfile, queryFn: ({ signal }) => api.myProfile(signal), staleTime: 60_000 })

export const HISTORY_PAGE = 30

/** Finished orders of the rider, newest first, 30 per page ("Load more"). */
export const useMyHistory = () =>
  useInfiniteQuery({
    queryKey: keys.myHistory,
    queryFn: ({ pageParam, signal }) => api.myHistory(pageParam, HISTORY_PAGE, signal),
    initialPageParam: 0,
    getNextPageParam: (last) => (last.offset + last.items.length < last.total ? last.offset + last.items.length : undefined),
  })

export const useRiders = () =>
  useQuery({ queryKey: keys.riders, queryFn: ({ signal }) => api.listRiders(signal) })

export const useAreas = () =>
  useQuery({ queryKey: keys.areas, queryFn: ({ signal }) => api.listAreas(signal) })

/** Active riders with position, state and tasks. Re-polled so 'offline' appears without events. */
export const useLiveRiders = () =>
  useQuery({
    queryKey: keys.liveRiders,
    queryFn: ({ signal }) => api.listLiveRiders(signal),
    refetchInterval: 60_000,
  })

export const useHubs = () =>
  useQuery({ queryKey: keys.hubs, queryFn: ({ signal }) => api.listHubs(signal), staleTime: 5 * 60_000 })

export const useOrder = (id: string | null | undefined) =>
  useQuery({
    queryKey: keys.order(id ?? ''),
    queryFn: ({ signal }) => api.getOrder(id as string, signal),
    enabled: !!id,
  })

/** Warm the order detail on row hover/focus so the side panel opens from cache. */
export const prefetchOrder = (id: string) =>
  void queryClient.prefetchQuery({
    queryKey: keys.order(id),
    queryFn: ({ signal }) => api.getOrder(id, signal),
    staleTime: 30_000,
  })

export const useTrack = (trackingId: string | null | undefined) =>
  useQuery({
    queryKey: keys.track(trackingId ?? ''),
    queryFn: ({ signal }) => api.track(trackingId as string, signal),
    enabled: !!trackingId,
  })

export function useTransition() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ orderId, ...input }: TransitionInput & { orderId: string }) =>
      api.transition(orderId, input),
    onSuccess: (_o, v) => {
      void qc.invalidateQueries({ queryKey: keys.myTasks })
      void qc.invalidateQueries({ queryKey: keys.order(v.orderId) })
    },
  })
}

export function useCreateRider() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (input: NewRiderInput) => api.createRider(input),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: keys.riders })
      void qc.invalidateQueries({ queryKey: keys.areas })
    },
  })
}

export function useSetRiderActive() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, active }: { id: string; active: boolean }) => api.patchRider(id, { active }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: keys.riders })
      void qc.invalidateQueries({ queryKey: keys.areas }) // inactive riders do not count as coverage
    },
  })
}

/** Replace the areas a rider covers (admin). Refreshes the riders list and the coverage table. */
export function useSetRiderAreas() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ id, areas }: { id: string; areas: string[] }) => api.putRiderAreas(id, areas),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: keys.riders })
      void qc.invalidateQueries({ queryKey: keys.areas })
    },
  })
}

export const NOTIFICATIONS_PAGE = 20

/** The caller's notifications, newest first, with the unread count. Kept fresh by notification.created. */
export const useNotifications = (enabled = true) =>
  useQuery({
    queryKey: keys.notifications,
    queryFn: ({ signal }) => api.listNotifications(NOTIFICATIONS_PAGE, signal),
    enabled,
  })

/** Optimistic: the item turns read and the badge drops at once; rolled back if the request fails. */
export function useMarkNotificationRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (id: string) => api.markNotificationRead(id),
    onMutate: async (id) => {
      await qc.cancelQueries({ queryKey: keys.notifications })
      const prev = qc.getQueryData<NotificationList>(keys.notifications)
      if (prev) {
        const was = prev.items.find((n) => n.id === id)
        qc.setQueryData<NotificationList>(keys.notifications, {
          items: prev.items.map((n) => (n.id === id ? { ...n, read: true } : n)),
          unread: was && !was.read ? Math.max(0, prev.unread - 1) : prev.unread,
        })
      }
      return { prev }
    },
    onError: (_e, _id, ctx) => {
      if (ctx?.prev) qc.setQueryData(keys.notifications, ctx.prev)
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: keys.notifications }),
  })
}

export function useMarkAllNotificationsRead() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: () => api.markAllNotificationsRead(),
    onMutate: async () => {
      await qc.cancelQueries({ queryKey: keys.notifications })
      const prev = qc.getQueryData<NotificationList>(keys.notifications)
      if (prev) {
        qc.setQueryData<NotificationList>(keys.notifications, {
          items: prev.items.map((n) => ({ ...n, read: true })),
          unread: 0,
        })
      }
      return { prev }
    },
    onError: (_e, _v, ctx) => {
      if (ctx?.prev) qc.setQueryData(keys.notifications, ctx.prev)
    },
    onSettled: () => void qc.invalidateQueries({ queryKey: keys.notifications }),
  })
}

/** One Karachi day of the dispatcher report. Past days never change much, so they stay cached longer. */
export const useDailyReport = (date: string, isToday: boolean) =>
  useQuery({
    queryKey: keys.dailyReport(date),
    queryFn: ({ signal }) => api.dailyReport(date, signal),
    staleTime: isToday ? 30_000 : 5 * 60_000,
    placeholderData: (prev) => prev,
  })
