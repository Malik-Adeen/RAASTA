import { useSyncExternalStore } from 'react'

/**
 * "Install app" support. `beforeinstallprompt` can fire long before the Profile page opens, so main.tsx
 * imports this module for its side effect and the event is kept here.
 */
interface InstallEvent extends Event {
  prompt: () => Promise<void>
  userChoice: Promise<{ outcome: 'accepted' | 'dismissed' }>
}

let deferred: InstallEvent | null = null
let installed = false
const subs = new Set<() => void>()
const emit = () => subs.forEach((f) => f())

export const isStandalone = () =>
  window.matchMedia('(display-mode: standalone)').matches || (navigator as unknown as { standalone?: boolean }).standalone === true

export const isIos = () =>
  /iphone|ipad|ipod/i.test(navigator.userAgent) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)

if (typeof window !== 'undefined') {
  window.addEventListener('beforeinstallprompt', (e) => {
    e.preventDefault()
    deferred = e as InstallEvent
    emit()
  })
  window.addEventListener('appinstalled', () => {
    deferred = null
    installed = true
    emit()
  })
}

export type InstallState = 'hidden' | 'prompt' | 'ios'

function snapshot(): InstallState {
  if (installed || isStandalone()) return 'hidden'
  if (deferred) return 'prompt'
  return isIos() ? 'ios' : 'hidden'
}

export function useInstall(): { state: InstallState; install: () => Promise<void> } {
  const state = useSyncExternalStore(
    (cb) => {
      subs.add(cb)
      return () => subs.delete(cb)
    },
    snapshot,
    () => 'hidden' as InstallState,
  )
  const install = async () => {
    const ev = deferred
    if (!ev) return
    await ev.prompt()
    await ev.userChoice
    deferred = null // a prompt event can be used once
    emit()
  }
  return { state, install }
}
