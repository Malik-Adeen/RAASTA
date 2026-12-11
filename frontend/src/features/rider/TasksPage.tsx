import { Skeleton } from '@/components/ui/skeleton'
import { Switch } from '@/components/ui/switch'
import { useMyProfile } from '../../api/queries'
import { Button, EmptyState, usePageTitle } from '../../ui'
import { formatPkr, formatTime } from '../../ui/format'
import { useRiderApp } from './RiderContext'
import TaskCard from './TaskCard'
import { NOW } from './taskUtils'
import styles from './rider.module.css'

function Stat({ label, value, loading }: { label: string; value: string; loading?: boolean }) {
  return (
    <div className={styles.stat}>
      <dd className={styles.statValue}>{loading ? <Skeleton className="h-6 w-12" /> : value}</dd>
      <dt className={styles.statLabel}>{label}</dt>
    </div>
  )
}

export default function TasksPage() {
  usePageTitle('Tasks')
  const { tasks, tasksPending, tasksError, refetchTasks, share, setShare, loc } = useRiderApp()
  const profileQ = useMyProfile()
  const now = tasks.filter((t) => NOW.includes(t.status))
  const pickup = tasks.filter((t) => t.status === 'assigned')
  const cod = tasks.reduce((n, t) => (t.paymentType === 'cod' ? n + t.pricePkr : n), 0)

  return (
    <div className={styles.page}>
      <h1 className={styles.h1}>Tasks</h1>

      <dl className={styles.stats} aria-label="Today">
        <Stat label="Active" value={String(tasks.length)} loading={tasksPending} />
        <Stat label="Delivered today" value={String(profileQ.data?.today.deliveredCount ?? 0)} loading={profileQ.isPending} />
        <Stat label="COD to collect" value={formatPkr(cod)} loading={tasksPending} />
      </dl>

      <section className={styles.share} aria-label="Location sharing">
        <div className={styles.shareRow}>
          <label htmlFor="share-location" className={styles.shareLabel}>
            <span className={styles.shareTitle}>Share my location</span>
            <span className={styles.note}>
              {!share && 'Lets dispatch and customers see where you are.'}
              {share && tasks.length === 0 && 'Sharing starts when you have a task.'}
              {share && tasks.length > 0 && !loc.error && (loc.lastSentAt ? `Last sent ${formatTime(loc.lastSentAt)}` : 'Waiting for your first position.')}
            </span>
          </label>
          <Switch id="share-location" checked={share} onCheckedChange={setShare} />
        </div>
        {share && loc.error && (
          <p className={styles.errorNote} role="alert">
            {loc.error}
          </p>
        )}
      </section>

      {tasksPending && (
        <div className={styles.list} aria-busy="true" aria-label="Loading tasks">
          {[0, 1].map((i) => (
            <Skeleton key={i} className="h-[196px] rounded-[var(--radius-panel)]" />
          ))}
        </div>
      )}
      {tasksError && (
        <div className={styles.errorBox} role="alert">
          {tasksError}{' '}
          <Button size="sm" variant="secondary" onClick={refetchTasks}>
            Retry
          </Button>
        </div>
      )}
      {!tasksPending && !tasksError && tasks.length === 0 && (
        <EmptyState
          title="No tasks right now"
          description="New tasks appear here as soon as dispatch assigns them. Keep location sharing on so dispatch can see you."
        />
      )}

      {now.length > 0 && (
        <section aria-labelledby="grp-now">
          <h2 id="grp-now" className={styles.h2}>
            Now <span className={styles.count}>{now.length}</span>
          </h2>
          <ul className={`${styles.list} stagger`}>
            {now.map((t, i) => (
              <TaskCard key={t.id} order={t} index={i} />
            ))}
          </ul>
        </section>
      )}
      {pickup.length > 0 && (
        <section aria-labelledby="grp-pickup">
          <h2 id="grp-pickup" className={styles.h2}>
            To pick up <span className={styles.count}>{pickup.length}</span>
          </h2>
          <ul className={`${styles.list} stagger`}>
            {pickup.map((t, i) => (
              <TaskCard key={t.id} order={t} index={now.length + i} />
            ))}
          </ul>
        </section>
      )}
    </div>
  )
}
