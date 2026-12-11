import { Suspense, useCallback, useEffect, useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { toast } from 'sonner'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Skeleton } from '@/components/ui/skeleton'
import { useAuth } from '../../auth/AuthContext'
import { useAreas, useLiveRiders, useRiders, useSetRiderAreas } from '../../api/queries'
import type { AreaCoverage, Rider } from '../../api/types'
import AppShell from '../../app/AppShell'
import { useLiveEvents } from '../../realtime/useLiveEvents'
import { Button, EmptyState, Panel, Segmented, SelectBox, Truncate } from '../../ui'
import { AreaMap } from '../map'
import type { AreaMarker, RiderFix } from '../map'
import { RiderAvatar } from '../photos'
import styles from './areas.module.css'

type Mode = 'areas' | 'riders'
const MAX_AVATARS = 4

/** Uncovered with waiting orders first, then other uncovered, then covered; busiest first inside a group. */
function sortAreas(list: AreaCoverage[]): AreaCoverage[] {
  const group = (a: AreaCoverage) => (a.riders.length === 0 ? (a.waitingOrders > 0 ? 0 : 1) : 2)
  return [...list].sort(
    (a, b) =>
      group(a) - group(b) ||
      b.waitingOrders - a.waitingOrders ||
      a.name.localeCompare(b.name, undefined, { numeric: true }),
  )
}

export default function AreasPage() {
  const isAdmin = useAuth().user?.role === 'admin'
  const areas = useAreas()
  const riders = useRiders()
  const live = useLiveRiders()
  const [mode, setMode] = useState<Mode>('areas')
  const [selected, setSelected] = useState<string | null>(null)
  const [fixes, setFixes] = useState<Record<string, RiderFix>>({})
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    const t = setInterval(() => setNow(Date.now()), 30_000)
    return () => clearInterval(t)
  }, [])

  // The dispatcher socket receives every rider.location; keep the newest fix per rider.
  const onMessage = useCallback((msg: import('../../api/types').WsMessage) => {
    if (msg.type !== 'rider.location') return
    const { riderId, lat, lng } = msg.payload
    setFixes((s) => ({ ...s, [riderId]: { point: { lat, lng }, at: Date.now() } }))
  }, [])
  useLiveEvents({ onMessage })

  const sorted = useMemo(() => sortAreas(areas.data ?? []), [areas.data])
  const markers: AreaMarker[] = useMemo(
    () =>
      (areas.data ?? []).map((a) => ({
        name: a.name,
        center: a.center,
        riders: a.riders.length,
        waiting: a.waitingOrders,
      })),
    [areas.data],
  )
  const current = (areas.data ?? []).find((a) => a.name === selected) ?? null
  const highlight = useMemo(() => current?.riders.map((r) => r.id) ?? [], [current])

  const uncovered = (areas.data ?? []).filter((a) => a.riders.length === 0)
  const uncoveredWaiting = uncovered.filter((a) => a.waitingOrders > 0).length

  let table
  if (areas.isPending) {
    table = (
      <div className={styles.skelRows} aria-busy="true" aria-label="Loading areas">
        {Array.from({ length: 6 }, (_, i) => (
          <Skeleton key={i} className="h-11" />
        ))}
      </div>
    )
  } else if (areas.isError) {
    table = (
      <div className={styles.errorBox} role="alert">
        <p>{areas.error.message}</p>
        <Button variant="secondary" size="sm" onClick={() => void areas.refetch()}>
          Retry
        </Button>
      </div>
    )
  } else if (sorted.length === 0) {
    table = <EmptyState title="No areas" description="Areas appear once riders and the area list are set up." />
  } else {
    table = (
      <ScrollArea orientation="horizontal">
        <table className={styles.table}>
          <thead>
            <tr>
              <th scope="col">Area</th>
              <th scope="col">Riders</th>
              <th scope="col" className={styles.num}>
                Waiting
              </th>
              <th scope="col" className={styles.num}>
                Active
              </th>
            </tr>
          </thead>
          <tbody className="stagger-fade">
            {sorted.map((a) => {
              const none = a.riders.length === 0
              const urgent = none && a.waitingOrders > 0
              const pick = () => setSelected((s) => (s === a.name ? null : a.name))
              return (
                <tr
                  key={a.name}
                  className={`${styles.row} ${a.name === selected ? styles.rowOn : ''} ${urgent ? styles.rowUrgent : ''}`}
                  tabIndex={0}
                  aria-selected={a.name === selected}
                  onClick={pick}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' || e.key === ' ') {
                      e.preventDefault()
                      pick()
                    }
                  }}
                >
                  <th scope="row" className={styles.areaName}>
                    <Truncate text={a.name}>{a.name}</Truncate>
                  </th>
                  <td>
                    {none ? (
                      <Badge variant={urgent ? 'danger' : 'warning'}>Uncovered</Badge>
                    ) : (
                      <>
                        <span className={styles.avatars}>
                          {a.riders.slice(0, MAX_AVATARS).map((r) => (
                            <RiderAvatar key={r.id} riderId={r.id} hasPhoto={r.hasPhoto} name={r.name} size={30} />
                          ))}
                        </span>
                        {a.riders.length > MAX_AVATARS && (
                          <span className={styles.more}>+{a.riders.length - MAX_AVATARS}</span>
                        )}
                        <span className="visually-hidden">{a.riders.map((r) => r.name).join(', ')}</span>
                      </>
                    )}
                  </td>
                  <td className={styles.num}>{a.waitingOrders}</td>
                  <td className={styles.num}>{a.activeOrders}</td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </ScrollArea>
    )
  }

  return (
    <AppShell title="Live map & areas">
      <div className={styles.pageHead}>
        <p className={styles.summary}>
          {areas.data
            ? uncovered.length === 0
              ? 'Every area has a rider.'
              : `${uncovered.length} uncovered ${uncovered.length === 1 ? 'area' : 'areas'}${
                  uncoveredWaiting > 0 ? `, ${uncoveredWaiting} with orders waiting` : ''
                }`
            : ' '}
        </p>
      </div>
      <div className={styles.layout}>
        <Panel flush>{table}</Panel>
        <div className={styles.right}>
          <Panel>
            <div className={styles.mapBar}>
              <Segmented
                aria-label="Map layer"
                value={mode}
                onChange={setMode}
                options={[
                  { value: 'areas', label: 'Areas' },
                  { value: 'riders', label: 'Riders' },
                ]}
              />
              {mode === 'riders' && (
                <span className={styles.summary}>
                  {live.data ? `${live.data.length} active ${live.data.length === 1 ? 'rider' : 'riders'}` : ''}
                </span>
              )}
            </div>
            <Suspense fallback={<Skeleton className={styles.mapSkel} />}>
              <AreaMap
                mode={mode}
                areas={markers}
                selected={selected}
                onSelect={(n) => setSelected((s) => (s === n ? null : n))}
                riders={live.data ?? []}
                fixes={fixes}
                highlightRiders={highlight}
                now={now}
              />
            </Suspense>
          </Panel>
          {current && (
            <SelectedArea area={current} riders={riders.data ?? []} canEdit={isAdmin} onClose={() => setSelected(null)} />
          )}
        </div>
      </div>
    </AppShell>
  )
}

function SelectedArea({
  area,
  riders,
  canEdit,
  onClose,
}: {
  area: AreaCoverage
  riders: Rider[]
  canEdit: boolean
  onClose: () => void
}) {
  const save = useSetRiderAreas()
  const [pick, setPick] = useState('')
  const [error, setError] = useState<string | null>(null)
  const byId = new Map(riders.map((r) => [r.id, r]))
  const coveringIds = new Set(area.riders.map((r) => r.id))
  const candidates = riders.filter((r) => r.active && !coveringIds.has(r.id))

  const change = (r: Rider, areas: string[]) => {
    setError(null)
    save.mutate(
      { id: r.id, areas },
      {
        onSuccess: () => toast.success(areas.includes(area.name) ? `${r.name} now covers ${area.name}` : `${r.name} no longer covers ${area.name}`),
        onError: (e) => {
          setError(`${r.name}: ${e.message}`)
          toast.error(`${r.name}: ${e.message}`)
        },
      },
    )
  }

  return (
    <Panel
      title={area.name}
      actions={
        <Button variant="ghost" size="sm" onClick={onClose}>
          Close
        </Button>
      }
    >
      <div className={styles.sel}>
        <p className={styles.selStats}>
          {area.waitingOrders} waiting, {area.activeOrders} active
        </p>
        {area.riders.length === 0 ? (
          <p className={styles.none}>No active rider covers this area.</p>
        ) : (
          <ul className={`${styles.riderList} stagger`}>
            {area.riders.map((ar) => {
              const full = byId.get(ar.id)
              const home = full?.zone === area.name
              return (
                <li key={ar.id} className={styles.riderRow}>
                  <Link to={`/riders/${encodeURIComponent(ar.id)}`} className={styles.riderLink}>
                    <RiderAvatar riderId={ar.id} hasPhoto={ar.hasPhoto} name={ar.name} size={36} />
                    <span className={styles.riderName}>{ar.name}</span>
                  </Link>
                  {home && <span className={styles.homeTag}>home</span>}
                  {canEdit && full && !home && (
                    <Button
                      variant="secondary"
                      size="sm"
                      loading={save.isPending && save.variables?.id === ar.id}
                      onClick={() => change(full, full.areas.filter((x) => x !== area.name))}
                      aria-label={`Remove ${ar.name} from ${area.name}`}
                    >
                      Remove
                    </Button>
                  )}
                </li>
              )
            })}
          </ul>
        )}
        {canEdit && (
          <form
            className={styles.addRow}
            onSubmit={(e) => {
              e.preventDefault()
              const r = byId.get(pick)
              if (!r) return
              change(r, [...r.areas, area.name])
              setPick('')
            }}
          >
            <SelectBox
              className={styles.select}
              aria-label={`Add a rider to ${area.name}`}
              value={pick}
              onChange={setPick}
              placeholder={candidates.length ? 'Add a rider' : 'No other active riders'}
              disabled={candidates.length === 0}
              options={candidates.map((r) => ({ value: r.id, label: `${r.name}${r.zone ? ` (${r.zone})` : ''}` }))}
            />
            <Button type="submit" disabled={!pick} disabledReason="Choose a rider to add first" loading={save.isPending && save.variables?.id === pick}>
              Add
            </Button>
          </form>
        )}
        {error && (
          <p className={styles.error} role="alert">
            {error}
          </p>
        )}
      </div>
    </Panel>
  )
}
