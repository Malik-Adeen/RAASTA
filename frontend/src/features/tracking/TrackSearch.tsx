import { useState, type FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Button } from '../../ui'
import styles from './tracking.module.css'
import { normaliseTrackingId, TRACKING_PATTERN } from './trackFormat'

export default function TrackSearch({ initial = '', autoFocus = false }: { initial?: string; autoFocus?: boolean }) {
  const navigate = useNavigate()
  const [value, setValue] = useState(initial)
  const [error, setError] = useState<string | null>(null)

  const submit = (e: FormEvent) => {
    e.preventDefault()
    const id = normaliseTrackingId(value)
    if (!TRACKING_PATTERN.test(id)) {
      setError('Tracking IDs look like PK-26-00123.')
      return
    }
    setError(null)
    navigate(`/track/${encodeURIComponent(id)}`)
  }

  return (
    <form className={styles.search} onSubmit={submit} noValidate>
      <Label htmlFor="tracking-id">Tracking ID</Label>
      <div className={styles.searchRow}>
        <Input
          id="tracking-id"
          className={styles.searchInput}
          value={value}
          onChange={(e) => {
            setValue(e.target.value.toUpperCase())
            if (error) setError(null)
          }}
          placeholder="PK-26-00123"
          autoComplete="off"
          autoCapitalize="characters"
          spellCheck={false}
          autoFocus={autoFocus}
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? 'tracking-id-error' : undefined}
        />
        <Button type="submit">Track</Button>
      </div>
      {error && (
        <p id="tracking-id-error" className={styles.searchError} role="alert">
          {error}
        </p>
      )}
    </form>
  )
}
