import { createContext, useCallback, useContext, useMemo, useSyncExternalStore, type ReactNode } from 'react'
import { login as apiLogin } from '../api/client'
import { queryClient } from '../api/queries'
import { prefetchLanding } from '../app/pages'
import type { AuthUser } from '../api/types'
import { getSession, setSession, subscribeSession, type Session } from './session'

interface AuthValue {
  user: AuthUser | null
  token: string | null
  login: (email: string, password: string) => Promise<AuthUser>
  logout: () => void
}

const Ctx = createContext<AuthValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const session: Session | null = useSyncExternalStore(subscribeSession, getSession)

  const login = useCallback(async (email: string, password: string) => {
    const res = await apiLogin(email.trim(), password)
    queryClient.clear()
    prefetchLanding(res.user.role) // start fetching the landing page chunk while the session is set
    setSession({ token: res.token, user: res.user })
    return res.user
  }, [])

  const logout = useCallback(() => {
    setSession(null)
    queryClient.clear()
  }, [])

  const value = useMemo<AuthValue>(
    () => ({ user: session?.user ?? null, token: session?.token ?? null, login, logout }),
    [session, login, logout],
  )
  return <Ctx.Provider value={value}>{children}</Ctx.Provider>
}

// eslint-disable-next-line react-refresh/only-export-components
export function useAuth(): AuthValue {
  const v = useContext(Ctx)
  if (!v) throw new Error('useAuth must be used inside <AuthProvider>')
  return v
}
