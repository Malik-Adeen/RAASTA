import { useEffect, useState } from 'react'
import { toast } from 'sonner'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '../../api/client'
import type { Order } from '../../api/types'
import AppShell from '../../app/AppShell'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { Button, ConfirmDialog, EmptyState, LinkButton, Panel, RelativeTime, Sheet, StatusPill, Truncate } from '../../ui'
import { shortDate } from '../dispatch/format'
import { formatDateTime, formatPkr } from '../../ui/format'
import { useOrder } from '../../api/queries'
import { useCustomerTransition, useMyOrders } from './customerApi'
import styles from './customer.module.css'

const TERMINAL = new Set(['delivered', 'cancelled', 'returned_to_sender'])
const CANCELLABLE = new Set(['booked', 'at_hub', 'assigned', 'rescheduled'])

export default function MyParcelsPage() {
  const { data, isLoading, error, refetch } = useMyOrders({ limit: 50 })
  const live = useLiveEvents()
  const tx = useCustomerTransition()
  const [confirm, setConfirm] = useState<Order | null>(null)
  const [codeFor, setCodeFor] = useState<Order | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)

  const { subscribe } = live
  useEffect(() => {
    data?.items.filter((o) => !TERMINAL.has(o.status)).forEach((o) => subscribe(o.id))
  }, [data, subscribe])

  const run = async (o: Order, action: 'cancel' | 'reschedule') => {
    setActionError(null)
    try {
      await tx.mutateAsync({ orderId: o.id, action })
      setConfirm(null)
      toast.success(action === 'cancel' ? `${o.trackingId} cancelled` : `${o.trackingId} rescheduled`)
    } catch (e) {
      const msg = e instanceof ApiError ? e.message : 'That did not work. Try again.'
      setActionError(msg)
      toast.error(msg)
    }
  }

  const items = data?.items ?? []

  return (
    <AppShell title="My parcels" hasLiveSocket>
      {isLoading ? (
        <div className={styles.list} aria-busy="true" aria-label="Loading your parcels">
          {[0, 1, 2].map((i) => (
            <Skeleton key={i} className="h-[104px] rounded-[var(--radius-panel)]" />
          ))}
        </div>
      ) : error ? (
        <Panel>
          <p className={styles.errorText} role="alert">
            {error instanceof ApiError ? error.message : 'Could not load your parcels.'}
          </p>
          <Button variant="secondary" onClick={() => void refetch()}>
            Retry
          </Button>
        </Panel>
      ) : items.length === 0 ? (
        <Panel>
          <EmptyState
            title="No parcels yet"
            description="Book a parcel and it will show up here."
            action={<LinkButton to="/book">Book your first parcel</LinkButton>}
          />
        </Panel>
      ) : (
        <>
          {actionError && !confirm && (
            <p className={styles.errorText} role="alert">
              {actionError}
            </p>
          )}
          <ul className={`${styles.list} stagger`}>
            {items.map((o) => (
              <li key={o.id} className={styles.parcel}>
                <div className={styles.parcelMain}>
                  <div className={styles.parcelTop}>
                    <span className={styles.trackingId}>{o.trackingId}</span>
                    <StatusPill status={o.status} />
                  </div>
                  <div className={styles.parcelMeta}>
                    <span>To {o.recipient.name}</span>
                    <Truncate text={o.drop.address} className={styles.addr}>
                      {o.drop.address}
                    </Truncate>
                    <span>{formatPkr(o.pricePkr)}</span>
                    <span>
                      Booked <RelativeTime iso={o.createdAt} text={shortDate(o.createdAt)} />
                    </span>
                    {o.etaAt && <span>ETA {formatDateTime(o.etaAt)}</span>}
                  </div>
                </div>
                <div className={styles.parcelActions}>
                  <LinkButton to={`/track/${encodeURIComponent(o.trackingId)}`} size="sm">
                    Track
                  </LinkButton>
                  {CANCELLABLE.has(o.status) && (
                    <Button
                      size="sm"
                      variant="secondary"
                      onClick={() => {
                        setActionError(null)
                        setConfirm(o)
                      }}
                    >
                      Cancel
                    </Button>
                  )}
                  {!TERMINAL.has(o.status) && (
                    <Button size="sm" variant="secondary" onClick={() => setCodeFor(o)}>
                      Delivery code
                    </Button>
                  )}
                  {o.status === 'failed' && (
                    <Button size="sm" variant="secondary" loading={tx.isPending && tx.variables?.orderId === o.id} onClick={() => void run(o, 'reschedule')}>
                      Reschedule
                    </Button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        </>
      )}

      <ConfirmDialog
        open={!!confirm}
        onOpenChange={(o) => !o && setConfirm(null)}
        title="Cancel this parcel?"
        description={
          <>
            {confirm?.trackingId} will be cancelled and cannot be restored. No rider will collect it. You can book a new parcel at any time.
            {actionError && (
              <span className={styles.errorText} role="alert" style={{ display: 'block', marginTop: 8 }}>
                {actionError}
              </span>
            )}
          </>
        }
        confirmLabel="Cancel parcel"
        cancelLabel="Keep parcel"
        loading={tx.isPending}
        onConfirm={() => confirm && void run(confirm, 'cancel')}
      />

      <Sheet open={!!codeFor} onClose={() => setCodeFor(null)} title="Delivery code">
        {codeFor && <DeliveryCode order={codeFor} />}
      </Sheet>
    </AppShell>
  )
}

function DeliveryCode({ order }: { order: Order }) {
  const { data, isPending, isError } = useOrder(order.id)
  const [copied, setCopied] = useState(false)
  const otp = data?.deliveryOtp
  if (isPending) return <Skeleton className="h-28 rounded-[var(--radius-well-lg)]" aria-busy="true" />
  if (isError || !otp) return <p className={styles.errorText} role="alert">Could not load the delivery code.</p>
  const copy = () => {
    void navigator.clipboard?.writeText(otp).then(() => {
      toast.success('Delivery code copied')
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
    })
  }
  return (
    <div className={styles.otpBox}>
      <div className={styles.otpLabel}>{order.trackingId}</div>
      <div className={styles.otp} aria-label={`Delivery code ${otp.split('').join(' ')}`}>
        {otp}
      </div>
      <p className={styles.muted}>Give this code to the recipient; the rider asks for it on delivery.</p>
      <div className={styles.actions}>
        <Button variant="secondary" onClick={copy}>
          {copied ? 'Copied' : 'Copy'}
        </Button>
      </div>
    </div>
  )
}
