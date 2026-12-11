import { useEffect, useMemo, useRef, useState } from 'react'
import { makeProjection } from './geo'
import styles from './AreaMap.module.css'
import Legend from './Legend'
import { liveStatus, riderPoint } from './riderState'
import { markerTone } from './tone'
import type { AreaMapProps } from './types'

/** Dependency-free SVG version of the area map: no key, or the Maps API failed to load. */
export default function FallbackAreaMap({
  areas,
  selected,
  onSelect,
  height = 420,
  className,
  mode = 'areas',
  riders = [],
  fixes = {},
  highlightRiders = [],
  now = Date.now(),
}: AreaMapProps) {
  const ref = useRef<HTMLDivElement>(null)
  const [size, setSize] = useState({ w: 600, h: typeof height === 'number' ? height : 420 })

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

  const proj = useMemo(
    () => makeProjection(areas.map((a) => a.center), size.w, size.h, 48),
    [areas, size.w, size.h],
  )

  const grid: React.ReactNode[] = []
  for (let x = 0; x <= size.w; x += 40) grid.push(<line key={`v${x}`} x1={x} y1={0} x2={x} y2={size.h} />)
  for (let y = 0; y <= size.h; y += 40) grid.push(<line key={`h${y}`} x1={0} y1={y} x2={size.w} y2={y} />)

  // Selected last so it draws on top.
  const ordered = [...areas].sort((a, b) => Number(a.name === selected) - Number(b.name === selected))

  return (
    <div
      role="region"
      aria-label="Area coverage map"
      className={`${styles.root} ${styles.column} ${className ?? ''}`}
      style={{ height }}
    >
      <div ref={ref} className={styles.stage}>
      <svg className={styles.svg} viewBox={`0 0 ${size.w} ${size.h}`}>
        <g className={styles.grid} strokeWidth={1} opacity={0.6}>
          {grid}
        </g>
        {mode === 'riders' &&
          riders.map((r) => {
            const p = riderPoint(r, fixes[r.id])
            if (!p) return null
            const { x, y } = proj.project(p)
            const st = liveStatus(r, fixes[r.id], now)
            const dim = highlightRiders.length > 0 && !highlightRiders.includes(r.id)
            return (
              <g key={r.id} transform={`translate(${x} ${y})`} opacity={dim ? 0.3 : st === 'offline' ? 0.6 : 1}>
                <title>{`${r.name}, ${st}`}</title>
                <circle r={14} className={`${styles.dot} ${styles[`ring_${st}`]}`} />
                <text className={styles.dotText} textAnchor="middle" dy="0.35em">
                  {r.name.split(' ').map((w) => w[0]).slice(0, 2).join('')}
                </text>
              </g>
            )
          })}
        {mode === 'areas' && ordered.map((a) => {
          const { x, y } = proj.project(a.center)
          const tone = markerTone(a)
          const on = a.name === selected
          return (
            <g
              key={a.name}
              transform={`translate(${x} ${y})`}
              className={styles.svgMarker}
              role="button"
              tabIndex={0}
              aria-label={`${a.name}, ${a.riders} ${a.riders === 1 ? 'rider' : 'riders'}`}
              aria-pressed={on}
              onClick={() => onSelect(a.name)}
              onKeyDown={(e) => {
                if (e.key === 'Enter' || e.key === ' ') {
                  e.preventDefault()
                  onSelect(a.name)
                }
              }}
            >
              <title>{a.name}</title>
              <circle r={on ? 16 : 13} className={`${styles.dot} ${styles[`dot_${tone}`]} ${on ? styles.dotOn : ''}`} />
              <text className={`${styles.dotText} ${styles[`dotText_${tone}`]}`} textAnchor="middle" dy="0.35em">
                {a.riders}
              </text>
              <text className={`${styles.svgLabel} ${on ? styles.svgLabelOn : ''}`} textAnchor="middle" y={on ? 30 : 27}>
                {a.name}
              </text>
            </g>
          )
        })}
      </svg>
      <Legend mode={mode} />
      </div>
      <p className={styles.captionBar}>Simple map. Google Maps is unavailable right now (no key, or the daily limit is reached).</p>
    </div>
  )
}
