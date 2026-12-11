import type { AreaMarker } from './types'

/** Marker tone: covered = accent, uncovered = muted, uncovered with waiting orders = danger. */
export function markerTone(a: AreaMarker): 'covered' | 'uncovered' | 'urgent' {
  if (a.riders > 0) return 'covered'
  return a.waiting > 0 ? 'urgent' : 'uncovered'
}
