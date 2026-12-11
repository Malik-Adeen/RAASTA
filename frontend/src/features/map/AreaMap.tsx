import { useContext } from 'react'
import {
  APILoadingStatus,
  APIProvider,
  APIProviderContext,
  AdvancedMarker,
  AdvancedMarkerAnchorPoint,
  Map,
  useApiLoadingStatus,
  useMap,
} from '@vis.gl/react-google-maps'
import { useEffect, useRef } from 'react'
import { useResolvedTheme } from '../../app/theme'
import FallbackAreaMap from './FallbackAreaMap'
import MapBoundary from './MapBoundary'
import { useMapsBroken } from './mapsHealth'
import RiderMarker from './RiderMarker'
import Legend from './Legend'
import { markerTone } from './tone'
import styles from './AreaMap.module.css'
import type { AreaMapProps, AreaMarker } from './types'

const API_KEY = import.meta.env.VITE_GOOGLE_MAPS_API_KEY
const MAP_ID = import.meta.env.VITE_GOOGLE_MAPS_MAP_ID || 'DEMO_MAP_ID'

/**
 * Area coverage map: one marker per area. Google Maps JavaScript API (markers only, no Directions,
 * Routes or Geocoding) when a key is configured; otherwise, or if the API fails, an SVG preview.
 */
export default function AreaMap(props: AreaMapProps) {
  const outer = useContext(APIProviderContext)
  if (!API_KEY) return <FallbackAreaMap {...props} />
  const live = (
    <MapBoundary fallback={<FallbackAreaMap {...props} />}>
      <GoogleAreaMap {...props} />
    </MapBoundary>
  )
  if (outer) return live
  return <APIProvider apiKey={API_KEY}>{live}</APIProvider>
}

function GoogleAreaMap(props: AreaMapProps) {
  const status = useApiLoadingStatus()
  const broken = useMapsBroken()
  if (status === APILoadingStatus.FAILED || status === APILoadingStatus.AUTH_FAILURE) {
    return <FallbackAreaMap {...props} />
  }
  // Keep the Google map mounted (hidden) when it breaks later: unmounting its markers on a broken
  // map throws inside Google's code.
  return (
    <>
      <div style={{ display: broken ? 'none' : 'contents' }}>
        <LiveAreaMap {...props} />
      </div>
      {broken && <FallbackAreaMap {...props} />}
    </>
  )
}

function LiveAreaMap({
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
  const theme = useResolvedTheme()
  const first = areas[0]?.center ?? { lat: 33.68, lng: 73.05 }
  return (
    <div
      role="region"
      aria-label="Area coverage map"
      className={`${styles.root} ${className ?? ''}`}
      style={{ height }}
    >
      {/* colorScheme is init-only on Google's side: remount the map when the theme changes. */}
      <Map
        key={theme}
        colorScheme={theme === 'dark' ? 'DARK' : 'LIGHT'}
        mapId={MAP_ID}
        defaultCenter={first}
        defaultZoom={11}
        gestureHandling="cooperative"
        disableDefaultUI
        zoomControl
        clickableIcons={false}
        style={{ width: '100%', height: '100%' }}
      >
        <FitAll areas={areas} />
        {mode === 'riders' &&
          riders.map((r) => (
            <RiderMarker
              key={r.id}
              rider={r}
              fix={fixes[r.id]}
              now={now}
              dim={highlightRiders.length > 0 && !highlightRiders.includes(r.id)}
            />
          ))}
        {mode === 'areas' &&
          areas.map((a) => (
          <AdvancedMarker
            key={a.name}
            position={a.center}
            title={a.name}
            anchorPoint={AdvancedMarkerAnchorPoint.CENTER}
            zIndex={a.name === selected ? 10 : a.riders === 0 ? 5 : 1}
            onClick={() => onSelect(a.name)}
          >
            <MarkerBody area={a} selected={a.name === selected} />
          </AdvancedMarker>
        ))}
      </Map>
      <Legend mode={mode} />
    </div>
  )
}

function MarkerBody({ area, selected }: { area: AreaMarker; selected: boolean }) {
  const tone = markerTone(area)
  const cls = [styles.marker, styles[tone], selected ? styles.selected : ''].filter(Boolean).join(' ')
  return (
    <div className={styles.markerWrap}>
      <div className={cls}>{area.riders}</div>
      <span className={`${styles.label} ${selected ? styles.labelOn : ''}`}>{area.name}</span>
    </div>
  )
}

/** Fits all areas once, when the area list first arrives. */
function FitAll({ areas }: { areas: AreaMarker[] }) {
  const map = useMap()
  const done = useRef(false)
  useEffect(() => {
    if (!map || done.current || areas.length === 0) return
    done.current = true
    const bounds = new google.maps.LatLngBounds()
    for (const a of areas) bounds.extend(a.center)
    map.fitBounds(bounds, { top: 40, right: 56, bottom: 40, left: 40 })
  }, [map, areas])
  return null
}
