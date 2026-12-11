import { toast } from 'sonner'

/**
 * Production: register /sw.js. When a new version takes over a page that was already controlled, offer a
 * reload (the old JS is still running). Development: remove any worker and its caches so Vite HMR is never
 * served stale files.
 */
export function registerServiceWorker() {
  if (!('serviceWorker' in navigator)) return

  if (!import.meta.env.PROD) {
    void navigator.serviceWorker.getRegistrations().then((rs) => rs.forEach((r) => void r.unregister()))
    if ('caches' in window) {
      void caches.keys().then((ks) => ks.filter((k) => k.startsWith('raasta-')).forEach((k) => void caches.delete(k)))
    }
    return
  }

  const hadController = !!navigator.serviceWorker.controller
  let notified = false
  navigator.serviceWorker.addEventListener('controllerchange', () => {
    if (!hadController || notified) return // first install: nothing stale to replace
    notified = true
    toast('Update available', {
      duration: Infinity,
      action: { label: 'Reload', onClick: () => window.location.reload() },
    })
  })
  window.addEventListener('load', () => {
    navigator.serviceWorker.register('/sw.js', { scope: '/' }).catch(() => {})
  })
}
