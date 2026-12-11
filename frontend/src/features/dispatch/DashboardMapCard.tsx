import { Suspense, useEffect, useMemo, useState } from 'react'
import { Skeleton } from '@/components/ui/skeleton'
import { useOrder } from '../../api/queries'
import type { Point } from '../../api/types'
import { RouteMap } from '../map'
import { routeKm } from './dashboardApi'
import styles from './Dashboard.module.css'

export interface RiderFix {
  point: Point
  at: number
}

interface Props {
  orderId: string | null
  rider: RiderFix | null
}

const LIVE_MS = 60_000

export default function DashboardMapCard({ orderId, rider }: Props) {
  const { data: order, isPending, isError } = useOrder(orderId)
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 10_000)
    return () => clearInterval(t)
  }, [])

  const km = useMemo(() => {
    if (!order) return null
    const pts = order.route.length > 1 ? order.route : [order.pickup, order.drop]
    return routeKm(pts)
  }, [order])

  const live = !!rider && now - rider.at < LIVE_MS

  if (!orderId) {
    return (
      <section className={`${styles.card} ${styles.mapCard}`} aria-label="Route map">
        <div className={styles.mapEmpty}>Select an order to see its route.</div>
      </section>
    )
  }

  return (
    <section className={`${styles.card} ${styles.mapCard}`} aria-label="Route map">
      <div className={styles.mapWrap}>
        {isPending ? (
          <Skeleton className={styles.mapSkel} aria-busy="true" />
        ) : isError || !order ? (
          <div className={styles.mapEmpty} role="alert">Could not load the route.</div>
        ) : (
          <Suspense fallback={<Skeleton className={styles.mapSkel} />}>
            <RouteMap
              route={order.route}
              pickup={order.pickup}
              drop={order.drop}
              rider={rider?.point ?? null}
              height="auto"
              className={styles.map}
            />
          </Suspense>
        )}
        {order && (
          <div className={styles.chips}>
            {km !== null && <span className={styles.chip}>{km.toFixed(1)} km route</span>}
            <span className={`${styles.chip} ${live ? styles.chipLive : ''}`}>
              {live && <span className={styles.liveDot} aria-hidden="true" />}
              {live ? 'Live' : order.riderId ? 'No location yet' : 'Waiting for rider'}
            </span>
          </div>
        )}
      </div>
    </section>
  )
}
