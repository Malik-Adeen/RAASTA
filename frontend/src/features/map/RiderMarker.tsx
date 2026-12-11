import { AdvancedMarker, AdvancedMarkerAnchorPoint, useMap } from '@vis.gl/react-google-maps'
import { useLayoutEffect, useRef, useState, type CSSProperties } from 'react'
import { Link } from 'react-router-dom'
import type { LiveRider, RiderTask } from '../../api/types'
import { relativeTime } from '../admin/relativeTime'
import AreaChips from '../areas/AreaChips'
import { RiderAvatar } from '../photos'
import { statusLabel } from '../../ui'
import styles from './RiderMarker.module.css'
import { STATUS_LABEL, lastSeen, liveStatus, riderPoint } from './riderState'
import type { RiderFix } from './types'

interface Props {
  rider: LiveRider
  fix?: RiderFix
  now: number
  dim: boolean
}

function Task({ t, label }: { t: RiderTask; label?: string }) {
  return (
    <li>
      <Link to={`/dispatch/orders?order=${encodeURIComponent(t.orderId)}`} className={styles.task}>
        <span className={styles.taskId}>{t.trackingId}</span>
        <span className={styles.taskMeta}>
          {label ?? statusLabel(t.status)} · {t.dropArea}
        </span>
      </Link>
    </li>
  )
}

/**
 * Droplet pin whose head is the rider's round photo. Hover, keyboard focus or a tap expands it into a
 * card (name, vehicle, areas, status, tasks). The open pin is raised above the others.
 */
export default function RiderMarker({ rider, fix, now, dim }: Props) {
  const [hover, setHover] = useState(false)
  const [focus, setFocus] = useState(false)
  const [pinned, setPinned] = useState(false)
  const [place, setPlace] = useState<{ dx: number; below: boolean }>({ dx: 0, below: false })
  const pinRef = useRef<HTMLButtonElement>(null)
  const cardRef = useRef<HTMLDivElement>(null)
  const map = useMap()
  const open = hover || focus || pinned

  // Keep the whole card inside the map: shift it sideways, flip it under the pin when there is no
  // room above, and pan the map only when it fits neither way.
  useLayoutEffect(() => {
    if (!open) return
    const pinEl = pinRef.current
    const card = cardRef.current
    const frame = pinEl?.closest('.gm-style') ?? pinEl?.closest('[aria-label="Map"]')
    if (!pinEl || !card || !frame) return
    const m = frame.getBoundingClientRect()
    const p = pinEl.getBoundingClientRect()
    const w = card.offsetWidth
    const h = card.offsetHeight + 14
    const gap = 8
    const left = p.left + p.width / 2 - w / 2
    let dx = 0
    if (left < m.left + gap) dx = m.left + gap - left
    else if (left + w > m.right - gap) dx = m.right - gap - (left + w)
    const above = p.top - m.top - gap
    const under = m.bottom - p.bottom - gap
    const below = above < h && under > above
    setPlace((prev) => (prev.dx === dx && prev.below === below ? prev : { dx, below }))
    const room = below ? under : above
    if (room < h && map) map.panBy(0, below ? h - room : -(h - room))
  }, [open, map])

  const pos = riderPoint(rider, fix)
  if (!pos) return null
  const status = liveStatus(rider, fix, now)
  const seen = lastSeen(rider, fix)
  return (
    <AdvancedMarker
      position={pos}
      anchorPoint={AdvancedMarkerAnchorPoint.BOTTOM}
      zIndex={open ? 1000 : status === 'offline' ? 1 : 10}
      title={`${rider.name}, ${STATUS_LABEL[status]}`}
      // Without clickable Google sets pointer-events: none on the marker,
      // so hover and click on the pin and card never reach React.
      clickable
    >
      <div
        className={`${styles.wrap} ${styles[status]} ${dim ? styles.dim : ''} ${open ? styles.open : ''} ${place.below ? styles.below : ''}`}
        style={{ '--dx': `${place.dx}px` } as CSSProperties}
        onMouseEnter={() => setHover(true)}
        onMouseLeave={() => {
          setHover(false)
          setPinned(false)
        }}
        onFocus={() => setFocus(true)}
        onBlur={(e) => {
          if (!e.currentTarget.contains(e.relatedTarget)) setFocus(false)
        }}
        onKeyDown={(e) => {
          if (e.key === 'Escape') {
            setPinned(false)
            setHover(false)
            setFocus(false)
            ;(document.activeElement as HTMLElement | null)?.blur()
          }
        }}
      >
        <div ref={cardRef} className={styles.card} role="group" aria-label={`${rider.name}, ${STATUS_LABEL[status]}`} aria-hidden={!open}>
          <div className={styles.head}>
            <RiderAvatar riderId={rider.id} hasPhoto={rider.hasPhoto} name={rider.name} size={48} />
            <div className={styles.who}>
              <Link to={`/riders/${encodeURIComponent(rider.id)}`} className={styles.name}>
                {rider.name}
              </Link>
              <span className={styles.sub}>
                {rider.vehicle === 'van' ? 'Van' : 'Bike'} · {relativeTime(seen, now)}
              </span>
            </div>
            <span className={`${styles.status} ${styles[`s_${status}`]}`}>{STATUS_LABEL[status]}</span>
          </div>
          <AreaChips areas={rider.areas} home={rider.zone} max={5} />
          <div className={styles.tasks}>
            <h3 className={styles.tasksTitle}>Current task</h3>
            {rider.currentTask ? (
              <ul className={styles.taskList}>
                <Task t={rider.currentTask} />
              </ul>
            ) : (
              <p className={styles.none}>None</p>
            )}
            {rider.assignedTasks.length > 0 && (
              <>
                <h3 className={styles.tasksTitle}>Assigned, not picked up</h3>
                <ul className={styles.taskList}>
                  {rider.assignedTasks.map((t) => (
                    <Task key={t.orderId} t={t} label="Assigned" />
                  ))}
                </ul>
              </>
            )}
          </div>
        </div>
        <button
          ref={pinRef}
          type="button"
          className={styles.pin}
          aria-expanded={open}
          aria-label={`${rider.name}, ${STATUS_LABEL[status]}. Show details`}
          onClick={() => setPinned((p) => !p)}
        >
          <span className={styles.drop}>
            <span className={styles.dropInner}>
              <RiderAvatar riderId={rider.id} hasPhoto={rider.hasPhoto} name={rider.name} size={34} />
            </span>
          </span>
        </button>
      </div>
    </AdvancedMarker>
  )
}
