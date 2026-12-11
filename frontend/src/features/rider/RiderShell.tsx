import { Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { Link, Outlet, useLocation } from 'react-router-dom'
import { toast } from 'sonner'
import { ClipboardList, CloudOff, History, UploadCloud, UserRound, type LucideIcon } from 'lucide-react'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '../../api/client'
import { useMyProfile, useMyTasks } from '../../api/queries'
import type { Order, WsMessage } from '../../api/types'
import { prefetchPath, prefetchRiderTabs } from '../../app/pages'
import { ThemeCycleButton } from '../../app/ThemeToggle'
import { useAuth } from '../../auth/AuthContext'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { RiderAvatar, useOfflineQueue } from '../photos'
import { RiderContext, type RiderApp } from './RiderContext'
import { sortTasks } from './taskUtils'
import { readShareSetting, useLocationSharing, writeShareSetting } from './useLocationSharing'
import styles from './rider.module.css'

const LOCATION_PRIORITY = ['out_for_delivery', 'in_transit', 'picked_up'] as const

interface Tab {
  to: string
  label: string
  icon: LucideIcon
}
const TABS: Tab[] = [
  { to: '/rider', label: 'Tasks', icon: ClipboardList },
  { to: '/rider/history', label: 'History', icon: History },
  { to: '/rider/profile', label: 'Profile', icon: UserRound },
]

/** Warm the other tab chunks once the browser is idle (setTimeout where requestIdleCallback is missing). */
function useIdlePrefetch() {
  useEffect(() => {
    const ric = (window as unknown as { requestIdleCallback?: (cb: () => void, o?: { timeout: number }) => number }).requestIdleCallback
    if (ric) {
      const id = ric(prefetchRiderTabs, { timeout: 3000 })
      return () => (window as unknown as { cancelIdleCallback?: (n: number) => void }).cancelIdleCallback?.(id)
    }
    const t = window.setTimeout(prefetchRiderTabs, 1200)
    return () => window.clearTimeout(t)
  }, [])
}

function PageSkeleton() {
  return (
    <div className={styles.skeletonPage} aria-busy="true" aria-label="Loading page">
      <Skeleton className="h-8 w-40" />
      <Skeleton className="h-[84px] rounded-[var(--radius-panel)]" />
      <Skeleton className="h-[132px] rounded-[var(--radius-panel)]" />
      <Skeleton className="h-[132px] rounded-[var(--radius-panel)]" />
    </div>
  )
}

/**
 * Layout route of the rider app. It stays mounted while the rider switches tabs, so the task query, the
 * live socket and GPS sharing run once and a tab switch only swaps the page below.
 */
export default function RiderShell() {
  const { user } = useAuth()
  const tasksQ = useMyTasks()
  const profileQ = useMyProfile()
  const { pathname } = useLocation()
  const [share, setShareState] = useState(readShareSetting)
  const tasksRef = useRef<Order[]>([])

  const tasks = useMemo(() => sortTasks(tasksQ.data ?? []), [tasksQ.data])
  useEffect(() => {
    tasksRef.current = tasks
  })
  useIdlePrefetch()
  const queue = useOfflineQueue()

  const onMessage = useCallback(
    (msg: WsMessage) => {
      if (msg.type !== 'order.assigned' || msg.payload.riderId !== user?.id) return
      const known = tasksRef.current.find((t) => t.id === msg.payload.orderId)
      toast.info(`New task: ${known?.trackingId ?? 'check your list'}`)
    },
    [user?.id],
  )
  const live = useLiveEvents({ onMessage })

  const locationTask = useMemo(
    () => LOCATION_PRIORITY.map((s) => tasks.find((t) => t.status === s)).find(Boolean),
    [tasks],
  )
  const loc = useLocationSharing(share, tasks.length > 0, locationTask?.id)

  const setShare = useCallback((on: boolean) => {
    setShareState(on)
    writeShareSetting(on)
  }, [])

  const tasksError =
    tasksQ.error instanceof ApiError ? tasksQ.error.message : tasksQ.error ? 'Could not load tasks.' : null
  const refetchTasks = tasksQ.refetch
  const ctx = useMemo<RiderApp>(
    () => ({
      tasks,
      tasksPending: tasksQ.isPending,
      tasksError,
      refetchTasks: () => void refetchTasks(),
      live: live.status,
      share,
      setShare,
      loc,
    }),
    [tasks, tasksQ.isPending, tasksError, refetchTasks, live.status, share, setShare, loc],
  )

  // The task page is a focused flow with its own sticky action bar: no tab bar there.
  const inTask = pathname.startsWith('/rider/task/')
  const activeTab = pathname.startsWith('/rider/history')
    ? '/rider/history'
    : pathname.startsWith('/rider/profile')
      ? '/rider/profile'
      : '/rider'
  const liveLabel = live.status === 'open' ? 'connected' : live.status

  return (
    <div className={styles.shell}>
      <header className={styles.topBar}>
        <div className={styles.topInner}>
          {user && (
            <RiderAvatar riderId={user.id} hasPhoto={profileQ.data?.hasPhoto ?? false} name={user.name} size={36} />
          )}
          <p className={styles.who}>
            <span className={styles.whoName}>{user?.name}</span>
            <span className={styles.liveRow}>
              <span
                className={`${styles.dot} ${styles[live.status]}`}
                role="img"
                aria-label={`Live updates ${liveLabel}`}
              />
              {live.status === 'open' ? 'Live' : live.status === 'connecting' ? 'Connecting' : 'Offline'}
            </span>
          </p>
          {!queue.online && (
            <span className={styles.offlinePill}>
              <CloudOff size={13} aria-hidden="true" /> Offline
            </span>
          )}
          {queue.pending > 0 && (
            <button
              type="button"
              className={styles.queueChip}
              onClick={queue.flushNow}
              disabled={!queue.online || queue.flushing}
              aria-label={
                queue.online
                  ? `${queue.pending} ${queue.pending === 1 ? 'photo' : 'photos'} waiting. Upload now`
                  : `${queue.pending} ${queue.pending === 1 ? 'photo' : 'photos'} waiting. Will upload when online`
              }
            >
              <UploadCloud size={14} aria-hidden="true" />
              {queue.flushing ? 'Uploading' : `${queue.pending} ${queue.pending === 1 ? 'photo' : 'photos'} waiting`}
            </button>
          )}
          <ThemeCycleButton />
        </div>
        <p className="visually-hidden" aria-live="polite">
          {!queue.online ? 'You are offline. ' : ''}
          {queue.pending > 0 ? `${queue.pending} ${queue.pending === 1 ? 'photo' : 'photos'} waiting to upload.` : ''}
        </p>
      </header>

      <main className={`${styles.main} ${inTask ? styles.mainTask : ''}`}>
        <RiderContext.Provider value={ctx}>
          <Suspense fallback={<PageSkeleton />}>
            <Outlet />
          </Suspense>
        </RiderContext.Provider>
      </main>

      {!inTask && (
        <nav className={styles.tabBar} aria-label="Rider">
          <div className={styles.tabInner}>
            {TABS.map((t) => {
              const active = t.to === activeTab
              const count = t.to === '/rider' ? tasks.length : 0
              return (
                <Link
                  key={t.to}
                  to={t.to}
                  className={`${styles.tab} ${active ? styles.tabActive : ''}`}
                  aria-current={active ? 'page' : undefined}
                  onPointerEnter={() => prefetchPath(t.to)}
                  onFocus={() => prefetchPath(t.to)}
                >
                  <span className={styles.tabIcon}>
                    <t.icon size={22} aria-hidden="true" />
                    {count > 0 && (
                      <span className={styles.badge} aria-hidden="true">
                        {count > 9 ? '9+' : count}
                      </span>
                    )}
                  </span>
                  <span>{t.label}</span>
                  {count > 0 && <span className="visually-hidden">, {count} active</span>}
                </Link>
              )
            })}
          </div>
        </nav>
      )}
    </div>
  )
}
