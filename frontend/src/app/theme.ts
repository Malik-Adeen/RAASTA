import { useCallback, useSyncExternalStore } from 'react'

/** User preference. 'system' follows prefers-color-scheme. */
export type ThemeMode = 'system' | 'light' | 'dark'
/** What is actually painted. */
export type ResolvedTheme = 'light' | 'dark'

const STORAGE_KEY = 'raasta.theme'
const QUERY = '(prefers-color-scheme: dark)'
// Keep in sync with --canvas in tokens.css (used for the browser chrome colour).
const CHROME: Record<ResolvedTheme, string> = { light: '#E9E7E3', dark: '#121314' }

const isMode = (v: unknown): v is ThemeMode => v === 'system' || v === 'light' || v === 'dark'

function readMode(): ThemeMode {
  try {
    const v = localStorage.getItem(STORAGE_KEY)
    return isMode(v) ? v : 'system'
  } catch {
    return 'system'
  }
}

const media = typeof window !== 'undefined' && typeof window.matchMedia === 'function' ? window.matchMedia(QUERY) : null

let mode: ThemeMode = readMode()
const listeners = new Set<() => void>()

export function resolve(m: ThemeMode): ResolvedTheme {
  if (m === 'system') return media?.matches ? 'dark' : 'light'
  return m
}

let resolved: ResolvedTheme = resolve(mode)

function apply() {
  resolved = resolve(mode)
  const root = document.documentElement
  root.dataset.theme = resolved
  root.style.colorScheme = resolved
  document.querySelector('meta[name="theme-color"]')?.setAttribute('content', CHROME[resolved])
  listeners.forEach((l) => l())
}

export function setThemeMode(next: ThemeMode) {
  mode = next
  try {
    localStorage.setItem(STORAGE_KEY, next)
  } catch {
    /* storage unavailable: the choice lasts for this page view only */
  }
  apply()
}

/** Light -> dark -> system -> light. */
export function nextMode(m: ThemeMode): ThemeMode {
  return m === 'light' ? 'dark' : m === 'dark' ? 'system' : 'light'
}

if (typeof document !== 'undefined') {
  apply()
  media?.addEventListener('change', () => {
    if (mode === 'system') apply()
  })
  window.addEventListener('storage', (e) => {
    if (e.key === STORAGE_KEY) {
      mode = readMode()
      apply()
    }
  })
}

function subscribe(cb: () => void) {
  listeners.add(cb)
  return () => {
    listeners.delete(cb)
  }
}

export function useThemeMode(): [ThemeMode, (m: ThemeMode) => void] {
  const m = useSyncExternalStore(subscribe, () => mode)
  return [m, useCallback((next: ThemeMode) => setThemeMode(next), [])]
}

export function useResolvedTheme(): ResolvedTheme {
  return useSyncExternalStore(subscribe, () => resolved)
}
