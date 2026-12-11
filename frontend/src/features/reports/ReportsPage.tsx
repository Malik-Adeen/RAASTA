import { useMemo, useState, type CSSProperties, type ReactNode } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { Banknote, CalendarDays, CheckCircle2, ChevronLeft, ChevronRight, CircleAlert, Percent, Printer, Timer } from 'lucide-react'
import { Input } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { useDailyReport } from '../../api/queries'
import type { DailyReport, DailyRider } from '../../api/types'
import AppShell from '../../app/AppShell'
import { prefetchRiderDetail } from '../../app/pages'
import { addDays, longDate, PKT_DATE, todayPkt } from '../../lib/pktDate'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { Button, EmptyState, formatPkr, Panel, Truncate } from '../../ui'
import dash from '../dispatch/Dashboard.module.css'
import { RiderAvatar } from '../photos'
import styles from './reports.module.css'

/** delivered / (delivered + failed), or null when nothing was attempted. */
const rate = (delivered: number, failed: number): number | null =>
  delivered + failed === 0 ? null : delivered / (delivered + failed)

const pct = (r: number | null): string => (r === null ? '-' : `${Math.round(r * 100)}%`)

function minutes(m: number | null): string {
  if (m === null) return '-'
  const total = Math.round(m)
  if (total < 60) return `${total} min`
  return `${Math.floor(total / 60)} h ${String(total % 60).padStart(2, '0')} min`
}

const hourLabel = (h: number): string => `${String(h).padStart(2, '0')}:00`

// ---- KPI strip ----

interface Kpi {
  icon: ReactNode
  value: string
  note: string
}

function kpis(r: DailyReport): Kpi[] {
  const t = r.totals
  const attempted = t.delivered + t.failed
  return [
    { icon: <CheckCircle2 size={18} aria-hidden="true" />, value: t.delivered.toLocaleString('en-PK'), note: `${t.booked.toLocaleString('en-PK')} booked that day` },
    { icon: <CircleAlert size={18} aria-hidden="true" />, value: t.failed.toLocaleString('en-PK'), note: `${t.cancelled} cancelled, ${t.returned} returned` },
    { icon: <Percent size={18} aria-hidden="true" />, value: pct(rate(t.delivered, t.failed)), note: attempted === 0 ? 'No attempts' : `of ${attempted.toLocaleString('en-PK')} attempts` },
    { icon: <Banknote size={18} aria-hidden="true" />, value: formatPkr(t.codCollectedPkr), note: 'Cash on delivery' },
    { icon: <Timer size={18} aria-hidden="true" />, value: minutes(t.avgDeliveryMinutes), note: 'Pickup to delivery' },
  ]
}

const KPI_LABELS = ['Delivered', 'Failed', 'Success rate', 'COD collected', 'Avg delivery time']

function KpiStrip({ report }: { report: DailyReport | undefined }) {
  const cells: (Kpi | null)[] = report ? kpis(report) : KPI_LABELS.map(() => null)
  return (
    <section className={dash.kpis} aria-label="Key numbers">
      {cells.map((c, i) => (
        <div key={KPI_LABELS[i]} className={`${dash.kpi} ${dash.kpiEnter}`} style={{ '--i': i } as CSSProperties}>
          <span className={dash.kpiIcon}>{c ? c.icon : <Skeleton className="size-full" />}</span>
          <div className={dash.kpiText}>
            <span className={dash.kpiLabel}>{KPI_LABELS[i]}</span>
            {c ? (
              <>
                <span className={dash.kpiValue}>{c.value}</span>
                <span className={dash.kpiDelta}>{c.note}</span>
              </>
            ) : (
              <>
                <Skeleton className="my-1 h-7 w-16" />
                <Skeleton className="h-3 w-24" />
              </>
            )}
          </div>
        </div>
      ))}
    </section>
  )
}

// ---- riders table ----

type SortKey = 'name' | 'delivered' | 'failed' | 'rate' | 'cod' | 'avg'
type Dir = 'asc' | 'desc'

const COLUMNS: { key: SortKey; label: string; num?: boolean; firstDir: Dir }[] = [
  { key: 'name', label: 'Rider', firstDir: 'asc' },
  { key: 'delivered', label: 'Delivered', num: true, firstDir: 'desc' },
  { key: 'failed', label: 'Failed', num: true, firstDir: 'desc' },
  { key: 'rate', label: 'Success rate', num: true, firstDir: 'desc' },
  { key: 'cod', label: 'COD', num: true, firstDir: 'desc' },
  { key: 'avg', label: 'Avg time', num: true, firstDir: 'asc' },
]

function sortValue(r: DailyRider, key: SortKey): string | number | null {
  switch (key) {
    case 'name': return r.name.toLowerCase()
    case 'delivered': return r.delivered
    case 'failed': return r.failed
    case 'rate': return rate(r.delivered, r.failed)
    case 'cod': return r.codCollectedPkr
    case 'avg': return r.avgDeliveryMinutes
  }
}

function sortRiders(list: DailyRider[], key: SortKey, dir: Dir): DailyRider[] {
  const sign = dir === 'asc' ? 1 : -1
  return [...list].sort((a, b) => {
    const x = sortValue(a, key)
    const y = sortValue(b, key)
    if (x === null && y === null) return a.name.localeCompare(b.name)
    if (x === null) return 1 // empty values always last
    if (y === null) return -1
    const c = typeof x === 'string' ? x.localeCompare(y as string) : x - (y as number)
    return c * sign || a.name.localeCompare(b.name)
  })
}

function RidersTable({ riders }: { riders: DailyRider[] }) {
  const [sort, setSort] = useState<{ key: SortKey; dir: Dir }>({ key: 'delivered', dir: 'desc' })
  const rows = useMemo(() => sortRiders(riders, sort.key, sort.dir), [riders, sort])
  const toggle = (key: SortKey, firstDir: Dir) =>
    setSort((s) => (s.key === key ? { key, dir: s.dir === 'asc' ? 'desc' : 'asc' } : { key, dir: firstDir }))

  if (riders.length === 0) return <EmptyState title="No riders yet" description="Active riders appear here once an admin adds them." />
  return (
    <div className={styles.tableWrap}>
      <table className={styles.table}>
        <thead>
          <tr>
            {COLUMNS.map((c) => {
              const on = sort.key === c.key
              return (
                <th key={c.key} scope="col" className={c.num ? styles.num : undefined} aria-sort={on ? (sort.dir === 'asc' ? 'ascending' : 'descending') : 'none'}>
                  <button type="button" className={styles.sortBtn} onClick={() => toggle(c.key, c.firstDir)}>
                    {c.label}
                    <span className={styles.arrow} aria-hidden="true">{on ? (sort.dir === 'asc' ? '↑' : '↓') : ''}</span>
                  </button>
                </th>
              )
            })}
          </tr>
        </thead>
        <tbody>
          {rows.map((r) => {
            const idle = r.delivered + r.failed === 0
            return (
              <tr key={r.riderId} className={idle ? styles.idle : undefined}>
                <th scope="row" className={styles.riderCell}>
                  <RiderAvatar riderId={r.riderId} hasPhoto={r.hasPhoto} name={r.name} size={32} />
                  <span className={styles.riderText}>
                    <Link to={`/riders/${encodeURIComponent(r.riderId)}`} className={styles.riderLink} onPointerEnter={prefetchRiderDetail} onFocus={prefetchRiderDetail}>
                      <Truncate text={r.name}>{r.name}</Truncate>
                    </Link>
                    {r.activeNow > 0 && <span className={styles.sub}>{r.activeNow} on the road</span>}
                  </span>
                </th>
                <td className={styles.num}>{r.delivered}</td>
                <td className={styles.num}>{r.failed}</td>
                <td className={styles.num}>{pct(rate(r.delivered, r.failed))}</td>
                <td className={styles.num}>{r.codCollectedPkr > 0 ? formatPkr(r.codCollectedPkr) : '-'}</td>
                <td className={styles.num}>{minutes(r.avgDeliveryMinutes)}</td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}

// ---- failure reasons ----

function FailureReasons({ items }: { items: DailyReport['failureReasons'] }) {
  const total = items.reduce((n, x) => n + x.count, 0)
  if (total === 0) return <p className={styles.quiet}>No failed deliveries on this day.</p>
  const max = Math.max(...items.map((x) => x.count))
  return (
    <ul className={styles.reasons}>
      {items.map((x) => (
        <li key={x.reason} className={styles.reason}>
          <div className={styles.reasonHead}>
            <span className={styles.reasonName}>{x.reason}</span>
            <span className={styles.reasonCount}>
              {x.count} <span className={styles.reasonPct}>{Math.round((x.count / total) * 100)}%</span>
            </span>
          </div>
          <div className={styles.track} aria-hidden="true">
            <div className={styles.fill} style={{ width: `${(x.count / max) * 100}%` }} />
          </div>
        </li>
      ))}
    </ul>
  )
}

// ---- deliveries by hour ----

function ByHour({ counts }: { counts: number[] }) {
  const max = Math.max(1, ...counts)
  const total = counts.reduce((n, x) => n + x, 0)
  const peak = counts.indexOf(Math.max(...counts))
  if (total === 0) return <p className={styles.quiet}>No deliveries on this day.</p>
  return (
    <div>
      <p className={styles.quiet}>
        Busiest hour {hourLabel(peak)} with {counts[peak]} {counts[peak] === 1 ? 'delivery' : 'deliveries'}.
      </p>
      <div className={styles.hours} aria-hidden="true">
        {counts.map((n, h) => (
          <div key={h} className={styles.hourCol} title={`${hourLabel(h)}: ${n} ${n === 1 ? 'delivery' : 'deliveries'}`}>
            <span className={styles.hourVal}>{h === peak ? n : ''}</span>
            <div className={`${styles.bar} ${h === peak ? styles.barPeak : ''}`} style={{ height: `${n === 0 ? 0 : Math.max(4, (n / max) * 100)}%` }} />
          </div>
        ))}
      </div>
      <div className={styles.hourAxis} aria-hidden="true">
        {[0, 6, 12, 18].map((h) => (
          <span key={h} style={{ gridColumn: `${h + 1} / span 6` }}>{hourLabel(h)}</span>
        ))}
      </div>
      <table className="visually-hidden">
        <caption>Deliveries by hour of day, Karachi time</caption>
        <thead>
          <tr><th scope="col">Hour</th><th scope="col">Deliveries</th></tr>
        </thead>
        <tbody>
          {counts.map((n, h) => (
            <tr key={h}><th scope="row">{hourLabel(h)}</th><td>{n}</td></tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

// ---- by area ----

function ByArea({ items }: { items: DailyReport['byArea'] }) {
  if (items.length === 0) return <p className={styles.quiet}>No deliveries or failures on this day.</p>
  return (
    <div className={styles.tableWrap}>
      <table className={`${styles.table} ${styles.compact}`}>
        <thead>
          <tr>
            <th scope="col">Area</th>
            <th scope="col" className={styles.num}>Delivered</th>
            <th scope="col" className={styles.num}>Failed</th>
            <th scope="col" className={styles.num}>Success rate</th>
          </tr>
        </thead>
        <tbody>
          {items.map((a) => (
            <tr key={a.area}>
              <th scope="row"><Truncate text={a.area}>{a.area}</Truncate></th>
              <td className={styles.num}>{a.delivered}</td>
              <td className={styles.num}>{a.failed}</td>
              <td className={styles.num}>{pct(rate(a.delivered, a.failed))}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}

// ---- page ----

const enter = (i: number): CSSProperties => ({ '--i': i }) as CSSProperties

function Loading() {
  return (
    <div className={styles.skels} aria-busy="true" aria-label="Loading report">
      {Array.from({ length: 5 }, (_, i) => (
        <Skeleton key={i} className="h-10" />
      ))}
    </div>
  )
}

export default function ReportsPage() {
  const [params, setParams] = useSearchParams()
  const today = todayPkt()
  const raw = params.get('date')
  const date = raw && PKT_DATE.test(raw) && raw <= today ? raw : today
  const isToday = date === today
  // One authenticated socket per page; status changes invalidate today's report (realtime/useLiveEvents.ts).
  useLiveEvents()
  const q = useDailyReport(date, isToday)

  const go = (d: string) => {
    if (!PKT_DATE.test(d) || d > today) return
    setParams(d === today ? {} : { date: d }, { replace: true })
  }

  const report = q.data
  const t = report?.totals
  const quiet = !!t && t.booked + t.delivered + t.failed + t.cancelled + t.returned === 0

  return (
    <AppShell
      title="Daily report"
      actions={
        <Button variant="secondary" onClick={() => window.print()} className={styles.noPrint}>
          <Printer size={16} aria-hidden="true" />
          Print / Save PDF
        </Button>
      }
    >
      <div className={styles.page}>
        <div className={`${styles.toolbar} ${styles.noPrint}`}>
          <div className={styles.dateBar} role="group" aria-label="Report date">
            <Button variant="secondary" size="icon" aria-label="Previous day" onClick={() => go(addDays(date, -1))}>
              <ChevronLeft aria-hidden="true" />
            </Button>
            <label className={styles.dateField}>
              <span className="visually-hidden">Report date</span>
              <CalendarDays size={16} aria-hidden="true" />
              <Input type="date" value={date} max={today} onChange={(e) => go(e.target.value)} className={styles.dateInput} />
            </label>
            <Button variant="secondary" size="icon" aria-label="Next day" disabled={isToday} onClick={() => go(addDays(date, 1))}>
              <ChevronRight aria-hidden="true" />
            </Button>
            <Button variant="secondary" disabled={isToday} onClick={() => go(today)}>
              Today
            </Button>
          </div>
          <p className={styles.longDate} aria-live="polite">{longDate(date)}</p>
        </div>
        <p className={styles.printOnly}>Raasta daily report: {longDate(date)} (Karachi time)</p>

        {q.isError && !report ? (
          <div className={styles.error} role="alert">
            <p>{q.error.message}</p>
            <Button variant="secondary" size="sm" onClick={() => void q.refetch()}>
              Try again
            </Button>
          </div>
        ) : quiet ? (
          <Panel className="enter-rise">
            <EmptyState
              title={isToday ? 'No activity yet today' : `No activity on ${longDate(date)}`}
              description={isToday ? 'Deliveries and failures show up here as they happen.' : 'Nothing was booked, delivered or failed on this day. Try another date.'}
            />
          </Panel>
        ) : (
          <>
            <KpiStrip report={report} />
            <Panel title="Riders" flush className="enter-rise" style={enter(1)}>
              {report ? <RidersTable riders={report.perRider} /> : <Loading />}
            </Panel>
            <div className={styles.pair}>
              <Panel title="Why deliveries failed" className="enter-rise" style={enter(2)}>
                {report ? <FailureReasons items={report.failureReasons} /> : <Loading />}
              </Panel>
              <Panel title="Deliveries by hour" className="enter-rise" style={enter(3)}>
                {report ? <ByHour counts={report.byHour} /> : <Loading />}
              </Panel>
            </div>
            <Panel title="By area" flush className="enter-rise" style={enter(4)}>
              {report ? <ByArea items={report.byArea} /> : <Loading />}
            </Panel>
          </>
        )}
      </div>
    </AppShell>
  )
}
