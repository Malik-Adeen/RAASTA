import { lazy } from 'react'

export type { RouteMapProps, MapFocus, AreaMapProps, AreaMarker, RiderFix } from './types'
// Places search (MapsProvider, usePlaceSuggestions) is imported from './places' directly: re-exporting it
// here would make every importer of this barrel (the public tracking page) pull in the Maps library.

/** Lazy: Google Maps JS (or the SVG fallback) loads after the page paints. Wrap in <Suspense>. */
export const RouteMap = lazy(() => import('./RouteMap'))

/** Lazy area coverage map (one marker per area). Wrap in <Suspense>. */
export const AreaMap = lazy(() => import('./AreaMap'))
