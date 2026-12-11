import type { Point } from '../../api/types'

export const ACCENT = '#FF5A1F'
export const INK = '#15171A'

/** Route to draw: backend geometry, or a straight pickup-drop line if it is missing. */
export function effectivePath(route: Point[], pickup: Point, drop: Point): Point[] {
  return route.length >= 2 ? route : [pickup, drop]
}

/** Index of the path vertex nearest to p (planar approximation, fine at city scale). */
export function nearestIndex(path: Point[], p: Point): number {
  const k = Math.cos((p.lat * Math.PI) / 180)
  let best = 0
  let bestD = Infinity
  path.forEach((q, i) => {
    const dx = (q.lng - p.lng) * k
    const dy = q.lat - p.lat
    const d = dx * dx + dy * dy
    if (d < bestD) {
      bestD = d
      best = i
    }
  })
  return best
}

/** Splits the path at the rider: travelled (solid) and remaining (dotted). */
export function splitRoute(path: Point[], rider?: Point | null): { travelled: Point[]; remaining: Point[] } {
  if (!rider) return { travelled: path, remaining: [] }
  const i = nearestIndex(path, rider)
  return {
    travelled: [...path.slice(0, i + 1), rider],
    remaining: [rider, ...path.slice(i + 1)],
  }
}

/** Stable key that changes when the order (and so the framing) changes. */
export function orderKey(route: Point[], pickup: Point, drop: Point): string {
  return `${pickup.lat},${pickup.lng}|${drop.lat},${drop.lng}|${route.length}`
}

export interface Projection {
  project: (p: Point) => { x: number; y: number }
  invert: (x: number, y: number) => Point
}

/** Equirectangular projection of the points, fitted and centred in the box. */
export function makeProjection(points: Point[], width: number, height: number, pad = 40): Projection {
  let minLat = Infinity
  let maxLat = -Infinity
  let minLng = Infinity
  let maxLng = -Infinity
  for (const p of points) {
    minLat = Math.min(minLat, p.lat)
    maxLat = Math.max(maxLat, p.lat)
    minLng = Math.min(minLng, p.lng)
    maxLng = Math.max(maxLng, p.lng)
  }
  const midLat = (minLat + maxLat) / 2
  const k = Math.cos((midLat * Math.PI) / 180)
  const spanX = Math.max((maxLng - minLng) * k, 0.004)
  const spanY = Math.max(maxLat - minLat, 0.004)
  const cx = ((minLng + maxLng) / 2) * k
  const cy = (minLat + maxLat) / 2
  const availW = Math.max(width - pad * 2, 1)
  const availH = Math.max(height - pad * 2, 1)
  const scale = Math.min(availW / spanX, availH / spanY)
  return {
    project: (p) => ({
      x: width / 2 + (p.lng * k - cx) * scale,
      y: height / 2 - (p.lat - cy) * scale,
    }),
    invert: (x, y) => ({
      lat: cy - (y - height / 2) / scale,
      lng: (cx + (x - width / 2) / scale) / k,
    }),
  }
}
