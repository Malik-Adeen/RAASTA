import type { Action, Location, Order, Status } from '../../api/types'
import { areaInText } from '../customer/areas'

/** Statuses a rider is still working on (GET /riders/me/tasks). */
export const ACTIVE: Status[] = ['assigned', 'picked_up', 'in_transit', 'out_for_delivery']
/** "Now" group on the task list. */
export const NOW: Status[] = ['out_for_delivery', 'in_transit', 'picked_up']
const SORT: Status[] = ['out_for_delivery', 'in_transit', 'picked_up', 'assigned']

export const isActive = (s: Status) => ACTIVE.includes(s)

export function sortTasks(items: Order[]): Order[] {
  const rank = (s: Status) => {
    const i = SORT.indexOf(s)
    return i === -1 ? SORT.length : i
  }
  return [...items].sort((a, b) => rank(a.status) - rank(b.status) || a.createdAt.localeCompare(b.createdAt))
}

/** The action that moves the order to its next step. `deliver` is handled separately (needs the code). */
export const NEXT: Partial<Record<Status, { action: Action; label: string }>> = {
  assigned: { action: 'pickup', label: 'Mark as picked up' },
  picked_up: { action: 'depart', label: 'Depart' },
  in_transit: { action: 'out_for_delivery', label: 'Out for delivery' },
}

export const DONE: Partial<Record<Action, string>> = {
  pickup: 'marked as picked up',
  depart: 'marked as departed',
  out_for_delivery: 'marked as out for delivery',
  deliver: 'delivered',
  fail: 'reported as failed',
}

/** One line telling the rider what to do next with this parcel. */
export function nextHint(o: Order): string {
  const hasPickupPhoto = (o.photos ?? []).some((p) => p.stage === 'pickup')
  switch (o.status) {
    case 'assigned':
      return hasPickupPhoto ? 'Mark as picked up' : 'Take pickup photo'
    case 'picked_up':
      return 'Depart'
    case 'in_transit':
      return 'Go out for delivery'
    case 'out_for_delivery':
      return 'Deliver'
    default:
      return ''
  }
}

export const STEPS = [
  { status: 'assigned', label: 'Assigned' },
  { status: 'picked_up', label: 'Picked up' },
  { status: 'in_transit', label: 'In transit' },
  { status: 'out_for_delivery', label: 'Out for delivery' },
  { status: 'delivered', label: 'Delivered' },
] as const

/** Index of the current step; a failed / rescheduled / returned order sits at "Out for delivery". */
export function stepIndex(s: Status): number {
  const i = STEPS.findIndex((x) => x.status === s)
  if (i >= 0) return i
  return s === 'failed' || s === 'rescheduled' || s === 'returned_to_sender' ? 3 : 0
}

/** Google Maps directions: pickup address while assigned, the drop-off after that. Coordinates win over text. */
export function navigateUrl(o: Order): string {
  const dest: Location = o.status === 'assigned' ? o.pickup : o.drop
  const q = dest.lat || dest.lng ? `${dest.lat},${dest.lng}` : encodeURIComponent(dest.address)
  return `https://www.google.com/maps/dir/?api=1&destination=${q}`
}

/** Short area label for a stop, e.g. "F-7"; falls back to the address. */
export function stopArea(l: Location, zone?: string): string {
  return areaInText(l.address) || zone || l.address
}

export const SERVICE_LABEL = { standard: 'Standard', same_day: 'Same day', fragile: 'Fragile' } as const

/** "Today" / "Yesterday" / "28 Nov" for a history group. */
export function dayLabel(iso: string, now = new Date()): string {
  const d = new Date(iso)
  const start = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime()
  const diff = Math.round((start(now) - start(d)) / 86_400_000)
  if (diff === 0) return 'Today'
  if (diff === 1) return 'Yesterday'
  return d.toLocaleDateString('en-GB', { day: 'numeric', month: 'short' })
}
