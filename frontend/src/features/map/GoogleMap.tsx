import {
  APILoadingStatus,
  AdvancedMarker,
  AdvancedMarkerAnchorPoint,
  Map,
  useApiLoadingStatus,
  useMap,
} from '@vis.gl/react-google-maps'
import { useEffect, useMemo, useRef } from 'react'
import { useResolvedTheme } from '../../app/theme'
import type { Point } from '../../api/types'
import FallbackMap from './FallbackMap'
import { useMapsBroken } from './mapsHealth'
import { ACCENT, effectivePath, orderKey, splitRoute } from './geo'
import styles from './RouteMap.module.css'
import type { MapFocus, RouteMapProps } from './types'

/** Must render inside APIProvider. Falls back to the SVG map if the API fails. */
export default function GoogleMap(props: RouteMapProps) {
  const status = useApiLoadingStatus()
  const broken = useMapsBroken()
  if (status === APILoadingStatus.FAILED || status === APILoadingStatus.AUTH_FAILURE) {
    return <FallbackMap {...props} />
  }
  // Keep the Google map mounted (hidden) when it breaks later: unmounting its markers on a broken
  // map throws inside Google's code.
  return (
    <>
      <div style={{ display: broken ? 'none' : 'contents' }}>
        <LiveMap {...props} />
      </div>
      {broken && <FallbackMap {...props} />}
    </>
  )
}

const MAP_ID = import.meta.env.VITE_GOOGLE_MAPS_MAP_ID || 'DEMO_MAP_ID'

function LiveMap({ route, pickup, drop, rider, height = 320, className, onPick, pin, focus }: RouteMapProps) {
  const picker = !!onPick
  const path = useMemo(() => effectivePath(route, pickup, drop), [route, pickup, drop])
  const theme = useResolvedTheme()

  return (
    <div
      role="region"
      aria-label="Route map"
      className={`${styles.root} ${className ?? ''}`}
      style={{ height }}
    >
      {/* colorScheme is init-only on Google's side: remount the map when the theme changes. */}
      <Map
        key={theme}
        colorScheme={theme === 'dark' ? 'DARK' : 'LIGHT'}
        mapId={MAP_ID}
        defaultCenter={picker && focus ? focus.center : pickup}
        defaultZoom={picker && focus ? focus.zoom : 12}
        gestureHandling="cooperative"
        disableDefaultUI
        zoomControl
        clickableIcons={false}
        onClick={(e) => {
          const ll = e.detail.latLng
          if (!onPick || !ll) return
          const p = { lat: ll.lat, lng: ll.lng }
          onPick(p)
        }}
        style={{ width: '100%', height: '100%' }}
      >
        {picker ? (
          <>
            {focus && <FocusCamera focus={focus} />}
            {pin && (
              <AdvancedMarker position={pin} title="Pin">
                <PinIcon />
              </AdvancedMarker>
            )}
          </>
        ) : (
          <>
            <RoutePolylines path={path} rider={rider} />
            <FitBounds path={path} pickup={pickup} drop={drop} rider={rider} orderKey={orderKey(route, pickup, drop)} />
            <AdvancedMarker position={pickup} title="Pickup" anchorPoint={AdvancedMarkerAnchorPoint.CENTER}>
              <div className={styles.pickup} />
            </AdvancedMarker>
            <AdvancedMarker position={drop} title="Drop-off">
              <PinIcon />
            </AdvancedMarker>
          </>
        )}
        {rider && (
          <AdvancedMarker position={rider} title="Rider" anchorPoint={AdvancedMarkerAnchorPoint.CENTER}>
            <div className={styles.rider} />
          </AdvancedMarker>
        )}
      </Map>
    </div>
  )
}

function PinIcon() {
  return (
    <svg className={styles.pin} viewBox="-13 -34 26 34" aria-hidden="true">
      <path d="M0 0 C-7 -9 -11 -13 -11 -19 a11 11 0 1 1 22 0 c0 6 -4 10 -11 19z" className={styles.pinBody} />
      <circle cx="0" cy="-19" r="4" className={styles.pinHole} />
    </svg>
  )
}

/** Picker mode: moves the camera only when focus.key changes, so clicks and zooming are never undone. */
function FocusCamera({ focus }: { focus: MapFocus }) {
  const map = useMap()
  const latest = useRef(focus)
  latest.current = focus
  useEffect(() => {
    if (!map) return
    map.panTo(latest.current.center)
    map.setZoom(latest.current.zoom)
  }, [map, focus.key])
  return null
}

function RoutePolylines({ path, rider }: { path: Point[]; rider?: Point | null }) {
  const map = useMap()
  useEffect(() => {
    if (!map) return
    const { travelled, remaining } = splitRoute(path, rider)
    const lines: google.maps.Polyline[] = []
    if (travelled.length > 1) {
      lines.push(
        new google.maps.Polyline({ map, path: travelled, strokeColor: ACCENT, strokeOpacity: 1, strokeWeight: 4, clickable: false }),
      )
    }
    if (remaining.length > 1) {
      lines.push(
        new google.maps.Polyline({
          map,
          path: remaining,
          strokeOpacity: 0,
          clickable: false,
          icons: [
            {
              icon: {
                path: google.maps.SymbolPath.CIRCLE,
                scale: 2,
                fillColor: ACCENT,
                fillOpacity: 1,
                strokeColor: ACCENT,
                strokeOpacity: 1,
                strokeWeight: 1,
              },
              offset: '0',
              repeat: '10px',
            },
          ],
        }),
      )
    }
    return () => lines.forEach((l) => l.setMap(null))
  }, [map, path, rider])
  return null
}

/** Fits route + markers on first load and when the order changes, never on rider pings. */
function FitBounds({ path, pickup, drop, rider, orderKey: key }: { path: Point[]; pickup: Point; drop: Point; rider?: Point | null; orderKey: string }) {
  const map = useMap()
  const latest = useRef({ path, pickup, drop, rider })
  latest.current = { path, pickup, drop, rider }
  useEffect(() => {
    if (!map) return
    const { path: p, pickup: a, drop: d, rider: r } = latest.current
    const bounds = new google.maps.LatLngBounds()
    for (const pt of [...p, a, d, ...(r ? [r] : [])]) bounds.extend(pt)
    const span = bounds.toSpan() as google.maps.LatLng | undefined
    if (!span) return // Google's API is half-loaded when the Demo Key quota is spent
    if (span.lat() < 0.002 && span.lng() < 0.002) {
      // One point (e.g. the booking pin picker): fitBounds would zoom to ~21.
      map.setCenter(bounds.getCenter())
      map.setZoom(15)
      return
    }
    // Extra right padding keeps the drop pin clear of the zoom control.
    map.fitBounds(bounds, { top: 48, right: 64, bottom: 40, left: 40 })
  }, [map, key])
  return null
}
