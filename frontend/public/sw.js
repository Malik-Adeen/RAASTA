/* Raasta service worker (hand-written, no library).
 *
 * VERSION and PRECACHE are replaced at build time by the `raasta:service-worker` plugin in vite.config.ts,
 * so every deploy that changes a hashed file gets a new cache name and the old one is deleted on activate.
 *
 * Never cached: /api/* and /ws (dispatch data must always be live), non-GET requests, other origins.
 */
const VERSION = '__SW_VERSION__'
const PRECACHE = /* __SW_PRECACHE__ */ []
const CACHE = `raasta-${VERSION}`
const SHELL = '/index.html'

self.addEventListener('install', (event) => {
  event.waitUntil(
    caches
      .open(CACHE)
      .then((cache) => cache.addAll(PRECACHE))
      .then(() => self.skipWaiting()),
  )
})

self.addEventListener('activate', (event) => {
  event.waitUntil(
    caches
      .keys()
      .then((keys) => Promise.all(keys.filter((k) => k.startsWith('raasta-') && k !== CACHE).map((k) => caches.delete(k))))
      .then(() => self.clients.claim()),
  )
})

function neverCache(url) {
  return url.pathname.startsWith('/api/') || url.pathname === '/api' || url.pathname.startsWith('/ws')
}

// Network first (SPA routes are all index.html); fall back to the cached shell when offline or slow.
async function navigate(request) {
  const cache = await caches.open(CACHE)
  try {
    const res = await Promise.race([
      fetch(request),
      new Promise((_, reject) => setTimeout(() => reject(new Error('timeout')), 5000)),
    ])
    if (res.ok && (res.headers.get('content-type') || '').includes('text/html')) cache.put(SHELL, res.clone())
    return res
  } catch {
    const shell = await cache.match(SHELL)
    if (shell) return shell
    return Response.error()
  }
}

// Hashed files never change under the same name: cache first, fill on miss.
async function cacheFirst(request) {
  const cache = await caches.open(CACHE)
  const hit = await cache.match(request)
  if (hit) return hit
  const res = await fetch(request)
  if (res.ok) cache.put(request, res.clone())
  return res
}

self.addEventListener('fetch', (event) => {
  const { request } = event
  if (request.method !== 'GET') return
  const url = new URL(request.url)
  if (url.origin !== self.location.origin || neverCache(url)) return

  if (request.mode === 'navigate') {
    event.respondWith(navigate(request))
  } else if (url.pathname.startsWith('/assets/') || PRECACHE.includes(url.pathname)) {
    event.respondWith(cacheFirst(request))
  }
})
