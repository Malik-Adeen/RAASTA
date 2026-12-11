// Module-level session store so non-React code (api client) can read the token.
import type { AuthUser } from '../api/types'

export interface Session {
  token: string
  user: AuthUser
}

const KEY = 'raasta.session'
const listeners = new Set<() => void>()

function load(): Session | null {
  try {
    const raw = localStorage.getItem(KEY)
    return raw ? (JSON.parse(raw) as Session) : null
  } catch {
    return null
  }
}

let current: Session | null = load()

export function getSession(): Session | null {
  return current
}

export function setSession(s: Session | null): void {
  current = s
  try {
    if (s) localStorage.setItem(KEY, JSON.stringify(s))
    else localStorage.removeItem(KEY)
  } catch {
    /* storage unavailable: keep in memory only */
  }
  listeners.forEach((l) => l())
}

export function subscribeSession(l: () => void): () => void {
  listeners.add(l)
  return () => listeners.delete(l)
}
