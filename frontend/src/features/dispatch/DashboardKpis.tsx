import type { CSSProperties, ReactNode } from 'react'
import { Skeleton } from '@/components/ui/skeleton'
import type { KpiDelta } from '../../api/types'
import { Button } from '../../ui'
import { useChangeCount, useCountUp } from '../../ui/useCountUp'
import { useKpis } from './dashboardApi'
import styles from './Dashboard.module.css'

const svg = (children: ReactNode) => (
  <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
    {children}
  </svg>
)

const CELLS: { key: keyof KpiDelta; label: string; icon: ReactNode; badWhenUp?: boolean }[] = [
  { key: 'total', label: 'Total orders', icon: svg(<><path d="M21 8 12 3 3 8l9 5 9-5Z" /><path d="M3 8v8l9 5 9-5V8" /><path d="M12 13v8" /></>) },
  { key: 'pending', label: 'Pending', icon: svg(<><circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" /></>), badWhenUp: true },
  { key: 'inTransit', label: 'In transit', icon: svg(<><path d="M3 7h11v9H3z" /><path d="M14 10h4l3 3v3h-7" /><circle cx="7" cy="17.5" r="1.8" /><circle cx="17" cy="17.5" r="1.8" /></>) },
  { key: 'delivered', label: 'Delivered', icon: svg(<><circle cx="12" cy="12" r="9" /><path d="m8 12.5 3 3 5-6" /></>) },
  { key: 'failed', label: 'Failed', icon: svg(<><circle cx="12" cy="12" r="9" /><path d="M12 7.5v5" /><path d="M12 16.2v.1" /></>), badWhenUp: true },
]

function deltaText(d: number): string {
  if (d === 0) return 'Same as yesterday'
  return `${d > 0 ? '+' : '−'}${Math.abs(d)} vs yesterday`
}

interface TileProps {
  cell: (typeof CELLS)[number]
  index: number
  value: number | undefined
  delta: number
}

function KpiTile({ cell, index, value, delta }: TileProps) {
  const animated = useCountUp(value ?? 0)
  const changes = useChangeCount(value)
  const tone = delta === 0 ? '' : (delta > 0) === !!cell.badWhenUp ? styles.deltaBad : styles.deltaGood
  const final = (value ?? 0).toLocaleString('en-PK')
  return (
    <div className={`${styles.kpi} ${styles.kpiEnter}`} style={{ '--i': index } as CSSProperties}>
      {changes > 0 && <span key={changes} className={styles.kpiFlash} aria-hidden="true" />}
      <span className={styles.kpiIcon}>{cell.icon}</span>
      <div className={styles.kpiText}>
        <span className={styles.kpiLabel}>{cell.label}</span>
        {value === undefined ? (
          <>
            <Skeleton className="my-1 h-7 w-14" />
            <Skeleton className="h-3 w-24" />
          </>
        ) : (
          <>
            <span className={styles.kpiValue}>
              <span aria-hidden="true">{animated.toLocaleString('en-PK')}</span>
              <span className="visually-hidden">{final}</span>
            </span>
            <span key={changes} className={`${styles.kpiDelta} ${tone} ${changes > 0 ? styles.kpiDeltaIn : ''}`}>
              {deltaText(delta)}
            </span>
          </>
        )}
      </div>
    </div>
  )
}

export default function DashboardKpis() {
  const { data, isError, refetch } = useKpis()

  if (isError) {
    return (
      <div className={styles.kpiError} role="alert">
        Could not load the numbers.{' '}
        <Button variant="secondary" size="sm" onClick={() => void refetch()}>
          Try again
        </Button>
      </div>
    )
  }

  return (
    <section className={styles.kpis} aria-label="Key numbers">
      {CELLS.map((c, i) => (
        <KpiTile key={c.key} cell={c} index={i} value={data?.[c.key]} delta={data?.delta[c.key] ?? 0} />
      ))}
    </section>
  )
}
