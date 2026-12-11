import type { LiveRider, Point } from '../../api/types'

/** Props of the lazy route map (default export of RouteMap.tsx). */
export interface RouteMapProps {
  /** Route geometry from the backend (route_points); may be empty. */
  route: Point[]
  pickup: Point
  drop: Point
  /** Live rider position, if known. */
  rider?: Point | null
  /** Travelled part is drawn solid up to the route point nearest the rider; rest dotted. */
  height?: number | string // px number or CSS length, default 320
  className?: string
  /**
   * Optional: when set the map is a location picker. Clicking reports a point, only the black drop pin
   * (at `pin`) is drawn, and the camera never re-fits: it moves only when `focus.key` changes.
   */
  onPick?: (p: Point) => void
  /** Picker mode: the pin to draw (nothing when null/undefined). */
  pin?: Point | null
  /** Picker mode: move the camera to center/zoom whenever `key` changes (never on a click). */
  focus?: MapFocus
}

export interface MapFocus {
  center: Point
  zoom: number
  key: string
}

/** One marker of the area coverage map. */
export interface AreaMarker {
  name: string
  center: Point
  /** Active riders covering the area (0 = uncovered). */
  riders: number
  /** Orders waiting for a rider in this area. */
  waiting: number
}

/** Latest position pushed over the WebSocket (rider.location); wins over the fetched one. */
export interface RiderFix {
  point: Point
  at: number
}

export interface AreaMapProps {
  /** areas: coverage markers. riders: droplet pins of active riders. */
  mode?: 'areas' | 'riders'
  riders?: LiveRider[]
  fixes?: Record<string, RiderFix>
  /** Riders mode: when non-empty, other riders fade (e.g. those covering the selected area). */
  highlightRiders?: string[]
  /** Clock for "offline" / "x min ago"; pass a ticking value. */
  now?: number
  areas: AreaMarker[]
  selected: string | null
  onSelect: (name: string) => void
  height?: number | string // default 420
  className?: string
}
