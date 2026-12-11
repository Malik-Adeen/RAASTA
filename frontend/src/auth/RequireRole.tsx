import type { ReactNode } from 'react'
import { Navigate, useLocation } from 'react-router-dom'
import type { Role } from '../api/types'
import { Button, LinkButton, usePageTitle } from '../ui'
import { useAuth } from './AuthContext'
import { roleLabel } from './roleLabel'

interface Props {
  role: Role | Role[]
  children: ReactNode
}

/** Redirects to /login when signed out; shows "No access" when the role does not match. */
export default function RequireRole({ role, children }: Props) {
  const { user, logout } = useAuth()
  const loc = useLocation()
  usePageTitle(user && !(Array.isArray(role) ? role : [role]).includes(user.role) ? 'No access' : null)
  if (!user) return <Navigate to="/login" replace state={{ from: loc.pathname }} />
  const allowed = Array.isArray(role) ? role : [role]
  if (!allowed.includes(user.role)) {
    return (
      <main style={{ maxWidth: 420, margin: '15vh auto', padding: 24, textAlign: 'center' }}>
        <h1 style={{ fontSize: 22 }}>No access</h1>
        <p style={{ color: 'var(--muted)', margin: '8px 0 16px' }}>
          Your account ({roleLabel(user.role)}) cannot open this page.
        </p>
        <div style={{ display: 'flex', gap: 8, justifyContent: 'center', flexWrap: 'wrap' }}>
          <LinkButton to="/">Go to your home page</LinkButton>
          <Button variant="secondary" onClick={logout}>
            Sign out
          </Button>
        </div>
      </main>
    )
  }
  return <>{children}</>
}
