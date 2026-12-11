import { useSyncExternalStore } from 'react'

/**
 * Google does not report every failure through the loader. When the Maps Demo Key hits its daily
 * quota (or billing/referrer problems), the API loads fine and then draws its own
 * "This page didn't load Google Maps correctly" box (`.gm-err-container`) inside the map.
 * We watch for that box once per page and switch every map to the SVG fallback.
 */
let broken = false
let watching = false
const listeners = new Set<() => void>()

let guarded = false

/**
 * On a broken map, Google's AdvancedMarkerElement throws from its `map` setter when React removes
 * the marker (`getRootNode` of undefined). That happens while the whole page unmounts, so no map
 * boundary is left to catch it and the next page crashes. Wrap the setter once so teardown can't throw.
 */
function guardMarkerTeardown() {
  if (guarded || typeof window === 'undefined') return
  const ctor = (window as { google?: typeof google }).google?.maps?.marker?.AdvancedMarkerElement
  if (!ctor) return
  let proto: object | null = ctor.prototype
  while (proto) {
    const desc = Object.getOwnPropertyDescriptor(proto, 'map')
    if (desc?.set) {
      const set = desc.set
      Object.defineProperty(ctor.prototype, 'map', {
        ...desc,
        set(this: unknown, value: unknown) {
          try {
            set.call(this, value)
          } catch (err) {
            if (value != null) throw err // only swallow removal (map = null)
          }
        },
      })
      guarded = true
      return
    }
    proto = Object.getPrototypeOf(proto)
  }
}

function markBroken() {
  guardMarkerTeardown()
  if (broken) return
  broken = true
  listeners.forEach((l) => l())
}

function hasErrorBox(node: Node): boolean {
  if (!(node instanceof Element)) return false
  return node.classList.contains('gm-err-container') || node.querySelector('.gm-err-container') !== null
}

function watch() {
  if (watching || typeof document === 'undefined') return
  watching = true
  if (document.querySelector('.gm-err-container')) {
    markBroken()
    return
  }
  const obs = new MutationObserver((records) => {
    for (const r of records) {
      for (const n of Array.from(r.addedNodes)) {
        if (hasErrorBox(n)) {
          markBroken()
          obs.disconnect()
          return
        }
      }
    }
  })
  obs.observe(document.body, { childList: true, subtree: true })
}

function subscribe(cb: () => void) {
  listeners.add(cb)
  return () => {
    listeners.delete(cb)
  }
}

/** True once Google has shown its error box anywhere on the page (quota, billing, key). */
export function useMapsBroken(): boolean {
  watch()
  guardMarkerTeardown()
  return useSyncExternalStore(subscribe, () => broken, () => false)
}
