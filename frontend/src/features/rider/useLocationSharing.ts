import { useEffect, useRef, useState } from 'react'
import { postLocation } from '../../api/client'

const STORAGE_KEY = 'raasta.rider.shareLocation'
const MIN_INTERVAL_MS = 10_000

export function readShareSetting(): boolean {
  try {
    return localStorage.getItem(STORAGE_KEY) === '1'
  } catch {
    return false
  }
}

export function writeShareSetting(on: boolean) {
  try {
    localStorage.setItem(STORAGE_KEY, on ? '1' : '0')
  } catch {
    /* storage unavailable: setting just won't persist */
  }
}

function geoMessage(err: GeolocationPositionError): string {
  if (err.code === err.PERMISSION_DENIED)
    return 'Location permission was denied. Allow location for this site in your browser settings.'
  if (err.code === err.POSITION_UNAVAILABLE) return 'Your location is unavailable right now.'
  if (err.code === err.TIMEOUT) return 'Timed out waiting for your location.'
  return 'Could not read your location.'
}

interface Result {
  lastSentAt: Date | null
  error: string | null
}

/**
 * Real GPS sharing via the browser Geolocation API (no simulation).
 * Posts at most once per 10 s while enabled and a task is active.
 */
export function useLocationSharing(enabled: boolean, active: boolean, orderId: string | undefined): Result {
  const [lastSentAt, setLastSentAt] = useState<Date | null>(null)
  const [error, setError] = useState<string | null>(null)
  const orderRef = useRef(orderId)
  const lastPost = useRef(0)
  useEffect(() => {
    orderRef.current = orderId
  })

  const running = enabled && active
  useEffect(() => {
    if (!running) return
    if (!('geolocation' in navigator)) {
      queueMicrotask(() => setError('This browser cannot share location.'))
      return
    }
    queueMicrotask(() => setError(null))
    const id = navigator.geolocation.watchPosition(
      (pos) => {
        const now = Date.now()
        if (now - lastPost.current < MIN_INTERVAL_MS) return
        lastPost.current = now
        postLocation({ lat: pos.coords.latitude, lng: pos.coords.longitude, orderId: orderRef.current })
          .then(() => {
            setLastSentAt(new Date())
            setError(null)
          })
          .catch((e: unknown) => {
            setError(e instanceof Error ? `Could not send location: ${e.message}` : 'Could not send location.')
          })
      },
      (err) => setError(geoMessage(err)),
      { enableHighAccuracy: true, maximumAge: 5_000, timeout: 20_000 },
    )
    return () => navigator.geolocation.clearWatch(id)
  }, [running])

  return { lastSentAt, error }
}
