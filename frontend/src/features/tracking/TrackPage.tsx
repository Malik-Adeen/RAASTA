import { Suspense, useEffect, useState, type CSSProperties } from 'react'
import { Link, useParams } from 'react-router-dom'
import { Badge } from '@/components/ui/badge'
import { Skeleton } from '@/components/ui/skeleton'
import { ApiError } from '../../api/client'
import { useTrack } from '../../api/queries'
import type { Point, TrackView } from '../../api/types'
import { HOME } from '../../app/home'
import { ThemeCycleButton } from '../../app/ThemeToggle'
import { useAuth } from '../../auth/AuthContext'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { LinkButton, Panel, Spinner, StatusPill, usePageTitle } from '../../ui'
import { RouteMap } from '../map'
import { ParcelPhotos, TrackRiderAvatar } from '../photos'
import ShareBar from './ShareBar'
import TrackSearch from './TrackSearch'
import styles from './tracking.module.css'
import {
  deliveredAt,
  fmtDateTime,
  fmtTime,
  HAPPY_PATH,
  HERO_NOTE,
  HERO_TITLE,
  inMinutes,
  isTerminal,
  normaliseTrackingId,
  stepReached,
  timelineRows,
} from './trackFormat'

const LIVE_WINDOW_MS = 60_000

function Header() {
  const { user } = useAuth()
  return (
    <header className={styles.header}>
      <Link to="/track" className={styles.brand}>
        raasta
      </Link>
      <div className={styles.headerRight}>
        <ThemeCycleButton />
        {user ? (
          <LinkButton to={HOME[user.role]} variant="secondary">
            Go to your home
          </LinkButton>
        ) : (
          <LinkButton to="/login" variant="secondary">
            Sign in
          </LinkButton>
        )}
      </div>
    </header>
  )
}

function Frame({ children }: { children: React.ReactNode }) {
  return (
    <div className={styles.page}>
      <Header />
      {children}
    </div>
  )
}

export default function TrackPage() {
  const { trackingId } = useParams()
  const id = trackingId ? normaliseTrackingId(trackingId) : ''
  usePageTitle(id ? `Parcel ${id}` : 'Track a parcel')

  if (!id) {
    return (
      <Frame>
        <main className={styles.center}>
          <section className={styles.card}>
            <h1 className={styles.cardTitle}>Track a parcel</h1>
            <p className={styles.cardText}>Enter the tracking ID from your booking confirmation.</p>
            <TrackSearch autoFocus />
          </section>
        </main>
      </Frame>
    )
  }
  return <TrackResult key={id} id={id} />
}

function TrackResult({ id }: { id: string }) {
  const q = useTrack(id)
  const [rider, setRider] = useState<{ point: Point; at: number } | null>(null)
  const [now, setNow] = useState(() => Date.now())
  const orderId = q.data?.orderId

  useLiveEvents({
    trackingId: id,
    onMessage: (msg) => {
      if (msg.type !== 'rider.location') return
      const p = msg.payload
      if (p.orderId && orderId && p.orderId !== orderId) return
      setRider({ point: { lat: p.lat, lng: p.lng }, at: Date.now() })
    },
  })

  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 5000)
    return () => clearInterval(t)
  }, [])

  if (q.isPending) {
    return (
      <Frame>
        <main className={styles.body} aria-busy="true" aria-label="Looking up your parcel">
          <Skeleton className="h-[168px] rounded-[var(--radius-panel)]" />
          <div className={styles.grid}>
            <div className={styles.colLeft}>
              <Skeleton className="h-[260px] rounded-[var(--radius-panel)]" />
              <Skeleton className="h-[160px] rounded-[var(--radius-panel)]" />
            </div>
            <div className={styles.colRight}>
              <Skeleton className="h-[340px] rounded-[var(--radius-panel)]" />
            </div>
          </div>
        </main>
      </Frame>
    )
  }

  if (q.isError) {
    const status = q.error instanceof ApiError ? q.error.status : 0
    const rateLimited = status === 429
    return (
      <Frame>
        <main className={styles.center}>
          <section className={styles.card}>
            <h1 className={styles.cardTitle}>
              {status === 404
                ? `We couldn't find ${id}`
                : rateLimited
                  ? 'Too many lookups'
                  : 'Something went wrong'}
            </h1>
            <p className={styles.cardText}>
              {status === 404
                ? 'Check the ID for typos. It looks like PK-26-00123.'
                : rateLimited
                  ? 'Too many lookups, try again in a minute.'
                  : 'We could not load this parcel right now. Please try again shortly.'}
            </p>
            {!rateLimited && <TrackSearch initial={status === 404 ? '' : id} />}
          </section>
        </main>
      </Frame>
    )
  }

  const live = rider !== null && now - rider.at < LIVE_WINDOW_MS
  return (
    <Frame>
      <TrackBody view={q.data} riderPoint={rider?.point ?? null} live={live} now={now} />
    </Frame>
  )
}

function TrackBody({
  view,
  riderPoint,
  live,
  now,
}: {
  view: TrackView
  riderPoint: Point | null
  live: boolean
  now: number
}) {
  const terminal = isTerminal(view.status)
  const delivered = view.status === 'delivered' ? deliveredAt(view.timeline) : null
  const reached = stepReached(view.status, view.timeline)
  const rows = timelineRows(view.timeline)
  const sideNote =
    view.status === 'failed' || view.status === 'rescheduled'
      ? view.status === 'failed'
        ? 'A delivery attempt failed.'
        : 'Delivery was rescheduled.'
      : null
  const showEta = !!view.etaAt && !terminal && view.status !== 'failed' && view.status !== 'rescheduled'

  return (
    <main className={styles.body}>
      <section className={styles.hero} aria-live="polite">
        <div className={styles.heroTop}>
          <p className={styles.heroId}>
            {view.trackingId} · {view.pickupArea} to {view.dropArea}
          </p>
          <StatusPill status={view.status} />
        </div>
        <h1 key={view.status} className={styles.heroTitle}>{HERO_TITLE[view.status]}</h1>
        {showEta && view.etaAt && (
          <p className={styles.heroEta}>
            Arriving around {fmtTime(view.etaAt)}
            {inMinutes(view.etaAt, now) && ` · ${inMinutes(view.etaAt, now)}`}
          </p>
        )}
        {view.status === 'delivered' && (
          <p className={styles.heroEta}>{delivered ? `Delivered on ${fmtDateTime(delivered)}` : 'Delivered'}</p>
        )}
        {HERO_NOTE[view.status] && <p className={styles.heroNote}>{HERO_NOTE[view.status]}</p>}
      </section>

      <div className={styles.grid}>
        <div className={styles.colLeft}>
          <Panel title="Progress">
            <ol className={styles.stepper}>
              {HAPPY_PATH.map((s, i) => {
                const state = i < reached || view.status === 'delivered' ? 'done' : i === reached ? 'current' : 'todo'
                return (
                  <li
                    key={s.status}
                    className={`${styles.step} ${styles[state]}`}
                    style={{ '--i': i } as CSSProperties}
                    aria-current={state === 'current' ? 'step' : undefined}
                  >
                    <span className={styles.stepDot} aria-hidden="true" />
                    <span className={styles.stepLabel}>{s.label}</span>
                    <span className="visually-hidden">
                      {state === 'done' ? ' (done)' : state === 'current' ? ' (current)' : ''}
                    </span>
                  </li>
                )
              })}
            </ol>
            {sideNote && <p className={styles.sideNote}>{sideNote}</p>}
          </Panel>

          <Panel title="Updates">
            {rows.length === 0 ? (
              <p className={styles.muted}>No updates yet.</p>
            ) : (
              <ul className={`${styles.timeline} stagger-fade`}>
                {rows.map((r) => (
                  <li key={r.key} className={styles.tlRow}>
                    <span className={styles.tlText}>{r.text}</span>
                    <time className={styles.tlTime} dateTime={r.at}>
                      {fmtDateTime(r.at)}
                    </time>
                  </li>
                ))}
              </ul>
            )}
          </Panel>

          <Panel title="Share">
            <ShareBar trackingId={view.trackingId} />
          </Panel>
        </div>

        <div className={styles.colRight}>
          <Panel
            title="Route"
            flush
            actions={live ? <Badge variant="success"><span className="size-[7px] rounded-full bg-current" aria-hidden="true" />Live</Badge> : undefined}
          >
            <Suspense fallback={<div className={styles.mapFallback}><Spinner label="Loading map" /></div>}>
              <RouteMap route={view.route} pickup={view.pickup} drop={view.drop} rider={riderPoint} height={340} />
            </Suspense>
          </Panel>

          {view.rider && (
            <Panel title="Your rider">
              <div className={styles.riderCard}>
                <TrackRiderAvatar trackingId={view.trackingId} name={view.rider.name} size={96} shape="soft" />
                <div className={styles.riderText}>
                  <p className={styles.riderName}>{view.rider.name}</p>
                  <p className={styles.riderMeta}>{view.rider.vehicle === 'van' ? 'Van' : 'Bike'}</p>
                  <p className={styles.riderNote}>Check this is the person at your door.</p>
                </div>
              </div>
            </Panel>
          )}

          <Panel title="Your parcel">
            <ParcelPhotos
              photos={view.photos ?? []}
              height={260}
              trackingId={view.trackingId}
            />
          </Panel>
        </div>
      </div>
    </main>
  )
}
