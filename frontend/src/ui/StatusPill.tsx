import { useState } from 'react'
import type { Status } from '../api/types'
import { Badge } from '@/components/ui/badge'
import { STATUS_TONE, statusLabel } from './statusLabels'

const VARIANT = {
  pending: 'warning',
  'in-transit': 'info',
  'out-for-delivery': 'busy',
  delivered: 'success',
  failed: 'danger',
  cancelled: 'neutral',
} as const

/** Order status as a shadcn Badge in the approved status palette. The dot is decorative; the label carries the meaning. */
export default function StatusPill({ status }: { status: Status }) {
  // pop once when the status changes (not on first render, so a long list does not all pop at once)
  const [seen, setSeen] = useState(status)
  const [changes, setChanges] = useState(0)
  if (seen !== status) {
    setSeen(status)
    setChanges((n) => n + 1)
  }
  return (
    <Badge key={changes} variant={VARIANT[STATUS_TONE[status] ?? 'pending']} className={changes > 0 ? 'h-[26px] animate-pop' : 'h-[26px]'}>
      <span className="size-1.5 rounded-full bg-current" aria-hidden="true" />
      {statusLabel(status)}
    </Badge>
  )
}
