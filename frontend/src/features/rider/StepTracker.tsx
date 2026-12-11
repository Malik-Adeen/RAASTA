import { Check } from 'lucide-react'
import type { Status } from '../../api/types'
import { statusLabel } from '../../ui'
import { STEPS, stepIndex } from './taskUtils'
import styles from './task.module.css'

/** Horizontal tracker: Assigned, Picked up, In transit, Out for delivery, Delivered. */
export default function StepTracker({ status }: { status: Status }) {
  const cur = stepIndex(status)
  const finished = status === 'delivered'
  const bad = status === 'failed' || status === 'rescheduled' || status === 'returned_to_sender'
  return (
    <ol className={styles.tracker} aria-label="Delivery progress">
      {STEPS.map((s, i) => {
        const done = finished ? true : i < cur
        const current = !finished && i === cur
        const label = bad && i === STEPS.length - 1 ? statusLabel(status) : s.label
        return (
          <li
            key={s.status}
            className={`${styles.step} ${done ? styles.done : ''} ${current ? styles.current : ''}`}
            aria-current={current ? 'step' : undefined}
          >
            <span className={styles.stepDot} aria-hidden="true">
              {done ? <Check size={14} strokeWidth={3} /> : i + 1}
            </span>
            <span className={styles.stepLabel}>{label}</span>
            <span className="visually-hidden">{done ? ', done' : current ? ', current step' : ''}</span>
          </li>
        )
      })}
    </ol>
  )
}
