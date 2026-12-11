import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { useLiveRiders, useRiders } from '../../api/queries'
import type { RiderTask } from '../../api/types'
import AppShell from '../../app/AppShell'
import { useAuth } from '../../auth/AuthContext'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { Button, EmptyState, LinkButton, Panel, RelativeTime, statusLabel } from '../../ui'
import AreaChips from '../areas/AreaChips'
import EditAreasDialog from '../areas/EditAreasDialog'
import { liveStatus, STATUS_LABEL } from '../map/riderState'
import { RiderAvatar } from '../photos'
import { relativeTime } from './relativeTime'
import styles from './riderDetail.module.css'

function TaskRow({ t, label }: { t: RiderTask; label?: string }) {
  return (
    <li>
      <Link to={`/dispatch/orders?order=${encodeURIComponent(t.orderId)}`} className={styles.task}>
        <span className={styles.taskId}>{t.trackingId}</span>
        <span className={styles.taskMeta}>
          {label ?? statusLabel(t.status)} · to {t.dropArea}
        </span>
      </Link>
    </li>
  )
}

/** One rider: photo, contact, status, areas and tasks. Reached from the riders table, the Areas page and map pins. */
export default function RiderDetailPage() {
  const { id = '' } = useParams()
  const { user } = useAuth()
  const isAdmin = user?.role === 'admin'
  const riders = useRiders()
  const live = useLiveRiders()
  const [editing, setEditing] = useState(false)
  const [now, setNow] = useState(() => Date.now())

  useLiveEvents()
  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 30_000)
    return () => clearInterval(t)
  }, [])

  const rider = riders.data?.find((r) => r.id === id)
  const liveRider = live.data?.find((r) => r.id === id)

  if (riders.isPending) {
    return (
      <AppShell title="Rider" back={{ to: '/riders', label: 'All riders' }}>
        <div aria-busy="true" aria-label="Loading rider" className="flex flex-col gap-4">
          <Skeleton className="h-[168px] rounded-[var(--radius-panel)]" />
          <div className={styles.grid}>
            <Skeleton className="h-[140px] rounded-[var(--radius-panel)]" />
            <Skeleton className="h-[140px] rounded-[var(--radius-panel)]" />
          </div>
        </div>
      </AppShell>
    )
  }
  if (!rider) {
    return (
      <AppShell title="Rider not found" back={{ to: '/riders', label: 'All riders' }}>
        <EmptyState
          title="Rider not found"
          description="This rider may have been removed."
          action={<LinkButton to="/riders" variant="secondary" size="sm">Back to riders</LinkButton>}
        />
      </AppShell>
    )
  }

  const status = !rider.active ? null : liveRider ? liveStatus(liveRider, undefined, now) : null
  const assigned = liveRider?.assignedTasks ?? []

  return (
    <AppShell title={rider.name} back={{ to: '/riders', label: 'All riders' }}>
      <section className={styles.hero}>
        <RiderAvatar riderId={rider.id} hasPhoto={rider.hasPhoto} name={rider.name} size={112} zoomable />
        <div className={styles.heroText}>
          <h2 className={styles.name}>{rider.name}</h2>
          <p className={styles.sub}>
            {rider.vehicle === 'van' ? 'Van' : 'Bike'} · home area {rider.zone || '-'}
          </p>
          <div className={styles.badges}>
            {!rider.active ? (
              <Badge variant="neutral">Inactive</Badge>
            ) : status ? (
              <Badge variant={status === 'free' ? 'success' : status === 'busy' ? 'busy' : 'neutral'}>{STATUS_LABEL[status]}</Badge>
            ) : null}
            <span className={styles.seen}>
              Last seen <RelativeTime iso={rider.lastSeenAt} text={relativeTime(rider.lastSeenAt, now)} />
            </span>
          </div>
        </div>
        <dl className={styles.facts}>
          <div>
            <dt>Phone</dt>
            <dd>{rider.phone ? <a href={`tel:${rider.phone}`}>{rider.phone}</a> : '-'}</dd>
          </div>
          <div>
            <dt>Active parcels</dt>
            <dd>{rider.load}</dd>
          </div>
          <div>
            <dt>Areas</dt>
            <dd>{rider.areas.length}</dd>
          </div>
        </dl>
      </section>

      <div className={styles.grid}>
        <Panel
          title="Areas"
          actions={
            isAdmin ? (
              <Button variant="secondary" size="sm" onClick={() => setEditing(true)}>
                Edit areas
              </Button>
            ) : undefined
          }
        >
          <AreaChips areas={rider.areas} home={rider.zone} />
          <p className={styles.hint}>
            Zone auto-assign gives this rider orders whose drop-off is in one of these areas.{' '}
            <Link to="/areas">See coverage</Link>
          </p>
        </Panel>

        <Panel title="Tasks">
          {live.isPending ? (
            <div aria-busy="true" aria-label="Loading tasks" className="flex flex-col gap-2">
              <Skeleton className="h-12" />
              <Skeleton className="h-12" />
            </div>
          ) : (
            <>
              <h3 className={styles.tasksTitle}>Current task</h3>
              {liveRider?.currentTask ? (
                <ul className={`${styles.taskList} stagger`}>
                  <TaskRow t={liveRider.currentTask} />
                </ul>
              ) : (
                <p className={styles.none}>None</p>
              )}
              <h3 className={styles.tasksTitle}>Assigned, not picked up</h3>
              {assigned.length > 0 ? (
                <ul className={`${styles.taskList} stagger`}>
                  {assigned.map((t) => (
                    <TaskRow key={t.orderId} t={t} label="Assigned" />
                  ))}
                </ul>
              ) : (
                <p className={styles.none}>None</p>
              )}
            </>
          )}
        </Panel>
      </div>

      {editing && (
        <EditAreasDialog rider={rider} onClose={() => setEditing(false)} onSaved={() => setEditing(false)} />
      )}
    </AppShell>
  )
}
