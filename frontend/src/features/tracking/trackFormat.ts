import type { Status, TimelineEntry } from '../../api/types'
import { formatDateTime, formatTime } from '../../ui/format'

/** Tracking IDs look like PK-26-00123. Accepts pasted lowercase and stray spaces. */
export const TRACKING_PATTERN = /^PK-\d{2}-\d{5}$/

export function normaliseTrackingId(raw: string): string {
  return raw.trim().replace(/\s+/g, '').toUpperCase()
}

export const HAPPY_PATH: { status: Status; label: string }[] = [
  { status: 'booked', label: 'Booked' },
  { status: 'picked_up', label: 'Picked up' },
  { status: 'in_transit', label: 'In transit' },
  { status: 'out_for_delivery', label: 'Out for delivery' },
  { status: 'delivered', label: 'Delivered' },
]

const STEP_OF: Partial<Record<Status, number>> = {
  booked: 0,
  at_hub: 0,
  assigned: 0,
  picked_up: 1,
  in_transit: 2,
  out_for_delivery: 3,
  delivered: 4,
}

/** Furthest happy-path step reached, using the current status and the timeline (for failed / rescheduled). */
export function stepReached(status: Status, timeline: TimelineEntry[]): number {
  let best = STEP_OF[status] ?? 0
  for (const e of timeline) {
    const s = STEP_OF[e.to as Status]
    if (s !== undefined && s > best) best = s
  }
  return best
}

export const HERO_TITLE: Record<Status, string> = {
  booked: 'Booked',
  at_hub: 'At the hub',
  assigned: 'Rider assigned',
  picked_up: 'Picked up',
  in_transit: 'In transit',
  out_for_delivery: 'Out for delivery',
  delivered: 'Delivered',
  failed: 'Delivery attempt failed',
  rescheduled: 'Delivery rescheduled',
  returned_to_sender: 'Returned to sender',
  cancelled: 'Cancelled',
}

export const HERO_NOTE: Partial<Record<Status, string>> = {
  booked: 'Your parcel is booked and waiting for pickup.',
  at_hub: 'Your parcel is at a Raasta hub and will move on shortly.',
  assigned: 'A rider has been assigned and is on the way to collect it.',
  picked_up: 'The rider has collected your parcel.',
  in_transit: 'Your parcel is on its way.',
  failed: 'We could not complete the delivery this time. We will arrange another attempt or contact the sender.',
  rescheduled: 'Delivery has been moved to a new time. This page will update when the parcel is back on the road.',
  returned_to_sender: 'This parcel could not be delivered and is being returned to the sender.',
  cancelled: 'This booking was cancelled, so no delivery will take place.',
}

const TERMINAL: Status[] = ['delivered', 'returned_to_sender', 'cancelled']
export const isTerminal = (s: Status) => TERMINAL.includes(s)

export interface TimelineRow {
  key: string
  text: string
  at: string
}

const STATUS_TEXT: Record<string, string> = {
  booked: 'Parcel booked',
  at_hub: 'Arrived at the hub',
  assigned: 'A rider has been assigned',
  picked_up: 'Picked up from the sender',
  in_transit: 'On its way',
  out_for_delivery: 'Out for delivery',
  delivered: 'Delivered',
  failed: 'Delivery attempt failed',
  rescheduled: 'Delivery rescheduled',
  returned_to_sender: 'Returned to sender',
  cancelled: 'Booking cancelled',
}

/** Human rows, newest first. Location and ETA events are noise and are dropped. */
export function timelineRows(timeline: TimelineEntry[]): TimelineRow[] {
  const hasAssigned = timeline.some((e) => e.type === 'order.assigned')
  const rows: TimelineRow[] = []
  timeline.forEach((e, i) => {
    let text: string | null = null
    if (e.type === 'order.created') text = STATUS_TEXT.booked
    else if (e.type === 'order.assigned') text = STATUS_TEXT.assigned
    else if (e.type === 'order.status_changed' && e.to) {
      if (e.to === 'assigned' && hasAssigned) text = null
      else if (e.to === 'booked' && timeline.some((x) => x.type === 'order.created')) text = null
      else text = STATUS_TEXT[e.to] ?? null
    }
    if (text) rows.push({ key: `${i}-${e.type}-${e.at}`, text, at: e.at })
  })
  return rows.sort((a, b) => Date.parse(b.at) - Date.parse(a.at))
}

export function deliveredAt(timeline: TimelineEntry[]): string | null {
  for (let i = timeline.length - 1; i >= 0; i--) {
    const e = timeline[i]
    if (e.type === 'order.status_changed' && e.to === 'delivered') return e.at
  }
  return null
}

export const fmtTime = (iso: string) => formatTime(iso)

export const fmtDateTime = (iso: string) => formatDateTime(iso)

export function inMinutes(iso: string, now: number): string | null {
  const mins = Math.round((Date.parse(iso) - now) / 60_000)
  if (mins < 1) return null
  if (mins < 60) return `in ${mins} min`
  const h = Math.floor(mins / 60)
  const m = mins % 60
  return m ? `in ${h} h ${m} min` : `in ${h} h`
}
