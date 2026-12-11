import { useState } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import { toast } from 'sonner'
import { ArrowLeft, Navigation, Phone } from 'lucide-react'
import { Button as UiButton } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Textarea } from '@/components/ui/textarea'
import { ApiError } from '../../api/client'
import { keys, useTransition } from '../../api/queries'
import type { Action, OrderDetail } from '../../api/types'
import { useAuth } from '../../auth/AuthContext'
import { Button, Field, Sheet, StatusPill, usePageTitle } from '../../ui'
import { formatPkr } from '../../ui/format'
import { useOnline, usePendingPhotos } from '../photos'
import PhotoSlot from './PhotoSlot'
import StepTracker from './StepTracker'
import { DONE, isActive, navigateUrl, NEXT, SERVICE_LABEL } from './taskUtils'
import { useTaskOrder } from './useTaskOrder'
import styles from './task.module.css'

const FAIL_REASONS = ['Recipient not home', 'Wrong address', 'Refused', 'Unreachable by phone', 'Other'] as const

function describeError(e: unknown): string {
  if (e instanceof ApiError) {
    if (e.status === 0) return e.message
    if (e.status === 403) return 'This order is not assigned to you.'
    return e.message
  }
  return 'Something went wrong. Try again.'
}

function failReason(o: OrderDetail): string | null {
  const e = [...o.timeline].reverse().find((t) => t.to === 'failed')
  const p = e?.payload as { reason?: unknown } | undefined
  return p && typeof p.reason === 'string' && p.reason ? p.reason : null
}

function PageSkeleton() {
  return (
    <div className={styles.page} aria-busy="true" aria-label="Loading task">
      <Skeleton className="h-11 w-48" />
      <Skeleton className="h-[72px] rounded-[var(--radius-panel)]" />
      <Skeleton className="h-[220px] rounded-[var(--radius-panel)]" />
      <Skeleton className="h-[320px] rounded-[var(--radius-panel)]" />
    </div>
  )
}

export default function TaskPage() {
  const { id = '' } = useParams()
  const { user } = useAuth()
  const navigate = useNavigate()
  const location = useLocation()
  const qc = useQueryClient()
  const q = useTaskOrder(id)
  const mutation = useTransition()
  const order = q.data
  const [otp, setOtp] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [failOpen, setFailOpen] = useState(false)
  const [reason, setReason] = useState('')
  const [other, setOther] = useState('')
  usePageTitle(order ? order.trackingId : 'Task')
  const online = useOnline()
  const pendingStages = new Set(
    usePendingPhotos()
      .filter((p) => p.orderId === id)
      .map((p) => p.stage),
  )

  const back = () => {
    // Came from a tab (tasks or history): go back there. Opened directly: go to the task list.
    if (location.key !== 'default') navigate(-1)
    else navigate('/rider')
  }

  if (!order) {
    if (q.isError) {
      return (
        <div className={styles.page}>
          <Button variant="secondary" onClick={() => navigate('/rider', { replace: true })}>
            <ArrowLeft aria-hidden="true" /> Tasks
          </Button>
          <div className={styles.errorBox} role="alert">
            {q.error instanceof ApiError && q.error.status === 404
              ? 'This task is not assigned to you, or it no longer exists.'
              : describeError(q.error)}
          </div>
        </div>
      )
    }
    return <PageSkeleton />
  }

  const photos = order.photos ?? []
  const pickupPhoto = photos.find((p) => p.stage === 'pickup')
  const deliveryPhoto = photos.find((p) => p.stage === 'delivery')
  const mine = order.riderId === user?.id
  const live = mine && isActive(order.status)
  const next = live ? NEXT[order.status] : undefined
  const canDeliver = live && order.status === 'out_for_delivery'
  const otpValid = /^[0-9]{4}$/.test(otp)
  const reasonText = reason === 'Other' ? other.trim() : reason
  const failed = order.status === 'failed' ? failReason(order) : null

  const run = (input: { action: Action; reason?: string; otp?: string }) => {
    if (mutation.isPending) return
    setError(null)
    mutation.mutate(
      { orderId: order.id, ...input },
      {
        onSuccess: (o) => {
          toast.success(`${order.trackingId}: ${DONE[input.action] ?? 'updated'}`)
          // Show the new step at once; the invalidation in useTransition refreshes the timeline behind it.
          qc.setQueryData<OrderDetail>(keys.order(order.id), (old) => (old ? { ...old, ...o } : old))
          setOtp('')
          setFailOpen(false)
          if (o.status === 'delivered' || o.status === 'failed') navigate('/rider', { replace: true })
        },
        onError: (e) => {
          if (e instanceof ApiError && e.status === 422) setError('Wrong code, ask the recipient again.')
          else if (e instanceof ApiError && e.status === 409) {
            setError('This order changed, refreshing.')
            void q.refetch()
          } else setError(describeError(e))
        },
      },
    )
  }

  const atPickup = order.status === 'assigned'
  // A photo waiting on the phone counts: the parcel was photographed. The status change itself needs the network.
  const pickupDone = !!pickupPhoto || pendingStages.has('pickup')
  const deliveryDone = !!deliveryPhoto || pendingStages.has('delivery')
  const OFFLINE_REASON = 'You’re offline — reconnect to update the parcel'
  const deliverBlock = !online
    ? OFFLINE_REASON
    : !otpValid
      ? 'Enter the 4-digit code from the recipient'
      : !deliveryDone
        ? 'Take the delivery photo first'
        : undefined

  return (
    <div className={`${styles.page} ${live ? styles.pageWithBar : ''}`}>
      <header className={styles.head}>
        <UiButton variant="secondary" size="icon" className={styles.backBtn} onClick={back} aria-label="Back">
          <ArrowLeft aria-hidden="true" />
        </UiButton>
        <div className={styles.headText}>
          <h1 className={styles.h1}>{order.trackingId}</h1>
          <p className={styles.sub}>{SERVICE_LABEL[order.serviceType]}</p>
        </div>
        <StatusPill status={order.status} />
      </header>

      <div className={styles.card}>
        <StepTracker status={order.status} />
        {failed && <p className={styles.failNote}>Reason: {failed}</p>}
        {!live && mine && <p className={styles.sub}>This task is finished. You can only look at it.</p>}
      </div>

      <section className={styles.card} aria-labelledby="det-h">
        <h2 id="det-h" className={styles.h2}>
          Details
        </h2>
        <dl className={styles.facts}>
          <div>
            <dt>Pickup</dt>
            <dd>
              {order.pickup.address}
              <span className={styles.person}>
                {order.sender.name}
                {order.sender.phone && (
                  <a href={`tel:${order.sender.phone}`} className={styles.call} aria-label={`Call sender ${order.sender.name}`}>
                    <Phone size={14} aria-hidden="true" /> {order.sender.phone}
                  </a>
                )}
              </span>
            </dd>
          </div>
          <div>
            <dt>Drop-off</dt>
            <dd>
              {order.drop.address}
              <span className={styles.person}>
                {order.recipient.name}
                {order.recipient.phone && (
                  <a href={`tel:${order.recipient.phone}`} className={styles.call} aria-label={`Call recipient ${order.recipient.name}`}>
                    <Phone size={14} aria-hidden="true" /> {order.recipient.phone}
                  </a>
                )}
              </span>
            </dd>
          </div>
          <div>
            <dt>Parcel</dt>
            <dd>
              {order.parcel.lengthCm} × {order.parcel.widthCm} × {order.parcel.heightCm} cm, {order.parcel.weightKg} kg
            </dd>
          </div>
          <div>
            <dt>{order.paymentType === 'cod' ? 'Cash to collect' : 'Payment'}</dt>
            <dd>{order.paymentType === 'cod' ? formatPkr(order.pricePkr) : 'Prepaid, nothing to collect'}</dd>
          </div>
        </dl>
        {live && (
          <UiButton asChild variant="secondary" size="lg" className="w-full">
            <a href={navigateUrl(order)} target="_blank" rel="noopener noreferrer">
              <Navigation aria-hidden="true" />
              Navigate to {atPickup ? 'pickup' : 'drop-off'}
              <span className="visually-hidden"> (opens Google Maps)</span>
            </a>
          </UiButton>
        )}
      </section>

      <section className={styles.card} aria-labelledby="ph-h">
        <h2 id="ph-h" className={styles.h2}>
          Photos
        </h2>
        <div className={styles.slots}>
          <PhotoSlot
            orderId={order.id}
            trackingId={order.trackingId}
            stage="pickup"
            photo={pickupPhoto}
            enabled
            readOnly={!live}
          />
          <PhotoSlot
            orderId={order.id}
            trackingId={order.trackingId}
            stage="delivery"
            photo={deliveryPhoto}
            enabled={!live || order.status === 'out_for_delivery'}
            reason="Opens when you are out for delivery"
            readOnly={!live}
          />
        </div>
      </section>

      {canDeliver && (
        <section className={styles.card} aria-labelledby="ho-h">
          <h2 id="ho-h" className={styles.h2}>
            Hand over
          </h2>
          <Field
            label="4-digit code from the recipient"
            inputMode="numeric"
            pattern="[0-9]{4}"
            maxLength={4}
            autoComplete="one-time-code"
            value={otp}
            className={styles.otp}
            onChange={(e) => setOtp(e.target.value.replace(/\D/g, '').slice(0, 4))}
          />
        </section>
      )}

      {live && (
        <div className={styles.bar}>
          <div className={styles.barInner}>
            {error && (
              <p className={styles.error} role="alert">
                {error}
              </p>
            )}
            {next && (
              <Button
                size="lg"
                block
                loading={mutation.isPending}
                disabled={!online || (atPickup && !pickupDone)}
                disabledReason={!online ? OFFLINE_REASON : 'Take the pickup photo first'}
                onClick={() => run({ action: next.action })}
              >
                {next.label}
              </Button>
            )}
            {canDeliver && (
              <>
                <Button
                  size="lg"
                  block
                  loading={mutation.isPending}
                  disabled={!!deliverBlock}
                  disabledReason={deliverBlock}
                  onClick={() => run({ action: 'deliver', otp })}
                >
                  Confirm delivery
                </Button>
                <Button
                  size="lg"
                  block
                  variant="secondary"
                  disabled={mutation.isPending || !online}
                  disabledReason={!online ? OFFLINE_REASON : undefined}
                  onClick={() => setFailOpen(true)}
                >
                  Couldn’t deliver
                </Button>
              </>
            )}
          </div>
        </div>
      )}

      <Sheet open={failOpen} onClose={() => setFailOpen(false)} title="Couldn’t deliver">
        <form
          className={styles.sheetStack}
          onSubmit={(e) => {
            e.preventDefault()
            if (reasonText) run({ action: 'fail', reason: reasonText })
          }}
        >
          <fieldset className={styles.reasons}>
            <legend className="visually-hidden">Reason</legend>
            {FAIL_REASONS.map((r) => (
              <label key={r} className={styles.reason}>
                <input type="radio" name="reason" value={r} checked={reason === r} onChange={() => setReason(r)} />
                {r}
              </label>
            ))}
          </fieldset>
          {reason === 'Other' && (
            <div className="flex flex-col gap-1.5">
              <label htmlFor="fail-other" className="text-sm font-medium">
                What happened?
              </label>
              <Textarea id="fail-other" value={other} onChange={(e) => setOther(e.target.value)} autoFocus />
            </div>
          )}
          <p className={styles.sub}>This can’t be undone. The parcel goes back to dispatch.</p>
          {error && (
            <p className={styles.error} role="alert">
              {error}
            </p>
          )}
          <Button size="lg" block variant="danger" type="submit" loading={mutation.isPending} disabled={!reasonText} disabledReason="Choose a reason first">
            Report failed delivery
          </Button>
          <Button size="lg" block variant="secondary" onClick={() => setFailOpen(false)} disabled={mutation.isPending}>
            Cancel
          </Button>
        </form>
      </Sheet>
    </div>
  )
}
