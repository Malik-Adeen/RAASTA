import { useState, type CSSProperties } from 'react'
import { X } from 'lucide-react'
import { toast } from 'sonner'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '../../api/client'
import { useHubs, useOrder, useRiders } from '../../api/queries'
import type { Action, OrderDetail, Rider, Status, TimelineEntry } from '../../api/types'
import { Button, ConfirmDialog, RelativeTime, SelectBox, StatusPill, Tip, statusLabel } from '../../ui'
import { ParcelPhotos, RiderAvatar } from '../photos'
import { formatPkr } from '../../ui/format'
import { clockTime, relativeFromNow } from './format'
import { useAssign, useAutoAssign, useDispatcherTransition, useStrategies } from './ordersApi'
import styles from './OrderDetailPanel.module.css'

export interface OrderDetailPanelProps {
  orderId: string
  onClose?: () => void
}

const SERVICE_LABEL: Record<string, string> = { standard: 'Standard', same_day: 'Same day', fragile: 'Fragile' }
const STRATEGY_LABEL: Record<string, string> = { nearest: 'Nearest rider', least_loaded: 'Least loaded', zone: 'Same zone' }

/** Statuses from which the state machine (docs/04, backend/internal/order/state.go) accepts assign. */
const CAN_ASSIGN: Status[] = ['booked', 'at_hub', 'assigned', 'rescheduled']

/** Dispatcher-driven rider steps: status -> action. Deliver is omitted (needs the recipient's OTP). */
const ADVANCE: Partial<Record<Status, { action: Action; label: string }>> = {
  assigned: { action: 'pickup', label: 'Mark picked up' },
  picked_up: { action: 'depart', label: 'Mark departed' },
  in_transit: { action: 'out_for_delivery', label: 'Mark out for delivery' },
  out_for_delivery: { action: 'fail', label: 'Mark delivery failed' },
}

type Pending = 'receive' | 'cancel' | 'return' | 'fail' | null

function timelineLabel(e: TimelineEntry, riderName: (id: string) => string): { text: string; note?: string } | null {
  const p = (e.payload && typeof e.payload === 'object' ? e.payload : {}) as Record<string, unknown>
  switch (e.type) {
    case 'order.created':
      return { text: 'Order booked' }
    case 'order.assigned': {
      const rid = typeof p.riderId === 'string' ? p.riderId : ''
      const strat = typeof p.strategy === 'string' ? p.strategy : ''
      return {
        text: rid ? `Assigned to ${riderName(rid)}` : 'Rider assigned',
        note: strat ? (strat === 'manual' ? 'Chosen manually' : `Strategy: ${STRATEGY_LABEL[strat] ?? strat}`) : undefined,
      }
    }
    case 'order.status_changed': {
      const reason = typeof p.reason === 'string' && p.reason ? p.reason : undefined
      const from = e.from ? statusLabel(e.from) : ''
      const to = e.to ? statusLabel(e.to) : ''
      // "Picked up" with "from Assigned" reads better than "Assigned to Picked up",
      // which looked like the rider-assignment line ("Assigned to Rider 5").
      return { text: to || 'Status changed', note: reason ?? (from ? `from ${from}` : undefined) }
    }
    case 'order.eta_changed':
    case 'rider.location':
      return null // too noisy for the timeline
    case 'order.photo_added':
      return { text: p.stage === 'delivery' ? 'Delivery photo taken' : 'Pickup photo taken' }
    case 'alert.raised': {
      const msg = typeof p.message === 'string' && p.message ? p.message : undefined
      return { text: 'Alert raised', note: msg }
    }
    default:
      return { text: e.type.replace(/[._]/g, ' ') }
  }
}

function errMessage(e: unknown): string {
  return e instanceof Error ? e.message : 'Something went wrong.'
}

export default function OrderDetailPanel({ orderId, onClose }: OrderDetailPanelProps) {
  const q = useOrder(orderId)
  const o = q.data

  return (
    <section className={styles.panel} aria-label={`Order ${o?.trackingId ?? orderId}`}>
      {/* Pinned: tracking ID and status stay visible while the details scroll underneath. */}
      <header className={styles.head}>
        <div className={styles.headMain}>
          <h2 className={styles.title}>{o?.trackingId ?? <Skeleton className="h-6 w-32" />}</h2>
          {o ? <StatusPill status={o.status} /> : <Skeleton className="h-[26px] w-24 rounded-full" />}
        </div>
        {onClose && (
          <Tip label="Close details">
            <Button variant="secondary" size="icon-sm" onClick={onClose} aria-label="Close order details">
              <X aria-hidden="true" />
            </Button>
          </Tip>
        )}
      </header>
      <ScrollArea className={styles.scrollArea}>
        <div key={orderId} className={styles.scroll}>
          {q.isPending && <PanelSkeleton />}
          {q.isError && (
            <div className={styles.center} role="alert">
              <p className={styles.errText}>{errMessage(q.error)}</p>
              <Button variant="secondary" size="sm" onClick={() => void q.refetch()}>
                Try again
              </Button>
            </div>
          )}
          {o && <Body order={o} onRefetch={() => void q.refetch()} />}
        </div>
      </ScrollArea>
    </section>
  )
}

/** Same blocks as the loaded panel, so the card does not jump when data arrives. */
function PanelSkeleton() {
  return (
    <div aria-busy="true" aria-label="Loading order" className="flex flex-col gap-4">
      <Skeleton className="h-[220px] rounded-[var(--radius-well-lg)]" />
      <div className="grid grid-cols-2 gap-3">
        <Skeleton className="col-span-2 h-10" />
        <Skeleton className="col-span-2 h-10" />
        <Skeleton className="h-8" />
        <Skeleton className="h-8" />
      </div>
      <Skeleton className="h-16" />
    </div>
  )
}

function Body({ order: o, onRefetch }: { order: OrderDetail; onRefetch: () => void }) {
  const ridersQ = useRiders()
  const hubsQ = useHubs()
  const riders = ridersQ.data ?? []
  const rider = o.riderId ? riders.find((r) => r.id === o.riderId) : undefined
  const hub = o.hubId ? hubsQ.data?.find((h) => h.id === o.hubId) : undefined
  const riderName = (id: string) => riders.find((r) => r.id === id)?.name ?? 'rider'

  const events = o.timeline.map((e) => ({ e, l: timelineLabel(e, riderName) })).filter((x) => x.l)

  return (
    <>
      <div className={styles.viewer}>
        <ParcelPhotos
          photos={o.photos ?? []}
          height={220}
          priority
          trackingId={o.trackingId}
        />
      </div>

      <dl className={styles.facts}>
        <div>
          <dt>From</dt>
          <dd>
            {o.pickup.address}
            <span className={styles.sub}>
              {o.sender.name}, <a href={`tel:${o.sender.phone}`}>{o.sender.phone}</a>
            </span>
          </dd>
        </div>
        <div>
          <dt>To</dt>
          <dd>
            {o.drop.address}
            <span className={styles.sub}>
              {o.recipient.name}, <a href={`tel:${o.recipient.phone}`}>{o.recipient.phone}</a>
            </span>
          </dd>
        </div>
        <div>
          <dt>Service</dt>
          <dd>{SERVICE_LABEL[o.serviceType] ?? o.serviceType}</dd>
        </div>
        <div>
          <dt>Payment</dt>
          <dd>{o.paymentType === 'cod' ? `Cash on delivery, ${formatPkr(o.pricePkr)} to collect` : 'Prepaid'}</dd>
        </div>
        <div>
          <dt>Price</dt>
          <dd>{formatPkr(o.pricePkr)}</dd>
        </div>
        <div>
          <dt>ETA</dt>
          <dd>
            {o.etaAt ? (
              <>
                <RelativeTime iso={o.etaAt} text={relativeFromNow(o.etaAt)} />
                <span className={styles.sub}>{clockTime(o.etaAt)}</span>
              </>
            ) : (
              'Not set'
            )}
          </dd>
        </div>
        <div>
          <dt>Zone</dt>
          <dd>{o.zone || 'Unknown'}</dd>
        </div>
        {o.hubId && (
          <div>
            <dt>Hub</dt>
            <dd>{hub?.name ?? 'Assigned hub'}</dd>
          </div>
        )}
      </dl>

      <div className={styles.block}>
        <h3 className={styles.h3}>Rider</h3>
        {o.riderId ? (
          <div className={styles.riderRow}>
            {rider && <RiderAvatar riderId={rider.id} hasPhoto={rider.hasPhoto} name={rider.name} size={40} />}
            <p>
              <strong>{rider?.name ?? 'Assigned rider'}</strong>
              {rider && (
                <span className={styles.sub}>
                  <a href={`tel:${rider.phone}`}>{rider.phone}</a>, {rider.vehicle}, {rider.zone}
                </span>
              )}
            </p>
          </div>
        ) : (
          <p className={styles.muted}>Unassigned</p>
        )}
      </div>

      <Actions order={o} riders={riders} onRefetch={onRefetch} />

      <div className={styles.block}>
        <h3 className={styles.h3}>Timeline</h3>
        {events.length === 0 ? (
          <p className={styles.muted}>No events yet.</p>
        ) : (
          <ol className={styles.timeline}>
            {events.map(({ e, l }, i) => (
              <li key={`${e.at}-${i}`} style={{ '--i': i } as CSSProperties}>
                <span className={styles.dot} aria-hidden="true" />
                <div>
                  <p>{l!.text}</p>
                  {l!.note && <p className={styles.sub}>{l!.note}</p>}
                  <p className={styles.time}>{clockTime(e.at)}</p>
                </div>
              </li>
            ))}
          </ol>
        )}
      </div>
    </>
  )
}

const DONE: Record<Action, string> = {
  receive_at_hub: 'Marked as received at the hub',
  pickup: 'Marked as picked up',
  depart: 'Marked as departed',
  out_for_delivery: 'Marked as out for delivery',
  deliver: 'Marked as delivered',
  fail: 'Delivery marked as failed',
  reschedule: 'Delivery rescheduled',
  return: 'Parcel marked as returned to sender',
  cancel: 'Order cancelled',
}

function Actions({ order: o, riders, onRefetch }: { order: OrderDetail; riders: Rider[]; onRefetch: () => void }) {
  const hubs = useHubs().data ?? []
  const strategies = useStrategies().data ?? ['nearest', 'least_loaded', 'zone']
  const assign = useAssign()
  const auto = useAutoAssign()
  const transition = useDispatcherTransition()

  const [riderId, setRiderId] = useState('')
  const [strategy, setStrategy] = useState('')
  const [hubId, setHubId] = useState('')
  const [reason, setReason] = useState('')
  const [pending, setPending] = useState<Pending>(null)
  const [error, setError] = useState<string | null>(null)

  const busy = assign.isPending || auto.isPending || transition.isPending
  const canAssign = CAN_ASSIGN.includes(o.status)
  const advance = ADVANCE[o.status]
  const activeRiders = riders.filter((r) => r.active)
  const chosenStrategy = strategy || strategies[0] || 'nearest'

  const fail = (e: unknown, fallback?: string) => {
    const msg = e instanceof ApiError && e.status === 409 && fallback ? fallback : errMessage(e)
    setError(msg)
    toast.error(msg)
    if (e instanceof ApiError && e.status === 409) onRefetch()
  }
  const clear = () => {
    setError(null)
    setPending(null)
    setReason('')
  }

  const doAssign = () => {
    setError(null)
    const name = riders.find((r) => r.id === riderId)?.name ?? 'the rider'
    assign.mutate(
      { orderId: o.id, riderId },
      {
        onSuccess: () => {
          setRiderId('')
          toast.success(`${o.trackingId} assigned to ${name}`)
        },
        onError: (e) => fail(e),
      },
    )
  }
  const doAuto = () => {
    setError(null)
    auto.mutate(
      { orderId: o.id, strategy: chosenStrategy },
      {
        onSuccess: (res) => toast.success(`${o.trackingId} assigned to ${riders.find((r) => r.id === res.riderId)?.name ?? 'a rider'} (${STRATEGY_LABEL[chosenStrategy] ?? chosenStrategy})`),
        onError: (e) => fail(e, `No rider available for ${STRATEGY_LABEL[chosenStrategy] ?? chosenStrategy}`),
      },
    )
  }
  const doTransition = (action: Action, extra: { reason?: string; hubId?: string } = {}) => {
    setError(null)
    transition.mutate(
      { orderId: o.id, action, ...extra },
      {
        onSuccess: () => {
          clear()
          toast.success(`${o.trackingId}: ${DONE[action]}`)
        },
        onError: (e) => fail(e),
      },
    )
  }

  const hasActions = canAssign || advance || o.status === 'booked' || o.status === 'at_hub' || o.status === 'failed'
  if (!hasActions) return null

  const assignLabel = o.status === 'assigned' ? 'Reassign' : 'Assign'

  return (
    <div className={styles.block}>
      <h3 className={styles.h3}>Actions</h3>

      {canAssign && (
        <div className={styles.group}>
          <SelectBox
            label={o.status === 'assigned' ? 'Reassign to' : 'Assign to'}
            value={riderId}
            onChange={setRiderId}
            placeholder="Choose a rider"
            options={activeRiders.map((r) => ({
              value: r.id,
              label: `${r.name}, ${r.load} active, ${r.zone}`,
              disabled: r.id === o.riderId,
            }))}
          />
          <Button size="sm" disabled={!riderId || busy} disabledReason={!riderId ? 'Choose a rider first' : undefined} loading={assign.isPending} onClick={doAssign}>
            {assignLabel}
          </Button>

          <SelectBox
            label="Auto-assign strategy"
            value={chosenStrategy}
            onChange={setStrategy}
            options={strategies.map((s) => ({ value: s, label: STRATEGY_LABEL[s] ?? s }))}
          />
          <Button size="sm" variant="secondary" disabled={busy} loading={auto.isPending} onClick={doAuto}>
            Auto-assign
          </Button>
        </div>
      )}

      {o.status === 'booked' && pending !== 'receive' && (
        <div className={styles.btnRow}>
          <Button size="sm" variant="secondary" disabled={busy} onClick={() => setPending('receive')}>
            Received at hub
          </Button>
        </div>
      )}
      {pending === 'receive' && (
        <div className={styles.confirm}>
          <SelectBox label="Hub" value={hubId} onChange={setHubId} placeholder="Choose a hub" options={hubs.map((h) => ({ value: h.id, label: h.name }))} />
          <div className={styles.btnRow}>
            <Button size="sm" disabled={!hubId || busy} disabledReason="Choose a hub first" loading={transition.isPending} onClick={() => doTransition('receive_at_hub', { hubId })}>
              Confirm
            </Button>
            <Button size="sm" variant="ghost" onClick={clear}>
              Back
            </Button>
          </div>
        </div>
      )}

      {advance && (
        <div className={styles.btnRow}>
          <Button
            size="sm"
            variant="secondary"
            disabled={busy}
            loading={transition.isPending && pending === null}
            onClick={() => (advance.action === 'fail' ? setPending('fail') : doTransition(advance.action))}
          >
            {advance.label}
          </Button>
        </div>
      )}

      {o.status === 'failed' && (
        <div className={styles.btnRow}>
          <Button size="sm" disabled={busy} loading={transition.isPending && pending === null} onClick={() => doTransition('reschedule')}>
            Reschedule
          </Button>
          <Button size="sm" variant="secondary" disabled={busy} onClick={() => setPending('return')}>
            Return to sender
          </Button>
        </div>
      )}

      {(o.status === 'booked' || o.status === 'at_hub') && (
        <div className={styles.btnRow}>
          <Button size="sm" variant="secondary" disabled={busy} onClick={() => setPending('cancel')}>
            Cancel order
          </Button>
        </div>
      )}

      {error && (
        <p className={styles.error} role="alert">
          {error}
        </p>
      )}

      <ConfirmDialog
        open={pending === 'cancel'}
        onOpenChange={(open) => !open && clear()}
        title={`Cancel ${o.trackingId}?`}
        description="The sender is told the booking is cancelled and no delivery will happen. This cannot be undone; a new order has to be booked instead."
        confirmLabel="Cancel order"
        cancelLabel="Keep order"
        loading={transition.isPending}
        onConfirm={() => doTransition('cancel')}
      />
      <ConfirmDialog
        open={pending === 'return'}
        onOpenChange={(open) => !open && clear()}
        title={`Return ${o.trackingId} to the sender?`}
        description="The delivery is given up and the parcel goes back to the sender. This cannot be undone."
        confirmLabel="Return to sender"
        cancelLabel="Keep order"
        loading={transition.isPending}
        onConfirm={() => doTransition('return')}
      />
      <ConfirmDialog
        open={pending === 'fail'}
        onOpenChange={(open) => !open && clear()}
        title={`Mark ${o.trackingId} as failed?`}
        description="The recipient sees that the attempt failed and the order is flagged on the dashboard. You can reschedule or return it afterwards."
        confirmLabel="Mark failed"
        cancelLabel="Back"
        loading={transition.isPending}
        onConfirm={() => reason.trim() && doTransition('fail', { reason: reason.trim() })}
      >
        <div className="flex flex-col gap-1.5">
          <Label htmlFor="fail-reason">Reason for the failed delivery</Label>
          <Input id="fail-reason" value={reason} onChange={(e) => setReason(e.target.value)} placeholder="For example, recipient unavailable" aria-describedby="fail-reason-hint" />
          <p id="fail-reason-hint" className="text-[13px] text-muted-foreground">
            Required. It is saved on the order timeline.
          </p>
        </div>
      </ConfirmDialog>
    </div>
  )
}
