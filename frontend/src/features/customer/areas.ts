import type { Point } from '../../api/types'

// Mirrors backend/internal/geo/gazetteer.go. The backend geocodes by substring match on these names.
export const AREAS: { name: string; center: Point }[] = [
  { name: 'Saddar', center: { lat: 33.5973, lng: 73.0479 } },
  { name: 'F-6', center: { lat: 33.7294, lng: 73.0745 } },
  { name: 'F-7', center: { lat: 33.7215, lng: 73.056 } },
  { name: 'F-8', center: { lat: 33.709, lng: 73.036 } },
  { name: 'F-10', center: { lat: 33.697, lng: 73.012 } },
  { name: 'G-9', center: { lat: 33.6925, lng: 73.035 } },
  { name: 'G-10', center: { lat: 33.683, lng: 73.012 } },
  { name: 'G-11', center: { lat: 33.668, lng: 72.993 } },
  { name: 'Blue Area', center: { lat: 33.71, lng: 73.06 } },
  { name: 'I-8', center: { lat: 33.668, lng: 73.075 } },
  { name: 'I-10', center: { lat: 33.648, lng: 73.03 } },
  { name: 'E-11', center: { lat: 33.701, lng: 72.976 } },
  { name: 'Bahria Town', center: { lat: 33.52, lng: 73.12 } },
  { name: 'DHA II', center: { lat: 33.533, lng: 73.153 } },
  { name: 'Satellite Town', center: { lat: 33.638, lng: 73.069 } },
  { name: 'PWD', center: { lat: 33.57, lng: 73.14 } },
]

export function areaCenter(name: string): Point {
  return AREAS.find((a) => a.name === name)?.center ?? { lat: 33.69, lng: 73.04 }
}

/** The address sent to the backend must contain the area name so the gazetteer can find it. */
export function fullAddress(address: string, area: string): string {
  const a = address.trim()
  if (!area) return a
  return a.toLowerCase().includes(area.toLowerCase()) ? a : `${a}, ${area}`
}

export const DEFAULT_CENTER: Point = { lat: 33.65, lng: 73.05 } // between Islamabad and Rawalpindi

export function distanceKm(a: Point, b: Point): number {
  const r = (d: number) => (d * Math.PI) / 180
  const h = Math.sin(r(b.lat - a.lat) / 2) ** 2 + Math.cos(r(a.lat)) * Math.cos(r(b.lat)) * Math.sin(r(b.lng - a.lng) / 2) ** 2
  return 12742 * Math.asin(Math.sqrt(h))
}

/** The AREAS name that appears in the text (longest wins), or ''. Sector names match as whole tokens: "F-7/2" has F-7. */
export function areaInText(text: string): string {
  let best = ''
  for (const a of AREAS) {
    const esc = a.name // gazetteer names are letters, digits, space and hyphen: no regex escaping needed
    if (a.name.length > best.length && new RegExp(`(?<![A-Za-z0-9])${esc}(?![A-Za-z0-9])`, 'i').test(text)) best = a.name
  }
  return best
}

/** Nearest AREAS name to p within maxKm, or ''. */
export function nearestArea(p: Point, maxKm: number): string {
  let best = ''
  let bestD = maxKm
  for (const a of AREAS) {
    const d = distanceKm(p, a.center)
    if (d <= bestD) {
      bestD = d
      best = a.name
    }
  }
  return best
}

const TAIL = /^(pakistan|islamabad|rawalpindi|islamabad capital territory|punjab|ict|khyber pakhtunkhwa)$/i

/** Street part of an autocomplete text: drops trailing country, city and area parts ("Street 5, F-7/2, Islamabad, Pakistan" gives "Street 5"). */
export function streetPart(text: string): string {
  const parts = text.split(',').map((s) => s.trim()).filter(Boolean)
  while (parts.length > 1) {
    const last = parts[parts.length - 1]
    if (TAIL.test(last) || areaInText(last)) parts.pop()
    else break
  }
  return parts.join(', ')
}
