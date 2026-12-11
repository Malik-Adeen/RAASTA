import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import type { Point } from '../../api/types'
import { ACCENT, effectivePath, makeProjection, splitRoute } from './geo'
import styles from './RouteMap.module.css'
import type { RouteMapProps } from './types'

const PIN = 'M0 0 C-7 -9 -11 -13 -11 -19 a11 11 0 1 1 22 0 c0 6 -4 10 -11 19z'

/** Dependency-free SVG rendering used when there is no Maps key or the API fails to load. */
export default function FallbackMap({ route, pickup, drop, rider, height = 320, className, onPick, pin, focus }: RouteMapProps) {
  const picker = !!onPick
  const ref = useRef<HTMLDivElement>(null)
  const [size, setSize] = useState({ w: 600, h: typeof height === 'number' ? height : 320 })

  useEffect(() => {
    const el = ref.current
    if (!el) return
    const ro = new ResizeObserver(([entry]) => {
      const { width, height: h } = entry.contentRect
      if (width > 0 && h > 0) setSize({ w: width, h })
    })
    ro.observe(el)
    return () => ro.disconnect()
  }, [])

  const path = useMemo(() => effectivePath(route, pickup, drop), [route, pickup, drop])
  // Picker mode: a fixed view around focus.center (scale from focus.zoom) that changes only with focus.key,
  // so a click never re-fits the map. Normal mode fits the route.
  const fc = focus?.center
  const fz = focus?.zoom
  const focusKey = focus?.key
  const proj = useMemo(() => {
    if (picker) {
      const c = fc ?? pickup
      const half = 0.011 * 2 ** (15 - (fz ?? 15))
      const k = Math.cos((c.lat * Math.PI) / 180)
      return makeProjection(
        [
          { lat: c.lat - half, lng: c.lng - half / k },
          { lat: c.lat + half, lng: c.lng + half / k },
        ],
        size.w,
        size.h,
        0,
      )
    }
    return makeProjection([...path, pickup, drop, ...(rider ? [rider] : [])], size.w, size.h)
    // focus is read through fc/fz; focusKey is the intended trigger for re-centring.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [picker, focusKey, fc?.lat, fc?.lng, fz, path, pickup, drop, rider, size.w, size.h])
  const { travelled, remaining } = useMemo(() => splitRoute(path, rider), [path, rider])
  const pts = (list: Point[]) => list.map((p) => { const { x, y } = proj.project(p); return `${x.toFixed(1)},${y.toFixed(1)}` }).join(' ')

  const onClick = useCallback(
    (e: React.MouseEvent<SVGSVGElement>) => {
      if (!onPick) return
      const r = e.currentTarget.getBoundingClientRect()
      const p = proj.invert(e.clientX - r.left, e.clientY - r.top)
      onPick(p)
    },
    [onPick, proj],
  )

  const a = proj.project(pickup)
  const d = proj.project(drop)
  const rd = !picker && rider ? proj.project(rider) : null
  const pk = pin ? proj.project(pin) : null

  const grid: React.ReactNode[] = []
  for (let x = 0; x <= size.w; x += 40) grid.push(<line key={`v${x}`} x1={x} y1={0} x2={x} y2={size.h} />)
  for (let y = 0; y <= size.h; y += 40) grid.push(<line key={`h${y}`} x1={0} y1={y} x2={size.w} y2={y} />)

  return (
    <div
      role="region"
      aria-label="Route map"
      className={`${styles.root} ${styles.column} ${className ?? ''}`}
      style={{ height }}
    >
      {/* The map drawing and the caption are separate rows, so the caption can never sit on a marker. */}
      <div ref={ref} className={styles.stage}>
      <svg
        className={styles.svg}
        viewBox={`0 0 ${size.w} ${size.h}`}
        onClick={onClick}
        style={{ cursor: onPick ? 'crosshair' : 'default' }}
      >
        <g className={styles.grid} strokeWidth={1} opacity={0.6}>{grid}</g>
        {picker ? (
          pk && (
            <g transform={`translate(${pk.x} ${pk.y})`}>
              <title>Pin</title>
              <path d={PIN} className={styles.pinBody} />
              <circle cx={0} cy={-19} r={4} className={styles.pinHole} />
            </g>
          )
        ) : (
          <>
        {remaining.length > 1 && (
          <polyline points={pts(remaining)} fill="none" stroke={ACCENT} strokeWidth={4} strokeLinecap="round" strokeLinejoin="round" strokeDasharray="0.1 9" />
        )}
        {travelled.length > 1 && (
          <polyline points={pts(travelled)} fill="none" stroke={ACCENT} strokeWidth={4} strokeLinecap="round" strokeLinejoin="round" />
        )}
        <g>
          <title>Pickup</title>
          <circle cx={a.x} cy={a.y} r={7} className={styles.dot} />
        </g>
        <g transform={`translate(${d.x} ${d.y})`}>
          <title>Drop-off</title>
          <path d={PIN} className={styles.pinBody} />
          <circle cx={0} cy={-19} r={4} className={styles.pinHole} />
        </g>
          </>
        )}
        {rd && (
          <g>
            <title>Rider</title>
            <circle className={`${styles.halo} ${styles.haloFill}`} cx={rd.x} cy={rd.y} r={9} opacity={0.35} />
            <circle cx={rd.x} cy={rd.y} r={8} className={styles.riderDot} />
          </g>
        )}
      </svg>
      </div>
      <p className={styles.captionBar}>Simple map. Google Maps is unavailable right now (no key, or the daily limit is reached).</p>
    </div>
  )
}
