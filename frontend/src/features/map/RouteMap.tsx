import { useContext } from 'react'
import { APIProvider, APIProviderContext } from '@vis.gl/react-google-maps'
import FallbackMap from './FallbackMap'
import GoogleMap from './GoogleMap'
import MapBoundary from './MapBoundary'
import type { RouteMapProps } from './types'

const API_KEY = import.meta.env.VITE_GOOGLE_MAPS_API_KEY

/**
 * Route map. Google Maps JavaScript API (rendering only, no Directions/Routes/Geocoding)
 * when a key is configured; otherwise, or if the API fails, an SVG preview.
 */
export default function RouteMap(props: RouteMapProps) {
  // The booking page already wraps itself in <MapsProvider> (for Places); reuse it so the script loads once.
  const outer = useContext(APIProviderContext)
  if (!API_KEY) return <FallbackMap {...props} />
  const live = (
    <MapBoundary fallback={<FallbackMap {...props} />}>
      <GoogleMap {...props} />
    </MapBoundary>
  )
  if (outer) return live
  return <APIProvider apiKey={API_KEY}>{live}</APIProvider>
}
