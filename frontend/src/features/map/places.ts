import { APIProvider, APIProviderContext } from '@vis.gl/react-google-maps'
import { createElement, useCallback, useContext, useEffect, useRef, useState, type ReactNode } from 'react'
import type { Point } from '../../api/types'

const API_KEY = import.meta.env.VITE_GOOGLE_MAPS_API_KEY

/**
 * Loads the Maps JS API once for a page that needs both Places search and the map. RouteMap detects this
 * provider and reuses it, so the script is never loaded twice. Without a key it renders children as-is.
 */
export function MapsProvider({ children }: { children: ReactNode }) {
  if (!API_KEY) return createElement('div', { style: { display: 'contents' } }, children)
  return createElement(APIProvider, { apiKey: API_KEY }, children)
}

export interface PlaceSuggestion {
  id: string
  /** First line, usually the street or place name. */
  main: string
  secondary: string
  /** Full text, e.g. "Street 5, F-7/2, Islamabad, Pakistan". */
  text: string
  prediction: google.maps.places.PlacePrediction
}

export interface ResolvedPlace {
  point: Point
  formattedAddress: string
}

const MIN_CHARS = 3
const DEBOUNCE_MS = 250

/**
 * Places API (new) autocomplete restricted to Pakistan and biased to `bias`. Must be used under
 * <MapsProvider>; without a provider or key, or if a request fails, it just returns no suggestions.
 * No Geocoding, Directions or Routes calls.
 */
export function usePlaceSuggestions(input: string, bias: Point, enabled = true) {
  const ctx = useContext(APIProviderContext)
  const importLibrary = ctx?.importLibrary
  const [suggestions, setSuggestions] = useState<PlaceSuggestion[]>([])
  const lib = useRef<google.maps.PlacesLibrary | null>(null)
  const token = useRef<google.maps.places.AutocompleteSessionToken | null>(null)
  const seq = useRef(0)
  const biasRef = useRef(bias)
  biasRef.current = bias

  const query = input.trim()
  const active = enabled && !!importLibrary && !!API_KEY && query.length >= MIN_CHARS

  useEffect(() => {
    const id = ++seq.current
    if (!active || !importLibrary) {
      setSuggestions([])
      return
    }
    const t = setTimeout(() => {
      void (async () => {
        try {
          lib.current ??= await importLibrary('places')
          const places = lib.current
          token.current ??= new places.AutocompleteSessionToken()
          const b = biasRef.current
          const { suggestions: res } = await places.AutocompleteSuggestion.fetchAutocompleteSuggestions({
            input: query,
            includedRegionCodes: ['pk'],
            sessionToken: token.current,
            locationBias: { center: b, radius: 15_000 },
          })
          if (id !== seq.current) return
          setSuggestions(
            res.flatMap((s, i) => {
              const p = s.placePrediction
              if (!p) return []
              return [
                {
                  id: `${p.placeId}-${i}`,
                  main: p.mainText?.text ?? p.text.text,
                  secondary: p.secondaryText?.text ?? '',
                  text: p.text.text,
                  prediction: p,
                },
              ]
            }),
          )
        } catch {
          if (id === seq.current) setSuggestions([])
        }
      })()
    }, DEBOUNCE_MS)
    return () => clearTimeout(t)
  }, [active, importLibrary, query])

  /** Fetches the chosen place's location, then starts a fresh session token. Null on failure. */
  const resolve = useCallback(async (s: PlaceSuggestion): Promise<ResolvedPlace | null> => {
    seq.current++
    setSuggestions([])
    try {
      const place = s.prediction.toPlace()
      await place.fetchFields({ fields: ['location', 'formattedAddress'] })
      token.current = null
      const loc = place.location
      if (!loc) return null
      return { point: { lat: loc.lat(), lng: loc.lng() }, formattedAddress: place.formattedAddress ?? s.text }
    } catch {
      token.current = null
      return null
    }
  }, [])

  const clear = useCallback(() => {
    seq.current++
    setSuggestions([])
  }, [])

  return { suggestions, resolve, clear }
}
