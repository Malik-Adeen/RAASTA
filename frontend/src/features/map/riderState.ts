import type { LiveRider, LiveStatus, Point } from '../../api/types'
import type { RiderFix } from './types'

export const OFFLINE_MS = 10 * 60_000

/** Where to draw the rider: the freshest websocket fix, else the last known position. */
export function riderPoint(r: LiveRider, fix?: RiderFix): Point | null {
  if (fix) return fix.point
  if (r.lastLat == null || r.lastLng == null) return null
  return { lat: r.lastLat, lng: r.lastLng }
}

/** ISO time of the last ping, taking a newer websocket fix into account. */
export function lastSeen(r: LiveRider, fix?: RiderFix): string | undefined {
  if (!fix) return r.lastSeenAt
  const t = r.lastSeenAt ? Date.parse(r.lastSeenAt) : 0
  return fix.at >= t ? new Date(fix.at).toISOString() : r.lastSeenAt
}

/** Same rule as the server (rider.Live), re-evaluated on the client so pins age and wake without a refetch. */
export function liveStatus(r: LiveRider, fix: RiderFix | undefined, now: number): LiveStatus {
  const seen = lastSeen(r, fix)
  if (!seen || now - Date.parse(seen) > OFFLINE_MS) return 'offline'
  return r.currentTask || r.assignedTasks.length > 0 ? 'busy' : 'free'
}

export const STATUS_LABEL: Record<LiveStatus, string> = { free: 'Free', busy: 'On delivery', offline: 'Offline' }
