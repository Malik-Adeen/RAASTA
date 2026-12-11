import type { Status } from '../api/types'

export const STATUS_LABEL: Record<Status, string> = {
  booked: 'Booked',
  at_hub: 'At hub',
  assigned: 'Assigned',
  picked_up: 'Picked up',
  in_transit: 'In transit',
  out_for_delivery: 'Out for delivery',
  delivered: 'Delivered',
  failed: 'Failed',
  rescheduled: 'Rescheduled',
  returned_to_sender: 'Returned to sender',
  cancelled: 'Cancelled',
}

export type StatusTone = 'pending' | 'in-transit' | 'out-for-delivery' | 'delivered' | 'failed' | 'cancelled'

/** Maps the 11 statuses onto the palette in docs/07. Cancelled uses a muted grey, not the failed red. */
export const STATUS_TONE: Record<Status, StatusTone> = {
  booked: 'pending',
  at_hub: 'pending',
  assigned: 'pending',
  rescheduled: 'pending',
  picked_up: 'in-transit',
  in_transit: 'in-transit',
  out_for_delivery: 'out-for-delivery',
  delivered: 'delivered',
  failed: 'failed',
  returned_to_sender: 'failed',
  cancelled: 'cancelled',
}

export function statusLabel(s: string): string {
  return STATUS_LABEL[s as Status] ?? s.replace(/_/g, ' ')
}
