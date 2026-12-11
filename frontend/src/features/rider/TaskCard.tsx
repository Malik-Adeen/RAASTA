import { Link } from 'react-router-dom'
import { ArrowRight, Navigation, Phone } from 'lucide-react'
import { Button as UiButton } from '@/components/ui/button'
import type { Order } from '../../api/types'
import { prefetchRiderTask } from '../../app/pages'
import { StatusPill } from '../../ui'
import { formatPkr } from '../../ui/format'
import { navigateUrl, nextHint, SERVICE_LABEL, stopArea } from './taskUtils'
import { prefetchTaskOrder } from './useTaskOrder'
import styles from './rider.module.css'

/** One task on the list: the info is a link to the task page; Call and Navigate are separate buttons beside it. */
export default function TaskCard({ order: t, index }: { order: Order; index: number }) {
  const atPickup = t.status === 'assigned'
  const contact = atPickup ? t.sender : t.recipient
  const warm = () => {
    prefetchRiderTask()
    prefetchTaskOrder(t.id)
  }
  return (
    <li className={styles.cardItem} style={{ '--i': index } as React.CSSProperties}>
      <Link
        to={`/rider/task/${t.id}`}
        className={styles.card}
        onPointerEnter={warm}
        onPointerDown={warm}
        onFocus={warm}
      >
        <span className={styles.cardTop}>
          <span className={styles.tracking}>{t.trackingId}</span>
          <StatusPill status={t.status} />
        </span>
        <span className={styles.route}>
          <span>{stopArea(t.pickup, t.zone)}</span>
          <ArrowRight size={14} aria-label="to" className={styles.arrow} />
          <span>{stopArea(t.drop)}</span>
        </span>
        <span className={styles.meta}>
          {atPickup ? `Collect from ${t.sender.name}` : `Deliver to ${t.recipient.name}`} · {SERVICE_LABEL[t.serviceType]}
          {t.paymentType === 'cod' && ` · COD ${formatPkr(t.pricePkr)}`}
        </span>
        <span className={styles.next}>
          Next: <strong>{nextHint(t)}</strong>
        </span>
      </Link>
      <div className={styles.cardActions}>
        {contact.phone ? (
          <UiButton asChild variant="secondary" size="lg" className={styles.actBtn}>
            <a href={`tel:${contact.phone}`}>
              <Phone aria-hidden="true" />
              Call {atPickup ? 'sender' : 'recipient'}
            </a>
          </UiButton>
        ) : (
          <span />
        )}
        <UiButton asChild variant="secondary" size="lg" className={styles.actBtn}>
          <a href={navigateUrl(t)} target="_blank" rel="noopener noreferrer">
            <Navigation aria-hidden="true" />
            Navigate
            <span className="visually-hidden"> (opens Google Maps)</span>
          </a>
        </UiButton>
      </div>
    </li>
  )
}
