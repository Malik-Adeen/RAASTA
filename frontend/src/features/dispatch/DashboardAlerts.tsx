import { useState, type CSSProperties, type ReactNode } from 'react'
import { toast } from 'sonner'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '../../api/client'
import { useOrder } from '../../api/queries'
import type { Alert, AlertKind } from '../../api/types'
import { Button, EmptyState, LinkButton, Tip } from '../../ui'
import { useAlerts, useResolveAlert } from './dashboardApi'
import { useAutoAssign, useDispatcherTransition } from './ordersApi'
import styles from './Dashboard.module.css'

const icon = (children: ReactNode) => (
  <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.9" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    {children}
  </svg>
)

const KIND: Record<AlertKind, { label: string; tone: string; icon: ReactNode }> = {
  failed: { label: 'Delivery failed', tone: 'failed', icon: icon(<><circle cx="12" cy="12" r="9" /><path d="m9 9 6 6M15 9l-6 6" /></>) },
  unassigned: { label: 'No rider', tone: 'pending', icon: icon(<><circle cx="12" cy="8" r="3.5" /><path d="M5 20c0-3.5 3-6 7-6s7 2.5 7 6" /></>) },
  delayed: { label: 'Delayed', tone: 'transit', icon: icon(<><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></>) },
  returned: { label: 'Returned', tone: 'cancelled', icon: icon(<><path d="M9 14 4 9l5-5" /><path d="M4 9h10a6 6 0 0 1 0 12h-3" /></>) },
}

interface RowProps {
  index: number
  alert: Alert
  selected: boolean
  dismissing: boolean
  onSelect: (orderId: string) => void
  onDismiss: (id: string) => void
}

function AlertRow({ index, alert, selected, dismissing, onSelect, onDismiss }: RowProps) {
  const order = useOrder(alert.orderId)
  const assign = useAutoAssign()
  const transition = useDispatcherTransition()
  const [error, setError] = useState<string | null>(null)
  const k = KIND[alert.kind] ?? KIND.delayed
  const working = assign.isPending || transition.isPending

  // The primary action fixes the cause; the alert then closes itself on the server.
  const fix = (e: unknown) => {
    const msg =
      e instanceof ApiError && e.status === 409 && alert.kind === 'unassigned'
        ? 'No rider is free right now.'
        : e instanceof Error
          ? e.message
          : 'Something went wrong.'
    setError(msg)
    toast.error(msg)
  }
  const primary: { label: string; run: () => void } | null =
    alert.kind === 'unassigned'
      ? {
          label: 'Assign',
          run: () => {
            setError(null)
            assign.mutate(
              { orderId: alert.orderId, strategy: 'least_loaded' },
              { onSuccess: () => toast.success(`${order.data?.trackingId ?? 'Order'} assigned to the least-loaded rider`), onError: fix },
            )
          },
        }
      : alert.kind === 'delayed'
        ? { label: 'View', run: () => onSelect(alert.orderId) }
        : alert.kind === 'failed'
          ? {
              label: 'Reschedule',
              run: () => {
                setError(null)
                transition.mutate(
                  { orderId: alert.orderId, action: 'reschedule' },
                  { onSuccess: () => toast.success(`${order.data?.trackingId ?? 'Order'} rescheduled`), onError: fix },
                )
              },
            }
          : null

  return (
    <li className={`${styles.alert} ${selected ? styles.alertSelected : ''}`} style={{ '--i': index } as CSSProperties}>
      <span className={`${styles.alertIcon} ${styles['tone_' + k.tone]}`}>{k.icon}</span>
      <div className={styles.alertBody}>
        <p className={styles.alertMsg}>{alert.message}</p>
        <button type="button" className={styles.linkBtn} onClick={() => onSelect(alert.orderId)}>
          {order.data?.trackingId ?? 'View order'}
        </button>
        <div className={styles.alertRowActions}>
          {primary && (
            <Button size="sm" loading={working} disabled={dismissing} onClick={primary.run}>
              {primary.label}
            </Button>
          )}
          <Button size="sm" variant="ghost" loading={dismissing} disabled={working} onClick={() => onDismiss(alert.id)}>
            Dismiss
          </Button>
        </div>
        {error && (
          <p className={styles.alertErr} role="alert">
            {error}
          </p>
        )}
      </div>
    </li>
  )
}

interface Props {
  selectedId: string | null
  onSelect: (orderId: string) => void
  onAssign: () => void
  assigning: boolean
}

export default function DashboardAlerts({ selectedId, onSelect, onAssign, assigning }: Props) {
  const { data, isPending, isError, refetch } = useAlerts()
  const resolve = useResolveAlert()
  const open = (data ?? []).filter((a) => !a.resolved)

  let body: ReactNode
  if (isPending) {
    body = (
      <div className="flex flex-col gap-3" aria-busy="true" aria-label="Loading alerts">
        {[0, 1, 2].map((i) => (
          <Skeleton key={i} className="h-[76px] rounded-[var(--radius-well)]" />
        ))}
      </div>
    )
  } else if (isError) {
    body = (
      <p className={styles.muted} role="alert">
        Could not load alerts.{' '}
        <Button size="sm" variant="secondary" onClick={() => void refetch()}>
          Try again
        </Button>
      </p>
    )
  } else if (open.length === 0) {
    body = <EmptyState title="All clear" description="Nothing needs attention right now. New problems appear here as they happen." />
  } else {
    body = (
      <ul className={styles.alertList}>
        {open.map((a, i) => (
          <AlertRow
            key={a.id}
            index={i}
            alert={a}
            selected={a.orderId === selectedId}
            dismissing={resolve.isPending && resolve.variables === a.id}
            onSelect={onSelect}
            onDismiss={(id) =>
              resolve.mutate(id, {
                onSuccess: () => toast.success('Alert dismissed'),
                onError: () => toast.error('Could not dismiss that alert. Try again.'),
              })
            }
          />
        ))}
      </ul>
    )
  }

  return (
    <section className={styles.card} aria-label="Needs attention">
      <header className={styles.cardHead}>
        <h2 className={styles.cardTitle}>Needs attention</h2>
        {open.length > 0 && <span key={open.length} className={styles.count}>{open.length}</span>}
      </header>
      <ScrollArea className={styles.alertScroll}>
        <div className={styles.alertPad}>{body}</div>
      </ScrollArea>
      {/* Pinned footer: the two main actions never scroll out of reach. */}
      <div className={styles.alertFoot}>
        <div className={styles.alertActions}>
          <LinkButton to="/book">Create order</LinkButton>
          <Tip label="Assigns the oldest waiting order to the least-loaded rider">
            <Button variant="secondary" loading={assigning} onClick={onAssign}>
              Auto-assign next
            </Button>
          </Tip>
        </div>
      </div>
    </section>
  )
}
