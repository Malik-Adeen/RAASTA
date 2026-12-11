# RouteMap

- Env: `VITE_GOOGLE_MAPS_API_KEY` (Demo Key, Maps JavaScript API only) and optional `VITE_GOOGLE_MAPS_MAP_ID` (default `DEMO_MAP_ID`).
- Without a key, or if the API fails to load or auth fails, an SVG preview renders the same route, markers and rider halo.
- The fallback inverts its projection on click, so `onPick` works in both modes.
- Route geometry always comes from the backend (`route_points`); it falls back to a straight pickup-drop line.
- No Directions, Routes or Geocoding API calls: rendering, markers and polylines only.

## Picker mode (booking page)

- Setting `onPick` turns the map into a location picker. Optional props `pin?: Point | null` and `focus?: { center, zoom, key }`.
- Picker mode draws one marker only: the black drop pin at `pin` (nothing when null). No pickup dot, route, or fitBounds.
- The camera moves (`panTo` + `setZoom`) only when `focus.key` changes, never on a click, so zoom is kept while placing a pin. The SVG fallback draws a fixed view around `focus.center` and accepts clicks the same way.
- Without `onPick` (dashboard, tracking) nothing changes: fitBounds on load/order change, padding `{top:48,right:64,bottom:40,left:40}`.

## Places search (`places.ts`)

- `MapsProvider` wraps a page in the single `APIProvider`; `RouteMap` reuses it when present, so the script loads once.
- `usePlaceSuggestions(input, bias, enabled)` returns `{ suggestions, resolve, clear }`: Places API (new) `AutocompleteSuggestion`, Pakistan only, biased to `bias`, 3+ characters, 250 ms debounce, one session token per search that is renewed after `resolve`. Errors or a missing key give no suggestions, so callers fall back to plain text.
- Still no Geocoding, Directions or Routes calls.
