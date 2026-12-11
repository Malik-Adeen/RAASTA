import { useCallback, useEffect, useRef, useState } from 'react'
import { toast } from 'sonner'
import { Search } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import type { FormEvent } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { useQueryClient } from '@tanstack/react-query'
import type { WsMessage } from '../../api/types'
import { ApiError, getOrder } from '../../api/client'
import { keys, useOrder, useRiders } from '../../api/queries'
import AppShell from '../../app/AppShell'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import DashboardAlerts from './DashboardAlerts'
import DashboardKpis from './DashboardKpis'
import DashboardMapCard from './DashboardMapCard'
import type { RiderFix } from './DashboardMapCard'
import { fetchOldestUnassigned, useUrgentOrderId } from './dashboardApi'
import OrderDetailPanel from './OrderDetailPanel'
import OrdersTable from './OrdersTable'
import { useAutoAssign } from './ordersApi'
import { EmptyState, LinkButton, useSlashFocus } from '../../ui'
import styles from './Dashboard.module.css'

const today = new Intl.DateTimeFormat('en-GB', { weekday: 'long', day: 'numeric', month: 'long' }).format(new Date())

export default function DispatchPage() {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const [params, setParams] = useSearchParams()
  const fromUrl = params.get('order')
  const [q, setQ] = useState('')
  const [assigning, setAssigning] = useState(false)
  const searchRef = useRef<HTMLInputElement>(null)
  useSlashFocus(searchRef)
  const autoAssign = useAutoAssign()
  const ridersQ = useRiders()
  const [fixes, setFixes] = useState<Record<string, RiderFix>>({})
  const [riderFixes, setRiderFixes] = useState<Record<string, RiderFix>>({})

  const urgent = useUrgentOrderId(!fromUrl)
  const selected = fromUrl ?? urgent.data ?? null
  const order = useOrder(selected)

  const select = useCallback(
    (id: string) => {
      setParams(
        (p) => {
          const next = new URLSearchParams(p)
          next.set('order', id)
          return next
        },
        { replace: true },
      )
    },
    [setParams],
  )

  const onMessage = useCallback((msg: WsMessage) => {
    if (msg.type !== 'rider.location') return
    const fix: RiderFix = { point: { lat: msg.payload.lat, lng: msg.payload.lng }, at: Date.now() }
    setRiderFixes((s) => ({ ...s, [msg.payload.riderId]: fix }))
    const oid = msg.payload.orderId
    if (oid) setFixes((s) => ({ ...s, [oid]: fix }))
  }, [])
  const { subscribe, unsubscribe } = useLiveEvents({ onMessage })

  useEffect(() => {
    if (!selected) return
    subscribe(selected)
    return () => unsubscribe(selected)
  }, [selected, subscribe, unsubscribe])

  const riderId = order.data?.riderId
  const rider: RiderFix | null = (selected && fixes[selected]) || (riderId ? riderFixes[riderId] : null) || null


  const assign = async () => {
    setAssigning(true)
    try {
      const id = await qc.fetchQuery({ queryKey: ['orders', 'oldest-unassigned'], queryFn: fetchOldestUnassigned, staleTime: 0 })
      if (!id) {
        toast.info('No orders are waiting for a rider.')
        return
      }
      const res = await autoAssign.mutateAsync({ orderId: id, strategy: 'least_loaded' })
      select(id)
      const tracking = await qc.fetchQuery({ queryKey: keys.order(id), queryFn: ({ signal }) => getOrder(id, signal), staleTime: 30_000 })
      const riders = ridersQ.data ?? []
      const name = riders.find((r) => r.id === res.riderId)?.name ?? 'a rider'
      toast.success(`${tracking.trackingId} assigned to ${name} (least loaded)`)
    } catch (e) {
      if (e instanceof ApiError && e.status === 409) toast.error('No rider is free right now.')
      else toast.error(e instanceof Error ? e.message : 'Could not assign the order.')
    } finally {
      setAssigning(false)
    }
  }

  const search = (e: FormEvent) => {
    e.preventDefault()
    const term = q.trim()
    navigate(term ? `/dispatch/orders?q=${encodeURIComponent(term)}` : '/dispatch/orders')
  }

  return (
    <AppShell title="Dispatch">
      <div className={styles.page}>
        <div className={styles.topRow}>
          <span className={styles.date}>{today}</span>
          <form className={styles.search} role="search" onSubmit={search}>
            <label className="visually-hidden" htmlFor="dash-search">Search orders</label>
            <Search size={16} aria-hidden="true" />
            <Input
              id="dash-search"
              ref={searchRef}
              type="search"
              className={styles.searchInput}
              placeholder="Search tracking ID or name"
              aria-keyshortcuts="/"
              value={q}
              onChange={(e) => setQ(e.target.value)}
            />
            <kbd className={styles.kbd} aria-hidden="true">/</kbd>
          </form>
        </div>

        <DashboardKpis />

        <div className={styles.middle}>
          <section className={`${styles.card} ${styles.orderCard}`} aria-label="Selected order">
            {selected ? (
              <OrderDetailPanel orderId={selected} />
            ) : urgent.isPending ? (
              <div className={styles.orderEmpty} aria-busy="true" aria-label="Loading order">
                <Skeleton className="mb-3 h-[180px] rounded-[var(--radius-well-lg)]" />
                <Skeleton className="mb-3 h-[52px] rounded-[var(--radius-well)]" />
                <Skeleton className="h-[52px] rounded-[var(--radius-well)]" />
              </div>
            ) : (
              <div className={styles.orderEmpty}>
                <EmptyState
                  title="No orders yet"
                  description="Orders you book or receive show up here with their route and timeline."
                  action={<LinkButton to="/book" size="sm">Create order</LinkButton>}
                />
              </div>
            )}
          </section>
          <DashboardMapCard orderId={selected} rider={rider} />
          <DashboardAlerts selectedId={selected} onSelect={select} onAssign={() => void assign()} assigning={assigning} />
        </div>

        <section className={styles.recent} aria-label="Recent orders">
          <h2 className={styles.cardTitle}>Recent orders</h2>
          <OrdersTable compact selectedId={selected} onSelect={select} />
        </section>
      </div>
    </AppShell>
  )
}
