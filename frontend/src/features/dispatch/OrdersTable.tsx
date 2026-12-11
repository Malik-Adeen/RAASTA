import { useRef, useState, type CSSProperties, type KeyboardEvent } from 'react'
import { Search } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import { Link, useSearchParams } from 'react-router-dom'
import type { Status } from '../../api/types'
import { prefetchOrder, useRiders } from '../../api/queries'
import { Button, EmptyState, LinkButton, RelativeTime, Segmented, SelectBox, StatusPill, Truncate, useSlashFocus } from '../../ui'
import RiderHover from './RiderHover'
import { shortAddress, shortDate } from './format'
import { useOrdersList, type OrderListParams } from './ordersApi'
import { formatPkr } from '../../ui/format'
import styles from './OrdersTable.module.css'

export interface OrdersTableProps {
  /** Forced status filter (hides the status chips). Without it the chips decide. */
  statuses?: Status[]
  /** Compact = dashboard "Recent orders": no filter bar, 8 rows, "View all" link to /dispatch/orders. */
  compact?: boolean
  selectedId?: string | null
  onSelect?: (orderId: string) => void
}

const PAGE_SIZE = 20
const COMPACT_ROWS = 8

const CHIPS: { id: string; label: string; statuses: Status[] }[] = [
  { id: 'all', label: 'All', statuses: [] },
  { id: 'pending', label: 'Pending', statuses: ['booked', 'at_hub', 'assigned', 'rescheduled'] },
  { id: 'transit', label: 'In transit', statuses: ['picked_up', 'in_transit', 'out_for_delivery'] },
  { id: 'delivered', label: 'Delivered', statuses: ['delivered'] },
  { id: 'failed', label: 'Failed', statuses: ['failed', 'returned_to_sender'] },
  { id: 'cancelled', label: 'Cancelled', statuses: ['cancelled'] },
]

/** Zone names from backend/internal/geo/gazetteer.go. */
const ZONES = [
  'Saddar', 'F-6', 'F-7', 'F-8', 'F-10', 'G-9', 'G-10', 'G-11', 'Blue Area',
  'I-8', 'I-10', 'E-11', 'Bahria Town', 'DHA II', 'Satellite Town', 'PWD',
]

const SERVICE_LABEL: Record<string, string> = { standard: 'Standard', same_day: 'Same day', fragile: 'Fragile' }

export default function OrdersTable({ statuses, compact = false, selectedId, onSelect }: OrdersTableProps) {
  const [sp, setSp] = useSearchParams()
  const get = (k: string) => (compact ? '' : (sp.get(k) ?? ''))

  const q = get('q')
  const chipId = get('status') || 'all'
  const zone = get('zone')
  const riderId = get('rider')
  const from = get('from')
  const to = get('to')
  const page = Math.max(1, Number.parseInt(get('page') || '1', 10) || 1)

  const chip = CHIPS.find((c) => c.id === chipId) ?? CHIPS[0]
  const params: OrderListParams = compact
    ? { statuses, limit: COMPACT_ROWS, offset: 0 }
    : {
        q: q || undefined,
        statuses: statuses ?? chip.statuses,
        zone: zone || undefined,
        riderId: riderId || undefined,
        from: from || undefined,
        to: to || undefined,
        limit: PAGE_SIZE,
        offset: (page - 1) * PAGE_SIZE,
      }

  const searchRef = useRef<HTMLInputElement>(null)
  useSlashFocus(searchRef)
  const orders = useOrdersList(params)
  const riders = useRiders()
  const riderById = new Map((riders.data ?? []).map((r) => [r.id, r]))

  /** Update filter params; any filter change resets to page 1. Keeps unrelated params (e.g. ?order=). */
  const setParam = (changes: Record<string, string>, keepPage = false) =>
    setSp(
      (prev) => {
        const next = new URLSearchParams(prev)
        for (const [k, v] of Object.entries(changes)) {
          if (v && !(k === 'status' && v === 'all') && !(k === 'page' && v === '1')) next.set(k, v)
          else next.delete(k)
        }
        if (!keepPage && !('page' in changes)) next.delete('page')
        return next
      },
      { replace: true },
    )

  // Debounced search: local input state, URL updated 300 ms after the last keystroke.
  const [qInput, setQInput] = useState(q)
  const timer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)
  const onSearch = (v: string) => {
    setQInput(v)
    clearTimeout(timer.current)
    timer.current = setTimeout(() => setParam({ q: v.trim() }), 300)
  }

  const clearFilters = () => {
    setQInput('')
    clearTimeout(timer.current)
    setParam({ q: '', status: '', zone: '', rider: '', from: '', to: '' })
  }

  const total = orders.data?.total ?? 0
  const items = orders.data?.items ?? []
  const offset = (page - 1) * PAGE_SIZE
  const hasFilters = !!(q || zone || riderId || from || to || chipId !== 'all')

  const onRowKey = (e: KeyboardEvent<HTMLTableRowElement>, id: string) => {
    if (e.key === 'Enter' || e.key === ' ') {
      e.preventDefault()
      onSelect?.(id)
    }
  }

  return (
    <div className={styles.wrap}>
      {!compact && (
        <div className={styles.filters}>
          <div className={styles.row}>
            <div className={`${styles.searchBox} ${styles.search}`}>
              <Search size={16} aria-hidden="true" />
              <Input
                ref={searchRef}
                type="search"
                className={styles.searchInput}
                placeholder="Search tracking ID, name or phone"
                aria-label="Search orders"
                aria-keyshortcuts="/"
                value={qInput}
                onChange={(e) => onSearch(e.target.value)}
              />
              <kbd className={styles.kbd} aria-hidden="true">/</kbd>
            </div>
            {!statuses && (
              <Segmented
                aria-label="Filter by status"
                value={chipId}
                onChange={(v) => setParam({ status: v })}
                options={CHIPS.map((c) => ({ value: c.id, label: c.label }))}
              />
            )}
          </div>
          <div className={styles.row}>
            <SelectBox
              label="Zone"
              className={styles.field}
              value={zone}
              onChange={(v) => setParam({ zone: v })}
              emptyLabel="All zones"
              options={ZONES.map((z) => ({ value: z, label: z }))}
            />
            <SelectBox
              label="Rider"
              className={styles.field}
              value={riderId}
              onChange={(v) => setParam({ rider: v })}
              emptyLabel="All riders"
              options={(riders.data ?? []).map((r) => ({ value: r.id, label: r.name }))}
            />
            <div className={styles.field}>
              <Label htmlFor="orders-from">From</Label>
              <Input id="orders-from" type="date" className="mt-1.5 h-10" value={from} max={to || undefined} onChange={(e) => setParam({ from: e.target.value })} />
            </div>
            <div className={styles.field}>
              <Label htmlFor="orders-to">To</Label>
              <Input id="orders-to" type="date" className="mt-1.5 h-10" value={to} min={from || undefined} onChange={(e) => setParam({ to: e.target.value })} />
            </div>
            {hasFilters && (
              <Button variant="ghost" size="sm" onClick={clearFilters}>
                Clear filters
              </Button>
            )}
          </div>
        </div>
      )}

      <div className={styles.scroll}>
        <ScrollArea orientation="horizontal">
          <table className={styles.table} aria-label={compact ? 'Recent orders' : 'Orders'} aria-busy={orders.isFetching}>
            <thead>
              <tr>
                <th scope="col">Tracking ID</th>
                <th scope="col">Recipient</th>
                <th scope="col">Pickup to drop</th>
                <th scope="col">Service</th>
                <th scope="col">Status</th>
                <th scope="col">Rider</th>
                <th scope="col" className={styles.num}>Price (PKR)</th>
                <th scope="col">Created</th>
              </tr>
            </thead>
            <tbody>
              {orders.isPending &&
                Array.from({ length: compact ? 5 : 8 }, (_, i) => (
                  <tr key={i} aria-hidden="true">
                    {Array.from({ length: 8 }, (_, j) => (
                      <td key={j}>
                        <Skeleton className="h-[22px]" />
                      </td>
                    ))}
                  </tr>
                ))}
              {items.map((o, idx) => {
                const rider = o.riderId ? riderById.get(o.riderId) : undefined
                return (
                  <tr
                    key={o.id}
                    style={{ '--i': idx } as CSSProperties}
                    tabIndex={0}
                    className={`${styles.row_} ${o.id === selectedId ? styles.selected : ''}`}
                    aria-current={o.id === selectedId ? 'true' : undefined}
                    onClick={() => onSelect?.(o.id)}
                    onPointerEnter={() => prefetchOrder(o.id)}
                    onFocus={() => prefetchOrder(o.id)}
                    onKeyDown={(e) => onRowKey(e, o.id)}
                  >
                    <td className={styles.track}>{o.trackingId}</td>
                    <td className={styles.recipient}>
                      <Truncate text={o.recipient.name}>{o.recipient.name}</Truncate>
                    </td>
                    <td className={styles.route}>
                      <Truncate text={`${o.pickup.address} to ${o.drop.address}`}>
                        {shortAddress(o.pickup.address)} <span aria-hidden="true">→</span>
                        <span className="visually-hidden"> to </span> {shortAddress(o.drop.address)}
                      </Truncate>
                    </td>
                    <td>{SERVICE_LABEL[o.serviceType] ?? o.serviceType}</td>
                    <td>
                      <StatusPill status={o.status} />
                    </td>
                    <td>
                      {rider ? <RiderHover rider={rider} /> : o.riderId ? 'Rider' : <span className={styles.muted}>Unassigned</span>}
                    </td>
                    <td className={styles.num}>{formatPkr(o.pricePkr)}</td>
                    <td className={styles.muted}>
                      <RelativeTime iso={o.createdAt} text={shortDate(o.createdAt)} />
                    </td>
                  </tr>
                )
              })}
            </tbody>
          </table>
        </ScrollArea>
        {orders.isError && (
          <div className={styles.state} role="alert">
            <p>{orders.error instanceof Error ? orders.error.message : 'Could not load orders.'}</p>
            <Button variant="secondary" size="sm" onClick={() => void orders.refetch()}>
              Try again
            </Button>
          </div>
        )}
        {!orders.isPending && !orders.isError && items.length === 0 && (
          <EmptyState
            title={hasFilters ? 'No orders match these filters' : 'No orders yet'}
            description={hasFilters ? 'Try widening the search or clearing the filters.' : 'Book the first order to see it here.'}
            action={
              hasFilters ? (
                <Button variant="secondary" size="sm" onClick={clearFilters}>
                  Clear filters
                </Button>
              ) : (
                <LinkButton to="/book" size="sm">
                  Create order
                </LinkButton>
              )
            }
          />
        )}
      </div>

      {compact ? (
        <div className={styles.foot}>
          <Link to="/dispatch/orders" className={styles.link}>
            View all orders
          </Link>
        </div>
      ) : (
        total > 0 && (
          <nav className={styles.foot} aria-label="Pagination">
            <span className={styles.muted} aria-live="polite">
              {offset + 1}–{Math.min(offset + PAGE_SIZE, total)} of {total}
            </span>
            <span className={styles.pager}>
              <Button variant="secondary" size="sm" disabled={page <= 1} disabledReason="You are on the first page" onClick={() => setParam({ page: String(page - 1) }, true)}>
                Previous
              </Button>
              <Button variant="secondary" size="sm" disabled={offset + PAGE_SIZE >= total} disabledReason="You are on the last page" onClick={() => setParam({ page: String(page + 1) }, true)}>
                Next
              </Button>
            </span>
          </nav>
        )
      )}
    </div>
  )
}
