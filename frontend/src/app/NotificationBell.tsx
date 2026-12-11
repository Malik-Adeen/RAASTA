import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Bell } from 'lucide-react'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { useMarkAllNotificationsRead, useMarkNotificationRead, useNotifications } from '../api/queries'
import type { NotificationItem } from '../api/types'
import { relativeTime } from '../features/admin/relativeTime'
import { Button, Tip } from '../ui'
import styles from './NotificationBell.module.css'

/**
 * Customer notification bell: icon button with an unread badge that opens a popover list (newest first).
 * Data is the shared ['notifications'] query; live updates are written into it by useLiveEvents.
 */
export default function NotificationBell() {
  const [open, setOpen] = useState(false)
  const navigate = useNavigate()
  const { data, isError, refetch } = useNotifications()
  const markRead = useMarkNotificationRead()
  const markAll = useMarkAllNotificationsRead()
  const items = data?.items ?? []
  const unread = data?.unread ?? 0

  const label = unread > 0 ? `Notifications, ${unread} unread` : 'Notifications'

  const choose = (n: NotificationItem) => {
    if (!n.read) markRead.mutate(n.id)
    setOpen(false)
    navigate(`/track/${encodeURIComponent(n.trackingId)}`)
  }

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <Tip label="Notifications">
        <PopoverTrigger asChild>
          <Button variant="secondary" size="icon" aria-label={label} className={styles.trigger}>
            <Bell aria-hidden="true" />
            {unread > 0 && (
              <span className={styles.badge} aria-hidden="true">
                {unread > 9 ? '9+' : unread}
              </span>
            )}
          </Button>
        </PopoverTrigger>
      </Tip>
      <PopoverContent align="end" collisionPadding={12} className={styles.panel}>
        <div className={styles.head}>
          <h2 className={styles.heading}>Notifications</h2>
          <Button variant="ghost" size="sm" disabled={unread === 0} onClick={() => markAll.mutate()}>
            Mark all as read
          </Button>
        </div>
        {isError ? (
          <div className={styles.empty} role="alert">
            Could not load notifications.{' '}
            <button type="button" className={styles.retry} onClick={() => void refetch()}>
              Retry
            </button>
          </div>
        ) : items.length === 0 ? (
          <p className={styles.empty}>No notifications yet</p>
        ) : (
          <ul className={styles.list}>
            {items.map((n) => (
              <li key={n.id}>
                <button type="button" className={styles.item} onClick={() => choose(n)}>
                  <span className={n.read ? styles.dotRead : styles.dot} aria-hidden="true" />
                  <span className={styles.body}>
                    <span className={n.read ? styles.text : styles.textUnread}>
                      {!n.read && <span className="sr-only">Unread: </span>}
                      {n.text}
                    </span>
                    <time dateTime={n.createdAt} className={styles.time}>
                      {relativeTime(n.createdAt)}
                    </time>
                  </span>
                </button>
              </li>
            ))}
          </ul>
        )}
      </PopoverContent>
    </Popover>
  )
}
