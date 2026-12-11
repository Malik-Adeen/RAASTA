import { useState, type FormEvent } from 'react'
import { Link, Navigate, useNavigate } from 'react-router-dom'
import { ApiError } from '../../api/client'
import { ThemeCycleButton } from '../../app/ThemeToggle'
import { useAuth } from '../../auth/AuthContext'
import { Button, Field, PasswordField, usePageTitle } from '../../ui'
import { registerCustomer } from './customerApi'
import styles from '../login/LoginPage.module.css'

export default function RegisterPage() {
  const { user, login } = useAuth()
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [phone, setPhone] = useState('')
  const [password, setPassword] = useState('')
  usePageTitle('Create your account')
  const [touched, setTouched] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  if (user && !busy) return <Navigate to="/" replace />

  const errs = {
    name: name.trim() ? null : 'Enter your name',
    email: /^\S+@\S+\.\S+$/.test(email.trim()) ? null : 'Enter a valid email',
    phone: phone.trim().length >= 7 ? null : 'Enter a phone number',
    password: password.length >= 8 ? null : 'Use at least 8 characters',
  }
  const invalid = Object.values(errs).some(Boolean)
  const show_ = (k: keyof typeof errs) => (touched ? errs[k] : null)

  const onSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setTouched(true)
    if (invalid) return
    setError(null)
    setBusy(true)
    try {
      await registerCustomer({ name: name.trim(), email: email.trim(), phone: phone.trim(), password })
      await login(email, password)
      navigate('/', { replace: true })
    } catch (err) {
      if (err instanceof ApiError && err.status === 409) setError('That email is already registered')
      else setError(err instanceof ApiError ? err.message : 'Something went wrong. Try again.')
    } finally {
      setBusy(false)
    }
  }

  return (
    <main className={styles.page}>
      <ThemeCycleButton floating />
      <form className={styles.card} onSubmit={(e) => void onSubmit(e)} noValidate>
        <div className={styles.brand}>raasta</div>
        <h1 className={styles.title}>Create your account</h1>
        <Field label="Full name" autoComplete="name" value={name} onChange={(e) => setName(e.target.value)} error={show_('name')} />
        <Field label="Email" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} error={show_('email')} />
        <Field label="Phone" type="tel" autoComplete="tel" value={phone} onChange={(e) => setPhone(e.target.value)} error={show_('phone')} />
        <PasswordField
          label="Password"
          autoComplete="new-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
          error={show_('password')}
          hint="At least 8 characters"
        />
        {error && (
          <p className={styles.error} role="alert">
            {error}
          </p>
        )}
        <Button type="submit" size="lg" block loading={busy}>
          Create account
        </Button>
        <p className={styles.links}>
          Already have an account? <Link to="/login">Sign in</Link>
        </p>
      </form>
    </main>
  )
}
