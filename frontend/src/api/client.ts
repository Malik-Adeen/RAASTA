import { getSession, setSession } from '../auth/session'
import type {
  Alert,
  AreaCoverage,
  LiveRider,
  Hub,
  LoginResponse,
  NotificationList,
  NewRiderInput,
  Order,
  OrderDetail,
  OrderList,
  Rider,
  RiderProfile,
  TrackView,
  TransitionInput,
  AuthUser,
  DailyReport,
} from './types'

const BASE = (import.meta.env.VITE_API_BASE as string | undefined) ?? ''
export const API_PREFIX = `${BASE}/api/v1`

/** Absolute form of a URL the API returned as a path (`/api/...`), for when the API is on another origin. */
export const apiUrl = (path: string): string => (path.startsWith('/api/') ? `${BASE}${path}` : path)

export class ApiError extends Error {
  status: number
  constructor(status: number, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

interface FetchOptions {
  method?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'
  body?: unknown
  signal?: AbortSignal
  /** Do not clear the session on 401 (used by login). */
  anonymous?: boolean
}

export async function apiFetch<T>(path: string, opts: FetchOptions = {}): Promise<T> {
  const headers: Record<string, string> = { Accept: 'application/json' }
  const session = getSession()
  if (session && !opts.anonymous) headers.Authorization = `Bearer ${session.token}`
  if (opts.body !== undefined) headers['Content-Type'] = 'application/json'

  let res: Response
  try {
    res = await fetch(`${API_PREFIX}${path}`, {
      method: opts.method ?? 'GET',
      headers,
      body: opts.body !== undefined ? JSON.stringify(opts.body) : undefined,
      signal: opts.signal,
    })
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') throw e
    throw new ApiError(0, 'Cannot reach the server. Check your connection.')
  }

  if (res.status === 204) return undefined as T

  let data: unknown = null
  const text = await res.text()
  if (text) {
    try {
      data = JSON.parse(text)
    } catch {
      data = null
    }
  }

  if (!res.ok) {
    if (res.status === 401 && !opts.anonymous) setSession(null)
    const msg =
      data && typeof data === 'object' && 'error' in data && typeof data.error === 'string'
        ? data.error
        : `Request failed (${res.status})`
    throw new ApiError(res.status, msg)
  }
  return data as T
}

// ---- endpoints ----

export const login = (email: string, password: string) =>
  apiFetch<LoginResponse>('/auth/login', { method: 'POST', body: { email, password }, anonymous: true })

export const me = (signal?: AbortSignal) => apiFetch<AuthUser>('/auth/me', { signal })

export const listRiders = (signal?: AbortSignal) =>
  apiFetch<{ items: Rider[] }>('/riders', { signal }).then((r) => r.items)

export const createRider = (input: NewRiderInput) =>
  apiFetch<Rider>('/riders', { method: 'POST', body: input })

export const patchRider = (id: string, patch: { active: boolean }) =>
  apiFetch<Rider>(`/riders/${encodeURIComponent(id)}`, { method: 'PATCH', body: patch })

export const putRiderAreas = (id: string, areas: string[]) =>
  apiFetch<Rider>(`/riders/${encodeURIComponent(id)}/areas`, { method: 'PUT', body: { areas } })

export const listAreas = (signal?: AbortSignal) =>
  apiFetch<{ items: AreaCoverage[] }>('/areas', { signal }).then((r) => r.items)

export const listLiveRiders = (signal?: AbortSignal) =>
  apiFetch<{ items: LiveRider[] }>('/riders/live', { signal }).then((r) => r.items)

export const listHubs = (signal?: AbortSignal) =>
  apiFetch<{ items: Hub[] }>('/hubs', { signal }).then((r) => r.items)

export const myTasks = (signal?: AbortSignal) =>
  apiFetch<OrderList>('/riders/me/tasks', { signal }).then((r) => r.items)

export const myProfile = (signal?: AbortSignal) => apiFetch<RiderProfile>('/riders/me', { signal })

export const myHistory = (offset: number, limit: number, signal?: AbortSignal) =>
  apiFetch<OrderList>(`/riders/me/history?limit=${limit}&offset=${offset}`, { signal })

export const transition = (orderId: string, input: TransitionInput) =>
  apiFetch<Order>(`/orders/${encodeURIComponent(orderId)}/transition`, { method: 'POST', body: input })

export const postLocation = (loc: { lat: number; lng: number; orderId?: string }) =>
  apiFetch<void>('/riders/me/location', { method: 'POST', body: loc })

export const getOrder = (id: string, signal?: AbortSignal) =>
  apiFetch<OrderDetail>(`/orders/${encodeURIComponent(id)}`, { signal })

export const track = (trackingId: string, signal?: AbortSignal) =>
  apiFetch<TrackView>(`/track/${encodeURIComponent(trackingId)}`, { signal })

export const listAlerts = (signal?: AbortSignal) =>
  apiFetch<{ items: Alert[] }>('/alerts', { signal }).then((r) => r.items)

export const listNotifications = (limit: number, signal?: AbortSignal) =>
  apiFetch<NotificationList>(`/notifications?limit=${limit}`, { signal })

export const markNotificationRead = (id: string) =>
  apiFetch<void>(`/notifications/${encodeURIComponent(id)}/read`, { method: 'POST' })

export const markAllNotificationsRead = () => apiFetch<void>('/notifications/read-all', { method: 'POST' })

export const dailyReport = (date: string, signal?: AbortSignal) =>
  apiFetch<DailyReport>(`/reports/daily?date=${encodeURIComponent(date)}`, { signal })
