import { useId, useState } from 'react'
import type { Point } from '../../api/types'
import { usePlaceSuggestions } from '../map/places'
import { Field } from '../../ui'
import { areaCenter, DEFAULT_CENTER } from './areas'
import styles from './customer.module.css'

export interface PickedPlace {
  /** Full autocomplete text, e.g. "Street 5, F-7/2, Islamabad, Pakistan". */
  text: string
  point: Point
}

/**
 * Address input with Places autocomplete (accessible combobox, ARIA 1.2 list pattern).
 * Needs <MapsProvider> above it; without a key or if Places fails it behaves as a plain text input.
 */
export default function AddressCombobox({
  value,
  area,
  error,
  onText,
  onPlace,
}: {
  value: string
  area: string
  error: string | null
  onText: (v: string) => void
  onPlace: (p: PickedPlace) => void
}) {
  const uid = useId()
  const listId = `${uid}-list`
  const [open, setOpen] = useState(false)
  const [active, setActive] = useState(-1)
  const bias = area ? areaCenter(area) : DEFAULT_CENTER
  const { suggestions, resolve, clear } = usePlaceSuggestions(value, bias, open)
  const expanded = open && suggestions.length > 0

  const close = () => {
    setOpen(false)
    setActive(-1)
    clear()
  }

  const choose = async (i: number) => {
    const s = suggestions[i]
    if (!s) return
    close()
    const res = await resolve(s)
    if (res) onPlace({ text: s.text, point: res.point })
  }

  const onKeyDown = (e: React.KeyboardEvent<HTMLInputElement>) => {
    if (e.key === 'ArrowDown' && suggestions.length > 0) {
      e.preventDefault()
      setOpen(true)
      setActive((a) => (a + 1) % suggestions.length)
    } else if (e.key === 'ArrowUp' && suggestions.length > 0) {
      e.preventDefault()
      setOpen(true)
      setActive((a) => (a <= 0 ? suggestions.length - 1 : a - 1))
    } else if (e.key === 'Enter' && expanded && active >= 0) {
      e.preventDefault()
      void choose(active)
    } else if (e.key === 'Escape' && expanded) {
      e.preventDefault()
      close()
    }
  }

  return (
    <div className={styles.combo}>
      <Field
        label="Address"
        placeholder="House 5, Street 2"
        value={value}
        error={error}
        autoComplete="off"
        role="combobox"
        aria-autocomplete="list"
        aria-expanded={expanded}
        aria-controls={listId}
        aria-activedescendant={expanded && active >= 0 ? `${listId}-${active}` : undefined}
        onChange={(e) => {
          onText(e.target.value)
          setOpen(true)
          setActive(-1)
        }}
        onKeyDown={onKeyDown}
        onBlur={close}
      />
      <ul id={listId} role="listbox" aria-label="Address suggestions" className={styles.listbox} hidden={!expanded}>
        {suggestions.map((s, i) => (
          <li
            key={s.id}
            id={`${listId}-${i}`}
            role="option"
            aria-selected={i === active}
            className={`${styles.option} ${i === active ? styles.optionOn : ''}`}
            onMouseDown={(e) => e.preventDefault()}
            onMouseEnter={() => setActive(i)}
            onClick={() => void choose(i)}
          >
            <span className={styles.optionMain}>{s.main}</span>
            {s.secondary && <span className={styles.muted}>{s.secondary}</span>}
          </li>
        ))}
      </ul>
      <div className="visually-hidden" aria-live="polite">
        {expanded ? `${suggestions.length} suggestions` : ''}
      </div>
    </div>
  )
}
