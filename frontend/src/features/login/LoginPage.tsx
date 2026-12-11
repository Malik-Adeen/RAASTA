import { useState, type FormEvent } from 'react'
import { Link, Navigate, useLocation } from 'react-router-dom'
import { ApiError } from '../../api/client'
import { ThemeCycleButton } from '../../app/ThemeToggle'
import { useAuth } from '../../auth/AuthContext'
import { Button, Field, PasswordField, usePageTitle } from '../../ui'
import styles from './LoginPage.module.css'

const DEMO = [
  { label: 'Admin', email: 'admin@raasta.pk' },
  { label: 'Dispatcher', email: 'dispatch@raasta.pk' },
  { label: 'Rider (Imran)', email: 'imran.qureshi@raasta.pk' },
  { label: 'Customer (Ayesha)', email: 'ayesha.khan@raasta.pk' },
]
const DEMO_PASSWORD = 'raasta-demo-123'

export default function LoginPage() {
  const { user, login } = useAuth()
  const loc = useLocation()
  const notice = (loc.state as { notice?: string } | null)?.notice
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [tried, setTried] = useState(false)
  usePageTitle('Sign in')

  if (user) return <Navigate to="/" replace />

  const submit = async (em: string, pw: string) => {
    setError(null)
    setBusy(true)
    try {
      await login(em, pw)
    } catch (e) {
      setError(e instanceof ApiError ? e.message : 'Something went wrong. Try again.')
    } finally {
      setBusy(false)
    }
  }

  const emailErr = tried && !email.trim() ? 'Enter your email' : null
  const passwordErr = tried && !password ? 'Enter your password' : null

  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    setTried(true)
    if (!email.trim() || !password) {
      ;(document.getElementById(!email.trim() ? 'login-email' : 'login-password') as HTMLElement | null)?.focus()
      return
    }
    void submit(email, password)
  }

  return (
    <main className={styles.page}>
      <ThemeCycleButton floating />
      <form className={styles.card} onSubmit={onSubmit} noValidate>
        <div className={styles.brand}>raasta</div>
        <h1 className={styles.title}>Sign in</h1>
        {notice && (
          <p className={styles.notice} role="status">
            {notice}
          </p>
        )}
        <Field
          id="login-email"
          label="Email"
          type="email"
          autoComplete="username"
          value={email}
          onChange={(e) => setEmail(e.target.value)}
          error={emailErr}
          autoFocus
        />
        <PasswordField
          id="login-password"
          label="Password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          error={passwordErr}
        />
        {error && (
          <p className={styles.error} role="alert">
            {error}
          </p>
        )}
        <Button type="submit" size="lg" block loading={busy}>
          Sign in
        </Button>
        <p className={styles.links}>
          New here? <Link to="/register">Create an account</Link> · <Link to="/track">Track a parcel</Link>
        </p>
        {import.meta.env.DEV && (
          <div className={styles.demo}>
            <p className={styles.demoLabel}>Demo logins (dev only)</p>
            <div className={styles.demoRow}>
              {DEMO.map((d) => (
                <Button
                  key={d.email}
                  size="sm"
                  variant="secondary"
                  disabled={busy}
                  onClick={() => void submit(d.email, DEMO_PASSWORD)}
                  title={`Sign in as ${d.email}`}
                >
                  {d.label}
                </Button>
              ))}
            </div>
          </div>
        )}
      </form>
    </main>
  )
}
