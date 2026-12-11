import { useMemo } from 'react'
import { Link } from 'react-router-dom'
import { ArrowRight } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '../../api/client'
import { useMyHistory } from '../../api/queries'
import type { Order } from '../../api/types'
import { prefetchRiderTask } from '../../app/pages'
import { Button, EmptyState, StatusPill, usePageTitle } from '../../ui'
import { formatPkr, formatTime } from '../../ui/format'
import { dayLabel, stopArea } from './taskUtils'
import { prefetchTaskOrder } from './useTaskOrder'
import styles from './rider.module.css'

function group(items: Order[]): { label: string; items: Order[] }[] {
  const out: { label: string; items: Order[] }[] = []
  for (const o of items) {
    const label = dayLabel(o.updatedAt)
    const last = out[out.length - 1]
    if (last && last.label === label) last.items.push(o)
    else out.push({ label, items: [o] })
  }
  return out
}

export default function HistoryPage() {
  usePageTitle('History')
  const q = useMyHistory()
  const items = useMemo(() => q.data?.pages.flatMap((p) => p.items) ?? [], [q.data])
  const groups = useMemo(() => group(items), [items])
  const error = q.error instanceof ApiError ? q.error.message : q.error ? 'Could not load history.' : null

  return (
    <div className={styles.page}>
      <h1 className={styles.h1}>History</h1>

      {q.isPending && (
        <div className={styles.list} aria-busy="true" aria-label="Loading history">
          {[0, 1, 2].map((i) => (
            <Skeleton key={i} className="h-[92px] rounded-[var(--radius-panel)]" />
          ))}
        </div>
      )}
      {error && (
        <div className={styles.errorBox} role="alert">
          {error}{' '}
          <Button size="sm" variant="secondary" onClick={() => void q.refetch()}>
            Retry
          </Button>
        </div>
      )}
      {!q.isPending && !error && items.length === 0 && (
        <EmptyState title="No finished deliveries yet" description="Delivered and failed parcels show up here once you complete them." />
      )}

      {groups.map((g) => (
        <section key={g.label} aria-label={g.label}>
          <h2 className={styles.h2}>{g.label}</h2>
          <ul className={`${styles.list} stagger`}>
            {g.items.map((o) => (
              <li key={o.id}>
                  <Link
                    to={`/rider/task/${o.id}`}
                    className={styles.card}
                    onPointerEnter={() => {
                      prefetchRiderTask()
                      prefetchTaskOrder(o.id)
                    }}
                    onPointerDown={prefetchRiderTask}
                  >
                    <span className={styles.cardTop}>
                      <span className={styles.tracking}>{o.trackingId}</span>
                      <StatusPill status={o.status} />
                    </span>
                    <span className={styles.route}>
                      <span>{stopArea(o.pickup, o.zone)}</span>
                      <ArrowRight size={14} aria-label="to" className={styles.arrow} />
                      <span>{stopArea(o.drop)}</span>
                    </span>
                    <span className={styles.meta}>
                      {formatTime(o.updatedAt)} · {o.recipient.name}
                      {o.paymentType === 'cod' && ` · COD ${formatPkr(o.pricePkr)}`}
                    </span>
                  </Link>
              </li>
            ))}
          </ul>
        </section>
      ))}

      {q.hasNextPage && (
        <Button variant="secondary" size="lg" block loading={q.isFetchingNextPage} onClick={() => void q.fetchNextPage()}>
          Load more
        </Button>
      )}
    </div>
  )
}
