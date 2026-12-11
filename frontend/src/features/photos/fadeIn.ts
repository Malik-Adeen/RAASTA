import type { SyntheticEvent } from 'react'

/**
 * Props for photos that fade in (`[data-loaded]` flips opacity to 1 in the CSS).
 * - ref: an image served from cache is already `complete` at mount and never fires onLoad, so mark it here.
 * - onLoad / onError: a broken image also becomes "loaded", so it never stays at opacity 0 over its
 *   placeholder background (with alt="" a broken image paints nothing, the well shows through).
 */
const markLoaded = (e: SyntheticEvent<HTMLImageElement>) => {
  e.currentTarget.dataset.loaded = 'true'
}

export const fadeInImg = {
  ref: (el: HTMLImageElement | null) => {
    if (el?.complete) el.dataset.loaded = 'true'
  },
  onLoad: markLoaded,
  onError: markLoaded,
  decoding: 'async' as const,
}
